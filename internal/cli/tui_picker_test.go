package cli

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// Link and supersede choose the other record from a filterable list instead of a
// typed reference. Each test drives the real model and reads the real files.

// pickerModel is the Records screen of two projects with real files:
//
//	clasm 0001 proposed, relates_to 0002   (an outgoing link)
//	clasm 0002 accepted
//	clasm 0003 proposed, no links
//	clasm 0004 accepted, relates_to 0001   (an incoming link for 0001)
//	clasm 0005 accepted
//	other 0001 accepted
func pickerModel(t *testing.T) (*tuiModel, string) {
	t.Helper()
	t.Setenv("KB_PAGER", "cat")
	t.Setenv("KB_PROJECT", "")
	kb, root := openWorkspaceKB(t)
	for project, recs := range map[string][]testRecord{
		"clasm": {
			{ID: "0001", Title: "The proposed one", Kind: "decision", Trigger: "design", Status: "proposed", Date: "2026-08-05", RelatesTo: []string{"0002"}},
			{ID: "0002", Title: "The accepted one", Kind: "decision", Trigger: "design", Status: "accepted", Date: "2026-08-04"},
			{ID: "0003", Title: "The unlinked one", Kind: "decision", Trigger: "design", Status: "proposed", Date: "2026-08-03"},
			{ID: "0004", Title: "The replacement", Kind: "decision", Trigger: "design", Status: "accepted", Date: "2026-08-02", RelatesTo: []string{"0001"}},
			{ID: "0005", Title: "The fifth one", Kind: "decision", Trigger: "design", Status: "accepted", Date: "2026-08-01"},
		},
		"other": {
			{ID: "0001", Title: "A record elsewhere", Kind: "decision", Trigger: "design", Status: "accepted", Date: "2026-07-01"},
		},
	} {
		dir := filepath.Join(root, "agents", project, "decisions")
		for _, r := range recs {
			r.Project = project
			r.write(t, dir)
		}
		runIngest(t, kb, dir)
	}
	m, err := newTUIModelAt(kb, nil, tuiStart{state: viewRecordScope, all: true})
	if err != nil {
		t.Fatalf("newTUIModelAt: %v", err)
	}
	next, _ := m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	return next.(*tuiModel), root
}

func fileOf(t *testing.T, root, project, id string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, "agents", project, "decisions", id+"-fixture.md"))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// choose filters the picker to query and chooses the first match: / query Enter Enter.
func choose(t *testing.T, m *tuiModel, query string) *tuiModel {
	t.Helper()
	keys := append([]tea.Msg{ch('/')}, typed(query)...)
	m, _ = press(t, m, append(keys, keyEnter, keyEnter)...)
	return m
}

// offers reports whether a list row for ref is on the screen: the reference followed
// by a status, not the reference in the screen's title.
func offers(v, ref string) bool {
	return regexp.MustCompile(regexp.QuoteMeta(ref) + `\s+(proposed|accepted|superseded|rejected|cancelled)`).MatchString(v)
}

func missingFrom(v string, wants ...string) (missing string, ok bool) {
	for _, w := range wants {
		if !strings.Contains(v, w) {
			return w, false
		}
	}
	return "", true
}

// ─── link ────────────────────────────────────────────────────────────────────

func TestPicker_ALinkWithNoLinksGoesStraightToThisProjectsRecords(t *testing.T) {
	m, _ := pickerModel(t)
	selectRef(t, m, "clasm/DR-0003")
	m, _ = press(t, m, ch('l'))
	if m.state != viewPicker {
		t.Fatalf("state = %s, want the picker", viewStateNames[m.state])
	}
	v := m.View().Content
	if w, ok := missingFrom(v, "clasm/DR-0002", "The accepted one", "clasm/DR-0005", "Enter choose", "/ filter"); !ok {
		t.Errorf("the picker lacks %q:\n%s", w, v)
	}
	if offers(v, "clasm/DR-0003") {
		t.Errorf("the record itself is offered:\n%s", v)
	}
	if strings.Contains(v, "other/DR-0001") {
		t.Errorf("another project's record is offered before widening:\n%s", v)
	}
}

func TestPicker_ChoosingARecordShowsTheConfirmationAndOnlyYWrites(t *testing.T) {
	m, root := pickerModel(t)
	other := fileOf(t, root, "clasm", "0002")
	selectRef(t, m, "clasm/DR-0003")
	m, _ = press(t, m, ch('l'))
	m = choose(t, m, "0002")
	if m.state != viewChange {
		t.Fatalf("state = %s, want the confirmation", viewStateNames[m.state])
	}
	v := m.View().Content
	if w, ok := missingFrom(v, "clasm/DR-0003", "relates to", "clasm/DR-0002", "y apply"); !ok {
		t.Errorf("the confirmation lacks %q:\n%s", w, v)
	}
	if strings.Contains(v, "not offered here") {
		t.Errorf("the note still says an option is not offered:\n%s", v)
	}
	if strings.Contains(fileOf(t, root, "clasm", "0003"), `relates_to: ["0002"]`) {
		t.Fatal("something was written before y")
	}
	m, _ = press(t, m, ch('y'))
	if m.state != viewRecordScope {
		t.Errorf("state = %s, want the Records screen", viewStateNames[m.state])
	}
	if !strings.Contains(fileOf(t, root, "clasm", "0003"), `relates_to: ["0002"]`) {
		t.Errorf("DR-0003 does not carry the link:\n%s", fileOf(t, root, "clasm", "0003"))
	}
	if fileOf(t, root, "clasm", "0002") != other {
		t.Error("the cited record's file was written")
	}
	if !strings.Contains(m.View().Content, "equivalent:  kb record relates-to clasm/DR-0003 clasm/DR-0002") {
		t.Errorf("the screen does not give the command:\n%s", m.View().Content)
	}
}

func TestPicker_SlashFiltersByTitleAndByNumber(t *testing.T) {
	m, _ := pickerModel(t)
	selectRef(t, m, "clasm/DR-0003")
	m, _ = press(t, m, ch('l'))
	m, _ = press(t, m, append([]tea.Msg{ch('/')}, typed("fifth")...)...)
	v := m.View().Content
	if !strings.Contains(v, "clasm/DR-0005") || strings.Contains(v, "clasm/DR-0002") {
		t.Errorf("filtering by title should leave only DR-0005:\n%s", v)
	}
	m, _ = press(t, m, keyEsc, ch('/'))
	m, _ = press(t, m, typed("0002")...)
	v = m.View().Content
	if !strings.Contains(v, "clasm/DR-0002") || strings.Contains(v, "clasm/DR-0005") {
		t.Errorf("filtering by number should leave only DR-0002:\n%s", v)
	}
}

func TestPicker_AKeyWidensToEveryProjectAndBack(t *testing.T) {
	m, root := pickerModel(t)
	selectRef(t, m, "clasm/DR-0003")
	m, _ = press(t, m, ch('l'))
	m, _ = press(t, m, ch('a'))
	if v := m.View().Content; !strings.Contains(v, "other/DR-0001") {
		t.Fatalf("after a the picker lacks other/DR-0001:\n%s", v)
	}
	m = choose(t, m, "elsewhere")
	if v := m.View().Content; !strings.Contains(v, "other/DR-0001") || !strings.Contains(v, "y apply") {
		t.Fatalf("the confirmation should name other/DR-0001:\n%s", v)
	}
	m, _ = press(t, m, ch('y'))
	if !strings.Contains(fileOf(t, root, "clasm", "0003"), `"other:0001"`) {
		t.Errorf("the link to another project was not written (notice %q):\n%s", m.notice, fileOf(t, root, "clasm", "0003"))
	}
	m2, _ := pickerModel(t)
	selectRef(t, m2, "clasm/DR-0003")
	m2, _ = press(t, m2, ch('l'), ch('a'), ch('a'))
	if v := m2.View().Content; strings.Contains(v, "other/DR-0001") {
		t.Errorf("a second a should narrow the picker again:\n%s", v)
	}
}

func TestPicker_ATypedFullReferenceStillWorks(t *testing.T) {
	m, _ := pickerModel(t)
	selectRef(t, m, "clasm/DR-0003")
	m, _ = press(t, m, ch('l'))
	// other/DR-0001 is not in the narrow list: it is typed whole into the filter.
	m = choose(t, m, "other/DR-0001")
	if m.state != viewChange || !strings.Contains(m.View().Content, "other/DR-0001") {
		t.Errorf("state %s; a typed full reference should reach the confirmation:\n%s", viewStateNames[m.state], m.View().Content)
	}
}

func TestPicker_AChoiceTheCommandRefusesStaysInThePicker(t *testing.T) {
	m, root := pickerModel(t)
	before := fileOf(t, root, "clasm", "0003")
	selectRef(t, m, "clasm/DR-0003")
	m, _ = press(t, m, ch('l'))
	m = choose(t, m, "9999")
	if m.state != viewPicker {
		t.Fatalf("state = %s; a refusal should stay in the picker", viewStateNames[m.state])
	}
	if strings.Contains(m.View().Content, "y apply") {
		t.Errorf("a refused link reached the confirmation:\n%s", m.View().Content)
	}
	if m.notice == "" {
		t.Error("a refusal says nothing")
	}
	if fileOf(t, root, "clasm", "0003") != before {
		t.Error("a refused link wrote")
	}
}

func TestPicker_CancelsAtEveryStepAndWritesNothing(t *testing.T) {
	for name, steps := range map[string][]tea.Msg{
		"q in the picker":         {ch('q')},
		"Esc in the picker":       {keyEsc},
		"n at the confirmation":   append([]tea.Msg{ch('/')}, append(typed("0002"), keyEnter, keyEnter, ch('n'))...),
		"Esc at the confirmation": append([]tea.Msg{ch('/')}, append(typed("0002"), keyEnter, keyEnter, keyEsc)...),
	} {
		t.Run(name, func(t *testing.T) {
			m, root := pickerModel(t)
			b3, b2 := fileOf(t, root, "clasm", "0003"), fileOf(t, root, "clasm", "0002")
			selectRef(t, m, "clasm/DR-0003")
			m, _ = press(t, m, ch('l'))
			m, cmd := press(t, m, steps...)
			if isQuit(cmd) || m.state != viewRecordScope || !strings.Contains(m.View().Content, "cancelled") {
				t.Fatalf("state %s (quit %v); want the Records screen and a cancelled notice:\n%s", viewStateNames[m.state], isQuit(cmd), m.View().Content)
			}
			if fileOf(t, root, "clasm", "0003") != b3 || fileOf(t, root, "clasm", "0002") != b2 {
				t.Error("a cancel wrote")
			}
		})
	}
}

// ─── link: add or remove ─────────────────────────────────────────────────────

func TestPicker_ARecordWithLinksAsksAddOrRemove(t *testing.T) {
	m, _ := pickerModel(t)
	selectRef(t, m, "clasm/DR-0001")
	m, _ = press(t, m, ch('l'))
	if m.state != viewChange {
		t.Fatalf("state = %s, want the add-or-remove choice", viewStateNames[m.state])
	}
	if w, ok := missingFrom(m.View().Content, "[a]dd", "[r]emove"); !ok {
		t.Errorf("the choice lacks %q:\n%s", w, m.View().Content)
	}
	m, _ = press(t, m, ch('a'))
	if m.state != viewPicker || !strings.Contains(m.View().Content, "clasm/DR-0003") {
		t.Errorf("state %s; add should open the picker of records:\n%s", viewStateNames[m.state], m.View().Content)
	}
}

func TestPicker_RemoveListsOnlyTheRecordsOwnLinksAndRunsTheRemoval(t *testing.T) {
	m, root := pickerModel(t)
	selectRef(t, m, "clasm/DR-0001")
	m, _ = press(t, m, ch('l'), ch('r'))
	if m.state != viewPicker {
		t.Fatalf("state = %s, want the picker", viewStateNames[m.state])
	}
	v := m.View().Content
	if !strings.Contains(v, "clasm/DR-0002") {
		t.Errorf("the link to DR-0002 is not offered:\n%s", v)
	}
	for _, not := range []string{"clasm/DR-0003", "clasm/DR-0004", "clasm/DR-0005", "other/DR-0001"} {
		if strings.Contains(v, not) {
			t.Errorf("%s is not linked from DR-0001's own file but is offered:\n%s", not, v)
		}
	}
	m, _ = press(t, m, keyEnter)
	v = m.View().Content
	if w, ok := missingFrom(v, "no longer relates", "clasm/DR-0002", "y apply"); !ok {
		t.Errorf("the confirmation lacks %q:\n%s", w, v)
	}
	if !strings.Contains(fileOf(t, root, "clasm", "0001"), `relates_to: ["0002"]`) {
		t.Fatal("the link was removed before y")
	}
	m, _ = press(t, m, ch('y'))
	if strings.Contains(fileOf(t, root, "clasm", "0001"), `relates_to: ["0002"]`) {
		t.Errorf("the link is still in the file:\n%s", fileOf(t, root, "clasm", "0001"))
	}
	if !strings.Contains(m.View().Content, "kb record relates-to clasm/DR-0001 clasm/DR-0002 --remove") {
		t.Errorf("the screen does not give the command with --remove:\n%s", m.View().Content)
	}
	rec, _ := resolveRecordForWrite(m.kb, "clasm/DR-0001", recordFlags{})
	rels, _ := m.kb.RelationsFor(rec.ID)
	for _, r := range rels {
		if r.Relationship == "relates_to" {
			if other, _ := m.kb.RecordByID(r.RecordID); other != nil && other.RecordID == "0002" {
				t.Error("the database still holds the link")
			}
		}
	}
}

// ─── supersede ───────────────────────────────────────────────────────────────

func TestPicker_SupersedeAsksDefaultOrPartialAndListsOnlyThisTier(t *testing.T) {
	m, root := pickerModel(t)
	selectRef(t, m, "clasm/DR-0003")
	m, _ = press(t, m, ch('u'))
	if m.state != viewChange {
		t.Fatalf("state = %s, want the choice", viewStateNames[m.state])
	}
	if w, ok := missingFrom(m.View().Content, "[s]upersede", "[p]artial"); !ok {
		t.Errorf("the choice lacks %q:\n%s", w, m.View().Content)
	}
	m, _ = press(t, m, ch('s'))
	if m.state != viewPicker {
		t.Fatalf("state = %s, want the picker", viewStateNames[m.state])
	}
	// A supersession is same-tier only, so there is nothing to widen to.
	m, _ = press(t, m, ch('a'))
	v := m.View().Content
	if strings.Contains(v, "other/DR-0001") || strings.Contains(v, "a all scopes") {
		t.Errorf("supersede offered another project's record or a widening key:\n%s", v)
	}
	m = choose(t, m, "fifth")
	v = m.View().Content
	if w, ok := missingFrom(v, "clasm/DR-0003", "supersedes", "clasm/DR-0005", "becomes superseded", "y apply"); !ok {
		t.Errorf("the confirmation lacks %q:\n%s", w, v)
	}
	if strings.Contains(fileOf(t, root, "clasm", "0005"), "status: superseded") {
		t.Fatal("something was written before y")
	}
	m, _ = press(t, m, ch('y'))
	if !strings.Contains(fileOf(t, root, "clasm", "0005"), "status: superseded") {
		t.Errorf("the old record was not marked superseded:\n%s", fileOf(t, root, "clasm", "0005"))
	}
	if !strings.Contains(fileOf(t, root, "clasm", "0003"), "supersedes: [") || !strings.Contains(fileOf(t, root, "clasm", "0003"), "0005") {
		t.Errorf("the new record does not carry supersedes DR-0005:\n%s", fileOf(t, root, "clasm", "0003"))
	}
	if !strings.Contains(m.View().Content, "equivalent:  kb record supersede clasm/DR-0003 clasm/DR-0005") {
		t.Errorf("the screen does not give the command:\n%s", m.View().Content)
	}
}

func TestPicker_APartialSupersessionLeavesTheOldStatus(t *testing.T) {
	m, root := pickerModel(t)
	selectRef(t, m, "clasm/DR-0003")
	m, _ = press(t, m, ch('u'), ch('p'))
	m = choose(t, m, "fifth")
	v := m.View().Content
	if strings.Contains(v, "becomes superseded") {
		t.Errorf("a partial supersession says the old record becomes superseded:\n%s", v)
	}
	if w, ok := missingFrom(v, "keeps its status", "y apply"); !ok {
		t.Errorf("the confirmation lacks %q:\n%s", w, v)
	}
	m, _ = press(t, m, ch('y'))
	old := fileOf(t, root, "clasm", "0005")
	if !strings.Contains(old, "status: accepted") || strings.Contains(old, "status: superseded") || !strings.Contains(old, "superseded_by") {
		t.Errorf("a partial supersession should keep the status and record superseded_by:\n%s", old)
	}
	if !strings.Contains(m.View().Content, "kb record supersede clasm/DR-0003 clasm/DR-0005 --partial") {
		t.Errorf("the screen does not give the command with --partial:\n%s", m.View().Content)
	}
}

func TestPicker_ASupersessionTheCommandRefusesStaysInThePicker(t *testing.T) {
	m, root := pickerModel(t)
	before := fileOf(t, root, "clasm", "0003")
	selectRef(t, m, "clasm/DR-0003")
	m, _ = press(t, m, ch('u'), ch('s'))
	m = choose(t, m, "9999")
	if m.state != viewPicker || strings.Contains(m.View().Content, "y apply") {
		t.Fatalf("state %s; a refusal should stay in the picker:\n%s", viewStateNames[m.state], m.View().Content)
	}
	if fileOf(t, root, "clasm", "0003") != before {
		t.Error("a refused supersession wrote")
	}
}

func TestPicker_ASupersessionCancelsAtEveryStep(t *testing.T) {
	for name, steps := range map[string][]tea.Msg{
		"q at the choice":         {ch('q')},
		"Esc at the choice":       {keyEsc},
		"q in the picker":         {ch('s'), ch('q')},
		"n at the confirmation":   append([]tea.Msg{ch('s'), ch('/')}, append(typed("fifth"), keyEnter, keyEnter, ch('n'))...),
		"Esc at the confirmation": append([]tea.Msg{ch('s'), ch('/')}, append(typed("fifth"), keyEnter, keyEnter, keyEsc)...),
	} {
		t.Run(name, func(t *testing.T) {
			m, root := pickerModel(t)
			b3, b5 := fileOf(t, root, "clasm", "0003"), fileOf(t, root, "clasm", "0005")
			selectRef(t, m, "clasm/DR-0003")
			m, _ = press(t, m, ch('u'))
			m, cmd := press(t, m, steps...)
			if isQuit(cmd) || m.state != viewRecordScope || !strings.Contains(m.View().Content, "cancelled") {
				t.Fatalf("state %s (quit %v); want the Records screen and a cancelled notice:\n%s", viewStateNames[m.state], isQuit(cmd), m.View().Content)
			}
			if fileOf(t, root, "clasm", "0003") != b3 || fileOf(t, root, "clasm", "0005") != b5 {
				t.Error("a cancel wrote")
			}
		})
	}
}

// The picker never offers a record the command would refuse for being another tier,
// and the record being linked from is never in its own list.
func TestPicker_TheRecordItselfIsNeverOffered(t *testing.T) {
	m, _ := pickerModel(t)
	selectRef(t, m, "clasm/DR-0005")
	for _, key := range []rune{'u', 'l'} {
		m, _ = press(t, m, ch(key))
		if m.state == viewChange { // the supersede choice
			m, _ = press(t, m, ch('s'))
		}
		if v := m.View().Content; m.state == viewPicker && offers(v, "clasm/DR-0005") {
			t.Errorf("%c: the picker offers the record itself:\n%s", key, v)
		}
		m, _ = press(t, m, ch('q'))
	}
}

// The same flow on a real terminal with the built binary: l opens the picker, / and a
// number filter it, Enter chooses, y writes.
func TestBinary_TUILinkThroughThePickerOnATerminal(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("pseudo-terminal test is Linux only")
	}
	_, root := fixtureWorkspace(t, "clasm",
		testRecord{ID: "0001", Title: "The proposed one", Kind: "decision", Trigger: "design", Status: "proposed", Date: "2026-08-02"},
		testRecord{ID: "0002", Title: "The accepted one", Kind: "decision", Trigger: "design", Status: "accepted", Date: "2026-08-01"})
	master, screen, wait := startOnATerminal(t, root, "-i", "record", "pending")
	screen.waitFor(t, "The proposed one")
	master.WriteString("l")
	screen.waitFor(t, "Link clasm/DR-0001 to which record?")
	master.WriteString("/")
	screen.waitFor(t, "Filter:")
	master.WriteString("0002")
	master.WriteString("\r")
	master.WriteString("\r")
	screen.waitFor(t, "y apply")
	master.WriteString("y")
	screen.waitFor(t, "equivalent:  kb record relates-to clasm/DR-0001 clasm/DR-0002")
	if got := readFixture(t, root, "clasm", "0001"); !strings.Contains(got, `relates_to: ["0002"]`) {
		t.Errorf("the link was not written:\n%s", got)
	}
	master.WriteString("qqq")
	if code := wait(); code != 0 {
		t.Errorf("exit = %d, want 0:\n%s", code, screen.text())
	}
}
