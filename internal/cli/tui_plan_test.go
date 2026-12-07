package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	knowledge "github.com/rsdoiel/knowledge"
)

// Plan-then-apply (knowledge DR-0068, v0.0.20 U4). Ingest, record fuzzy-tag and
// the document verbs that edit files each have a dry run. The TUI shows it first,
// scrollable, and only y applies it; n, q and Esc leave with nothing done. The
// plan and the write are the command's own functions.

// planModel is a menu model over a workspace with: a proposed record that mentions
// "streeming" twice, a concept "streaming", and an ingested document that talks
// about streaming. KB_PROJECT=clasm.
func planModel(t *testing.T) (*tuiModel, string, *knowledge.KnowledgeBase) {
	t.Helper()
	t.Chdir(t.TempDir())
	t.Setenv("KB_PROJECT", "")
	kb, root := openWorkspaceKB(t)
	dir := filepath.Join(root, "agents", "projects", "clasm", "decisions")
	testRecord{ID: "0001", Project: "clasm", Title: "A decision", Status: "proposed", Trigger: "design",
		Body: "\nWe rely on streeming for the events, and streeming again.\n"}.write(t, dir)
	runIngest(t, kb, dir)
	if _, err := kb.AddConcept("streaming", "SSE"); err != nil {
		t.Fatal(err)
	}
	doc := filepath.Join(root, "docs", "note.md")
	if err := os.MkdirAll(filepath.Dir(doc), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(doc, []byte("# A note\n\nWe talk about streaming here, and streaming again.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := cmdDocument(kb, nil, false, []string{"ingest", doc, "--project", "clasm"}, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	t.Setenv("KB_PROJECT", "clasm")
	m, err := newTUIModel(kb, nil)
	if err != nil {
		t.Fatal(err)
	}
	next, _ := m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	return next.(*tuiModel), root, kb
}

// ─── ingest ──────────────────────────────────────────────────────────────────

func addRecordFile(t *testing.T, root string) {
	t.Helper()
	dir := filepath.Join(root, "agents", "projects", "clasm", "decisions")
	testRecord{ID: "0002", Project: "clasm", Title: "A new one", Status: "accepted", Trigger: "design",
		Body: "\nIt uses [[Fresh]] things.\n"}.write(t, dir)
}

// planIngestByCommand types `ingest NAME` on the command line, which plans first.
// The menu's Ingest does not: it ingests the workspace, as I does.
func planIngestByCommand(t *testing.T, m *tuiModel) *tuiModel {
	t.Helper()
	m, _ = press(t, m, append(append([]tea.Msg{ch(':')}, typed("ingest clasm")...), keyEnter)...)
	return m
}

func TestPlan_IngestShowsTheDryRunAndOnlyYApplies(t *testing.T) {
	m, root, kb := planModel(t)
	addRecordFile(t, root)
	m = planIngestByCommand(t, m)
	if m.state != viewPlan {
		t.Fatalf("state = %s, want the plan", viewStateNames[m.state])
	}
	v := m.View().Content
	for _, want := range []string{"dry run", "1 added", "concept: would create Fresh", "arrived accepted", "y apply"} {
		if !strings.Contains(v, want) {
			t.Errorf("the plan lacks %q:\n%s", want, v)
		}
	}
	if recs, _ := kb.ListRecords(knowledge.RecordFilter{}); len(recs) != 1 {
		t.Fatalf("the plan wrote: %d records in the database", len(recs))
	}
	if ok, _ := kb.HasConcept("Fresh"); ok {
		t.Fatal("the plan created a concept")
	}
	m, _ = press(t, m, ch('y'))
	if recs, _ := kb.ListRecords(knowledge.RecordFilter{}); len(recs) != 2 {
		t.Errorf("after y: %d records, want 2", len(recs))
	}
	if ok, _ := kb.HasConcept("Fresh"); !ok {
		t.Error("the concept was not created")
	}
	if m.state != viewText {
		t.Fatalf("state = %s, want the result", viewStateNames[m.state])
	}
	v = m.View().Content
	for _, want := range []string{"1 added", "concept: created Fresh", "equivalent:", "kb ingest clasm"} {
		if !strings.Contains(v, want) {
			t.Errorf("the result lacks %q:\n%s", want, v)
		}
	}
	m, _ = press(t, m, ch('q'))
	if m.state != viewMenu {
		t.Errorf("q from the result gave %s, want the menu", viewStateNames[m.state])
	}
}

func TestPlan_EveryCancelAppliesNothing(t *testing.T) {
	for name, key := range map[string]tea.Msg{"n": ch('n'), "q": ch('q'), "Esc": keyEsc} {
		t.Run(name, func(t *testing.T) {
			m, root, kb := planModel(t)
			addRecordFile(t, root)
			m = planIngestByCommand(t, m)
			m, cmd := press(t, m, key)
			if isQuit(cmd) || m.state != viewMenu {
				t.Fatalf("state %s (quit %v), want the menu", viewStateNames[m.state], isQuit(cmd))
			}
			if recs, _ := kb.ListRecords(knowledge.RecordFilter{}); len(recs) != 1 {
				t.Errorf("a cancel applied: %d records", len(recs))
			}
			if v := m.View().Content; !strings.Contains(v, "cancelled") || strings.Contains(v, "equivalent:") {
				t.Errorf("the screen should say cancelled and show no command:\n%s", v)
			}
		})
	}
}

func TestPlan_OnlyYApplies(t *testing.T) {
	m, root, kb := planModel(t)
	addRecordFile(t, root)
	m = planIngestByCommand(t, m)
	m, _ = press(t, m, keyEnter, ch('j'), ch('a'), tea.KeyPressMsg{Code: tea.KeySpace, Text: " "}) // nothing here applies
	if m.state != viewPlan {
		t.Fatalf("state = %s; a key that is not y must not leave the plan", viewStateNames[m.state])
	}
	if recs, _ := kb.ListRecords(knowledge.RecordFilter{}); len(recs) != 1 {
		t.Errorf("something applied: %d records", len(recs))
	}
	if _, cmd := press(t, m, keyCtrlC); !isQuit(cmd) {
		t.Error("Ctrl-C did not quit")
	}
}

// ─── record fuzzy-tag ────────────────────────────────────────────────────────

func TestPlan_RecordFuzzyTagReportsThenWrites(t *testing.T) {
	m, root, _ := planModel(t)
	file := filepath.Join(root, "agents", "projects", "clasm", "decisions", "0001-fixture.md")
	before, _ := os.ReadFile(file)
	m = openLeaf(t, m, "Records", "Fuzzy-tag…")
	if m.state != viewPlan {
		t.Fatalf("state = %s, want the plan", viewStateNames[m.state])
	}
	v := m.View().Content
	for _, want := range []string{"streaming ~ streeming", "nothing was written", "y apply"} {
		if !strings.Contains(v, want) {
			t.Errorf("the plan lacks %q:\n%s", want, v)
		}
	}
	if after, _ := os.ReadFile(file); string(after) != string(before) {
		t.Fatal("the plan wrote")
	}
	m, _ = press(t, m, ch('y'))
	after, _ := os.ReadFile(file)
	if !strings.Contains(string(after), "tags: [streaming]") {
		t.Errorf("the tag was not written:\n%s", after)
	}
	v = m.View().Content
	for _, want := range []string{"tagged 1 record", "kb ingest", "equivalent:  kb record fuzzy-tag --project clasm --write"} {
		if !strings.Contains(v, want) {
			t.Errorf("the result lacks %q:\n%s", want, v)
		}
	}
}

// With every scope the project is asked first, then the plan.
func TestPlan_WithEveryScopeTheProjectIsAskedFirst(t *testing.T) {
	m, _, _ := planModel(t)
	t.Setenv("KB_PROJECT", "")
	m = openRow(t, m, "Records")
	m, _ = press(t, m, ch('a')) // every scope
	for i := 0; i < 4; i++ {
		m, _ = press(t, m, ch('j'))
	}
	m, _ = press(t, m, keyEnter) // Fuzzy-tag…
	if m.state != viewForm || !strings.Contains(m.View().Content, "project") {
		t.Fatalf("state %s; the project should be asked:\n%s", viewStateNames[m.state], m.View().Content)
	}
	m, _ = press(t, m, append(typed("nosuch"), keyEnter)...)
	if m.state != viewForm || !strings.Contains(m.View().Content, "no project") {
		t.Errorf("an unknown project should be refused in the field:\n%s", m.View().Content)
	}
	m, _ = press(t, m, ctrlKey('u'))
	m, _ = press(t, m, append(typed("clasm"), keyEnter)...)
	if m.state != viewPlan || !strings.Contains(m.View().Content, "streeming") {
		t.Errorf("state %s; want the plan for clasm:\n%s", viewStateNames[m.state], m.View().Content)
	}
}

// ─── documents ───────────────────────────────────────────────────────────────

func TestPlan_DocumentTagPlansThenEditsTheFile(t *testing.T) {
	m, root, _ := planModel(t)
	doc := filepath.Join(root, "docs", "note.md")
	m = openLeaf(t, m, "Documents", "Tag…")
	if m.state != viewPlan {
		t.Fatalf("state = %s, want the plan", viewStateNames[m.state])
	}
	if v := m.View().Content; !strings.Contains(v, "would tag") || !strings.Contains(v, "streaming") {
		t.Errorf("the plan lacks the tag it would insert:\n%s", v)
	}
	if b, _ := os.ReadFile(doc); strings.Contains(string(b), "[[streaming]]") {
		t.Fatal("the plan wrote")
	}
	m, _ = press(t, m, ch('y'))
	if b, _ := os.ReadFile(doc); !strings.Contains(string(b), "[[streaming]]") {
		t.Errorf("the wikilink was not inserted:\n%s", b)
	}
	if !strings.Contains(m.View().Content, "equivalent:  kb document tag --project clasm") {
		t.Errorf("the equivalent command is missing:\n%s", m.View().Content)
	}
}

func TestPlan_DocumentFuzzyTagSaysWhenThereIsNothingToDo(t *testing.T) {
	m, _, _ := planModel(t)
	m = openLeaf(t, m, "Documents", "Fuzzy-tag…")
	if m.state != viewPlan || !strings.Contains(m.View().Content, "no changes") {
		t.Errorf("state %s; the plan should say there is nothing to do:\n%s", viewStateNames[m.state], m.View().Content)
	}
}

func TestPlan_DocumentIngestIsAFormThenAPlan(t *testing.T) {
	m, root, kb := planModel(t)
	fresh := filepath.Join(root, "docs", "second.md")
	if err := os.WriteFile(fresh, []byte("# Second\n\nA second note about nothing.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	m = openLeaf(t, m, "Documents", "Ingest a document…")
	if m.state != viewForm || !strings.Contains(m.View().Content, "path") {
		t.Fatalf("state %s; the path should be asked:\n%s", viewStateNames[m.state], m.View().Content)
	}
	m, _ = press(t, m, append(typed(fresh), keyEnter)...)
	m, _ = press(t, m, keyEnter) // project: the scope's clasm
	m, _ = press(t, m, keyEnter) // title: none
	if m.state != viewPlan || !strings.Contains(m.View().Content, "added") {
		t.Fatalf("state %s; want the plan:\n%s", viewStateNames[m.state], m.View().Content)
	}
	docs, _ := kb.Documents(0)
	if len(docs) != 1 {
		t.Fatalf("the plan ingested: %d documents", len(docs))
	}
	m, _ = press(t, m, ch('y'))
	if docs, _ = kb.Documents(0); len(docs) != 2 {
		t.Errorf("after y: %d documents, want 2", len(docs))
	}
}

// The command line offers a note frontmatter on a terminal; the interface cannot
// (the prompt would read the program's own keyboard), so the plan says that the
// file lacks it and where to add it (TODO, v0.0.23).
func TestPlan_DocumentIngestSaysWhenTheFileHasNoTitleAndWhereToAddOne(t *testing.T) {
	for name, tc := range map[string]struct {
		body string
		hint bool
	}{
		"no frontmatter block":  {"# Second\n\nA note.\n", true},
		"a block with no title": {"---\nauthor: Jane\n---\n\n# Second\n\nA note.\n", true},
		"a block with a title":  {"---\ntitle: Second\n---\n\n# Second\n\nA note.\n", false},
	} {
		t.Run(name, func(t *testing.T) {
			m, root, _ := planModel(t)
			fresh := filepath.Join(root, "docs", "second.md")
			if err := os.WriteFile(fresh, []byte(tc.body), 0o644); err != nil {
				t.Fatal(err)
			}
			m = openLeaf(t, m, "Documents", "Ingest a document…")
			m, _ = press(t, m, append(typed(fresh), keyEnter)...)
			m, _ = press(t, m, keyEnter)
			m, _ = press(t, m, keyEnter)
			if m.state != viewPlan {
				t.Fatalf("state %s:\n%s", viewStateNames[m.state], m.View().Content)
			}
			has := strings.Contains(m.View().Content, "Documents → Frontmatter…")
			if has != tc.hint {
				t.Errorf("hint shown = %v, want %v:\n%s", has, tc.hint, m.View().Content)
			}
		})
	}
}

// ─── the table and the legend ────────────────────────────────────────────────

func TestPlan_TheDocumentRowsAreAllBuilt(t *testing.T) {
	built := map[string]bool{}
	for _, it := range groupMenu("document") {
		built[it.Label] = it.Built
	}
	for label, want := range map[string]bool{"Ingest a document…": true, "Tag…": true, "Fuzzy-tag…": true, "Frontmatter…": true} {
		if built[label] != want {
			t.Errorf("Documents → %s built = %v, want %v", label, built[label], want)
		}
	}
	for _, it := range topMenu() {
		if it.Label == "Ingest" && !it.Built {
			t.Error("Ingest is not built")
		}
	}
	for _, it := range groupMenu("record") {
		if it.Label == "Fuzzy-tag…" && !it.Built {
			t.Error("Records → Fuzzy-tag… is not built")
		}
	}
}

// ─── the real binary ─────────────────────────────────────────────────────────

func TestBinary_TUIMenuIngestOnATerminal(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("pseudo-terminal test is Linux only")
	}
	builtKB(t)
	_, root, kb := planModel(t)
	addRecordFile(t, root)
	master, screen, wait := startOnATerminal(t, root, "-i")
	screen.waitFor(t, "bring the workspace's files into the database")
	master.WriteString("jjjjjjj\r") // Ingest is the eighth row
	screen.waitFor(t, "ingested the workspace: 1 added")
	if ok, _ := kb.HasConcept("Fresh"); !ok {
		t.Error("the ingest did not create the concept")
	}
	master.WriteString("q")
	if code := wait(); code != 0 {
		t.Errorf("exit = %d, want 0:\n%s", code, screen.text())
	}
}
