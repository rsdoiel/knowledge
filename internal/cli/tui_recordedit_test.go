package cli

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// Editing a record from the TUI: `e` opens $VISUAL or $EDITOR on a draft copy,
// the draft is checked and shown as a diff, and only `y` puts it in the file.
// The editor is replaced by a stand-in through the execEditor seam, so each test
// drives the real model and reads the real files.

// draftEditor records what the stand-in editor was asked to open and runs edit when
// the TUI would have let the editor run (the command is executed).
type draftEditor struct {
	calls int
	paths []string
}

// fakeDraftEditor replaces execEditor. edit is called with the call number (from 1)
// and the draft's path, as the editor would, before the done message is delivered.
func fakeDraftEditor(t *testing.T, edit func(call int, path string)) *draftEditor {
	t.Helper()
	s := &draftEditor{}
	old := execEditor
	execEditor = func(argv []string, path string) tea.Cmd {
		s.calls++
		call := s.calls
		s.paths = append(s.paths, path)
		return func() tea.Msg {
			if edit != nil {
				edit(call, path)
			}
			return editorDoneMsg{}
		}
	}
	t.Cleanup(func() { execEditor = old })
	return s
}

// amendFile replaces the first from with to in a file.
func amendFile(t *testing.T, path, from, to string) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), from) {
		t.Fatalf("%q is not in %s:\n%s", from, path, b)
	}
	if err := os.WriteFile(path, []byte(strings.Replace(string(b), from, to, 1)), 0o644); err != nil {
		t.Fatal(err)
	}
}

// draftEditModel is writeModel with an editor configured: 0001 proposed, 0002 accepted,
// 0003 superseded.
func draftEditModel(t *testing.T) (*tuiModel, string) {
	t.Helper()
	t.Setenv("VISUAL", "")
	t.Setenv("EDITOR", "stand-in-editor")
	return writeModel(t)
}

func realPath(root, id string) string {
	return filepath.Join(root, "agents", "clasm", "decisions", id+"-fixture.md")
}

// pressE presses e on a record and delivers the editor's answer, returning the
// model at whatever screen that leaves it on.
func pressE(t *testing.T, m *tuiModel, ref string) *tuiModel {
	t.Helper()
	selectRef(t, m, ref)
	m, cmd := press(t, m, ch('e'))
	if cmd == nil {
		return m
	}
	next, _ := m.Update(cmd())
	return next.(*tuiModel)
}

const (
	oldLine = "Fixture record 0001."
	newLine = "Fixture record 0001, amended."
)

func TestEdit_AProposedRecordIsEditedThroughADraftAndAppliedOnY(t *testing.T) {
	m, root := draftEditModel(t)
	real := realPath(root, "0001")
	before, _ := os.ReadFile(real)
	var draftPath string
	seam := fakeDraftEditor(t, func(call int, path string) {
		draftPath = path
		// The real file is not touched while the editor runs.
		if now, _ := os.ReadFile(real); string(now) != string(before) {
			t.Error("the real file changed while the editor was open")
		}
		if path == real {
			t.Error("the editor was opened on the real file, not a draft")
		}
		if !strings.HasSuffix(path, "0001-fixture.md") {
			t.Errorf("the draft should keep the record's file name for highlighting: %s", path)
		}
		amendFile(t, path, oldLine, newLine)
	})
	m = pressE(t, m, "clasm/DR-0001")
	if seam.calls != 1 {
		t.Fatalf("the editor was started %d times, want 1", seam.calls)
	}
	if m.state != viewRecordEdit {
		t.Fatalf("state = %s, want the diff screen", viewStateNames[m.state])
	}
	v := m.View().Content
	for _, want := range []string{"-**Context.** " + oldLine, "+**Context.** " + newLine, "y apply", "discard"} {
		if !strings.Contains(v, want) {
			t.Errorf("the diff screen lacks %q:\n%s", want, v)
		}
	}
	if now, _ := os.ReadFile(real); string(now) != string(before) {
		t.Fatal("the real file changed before y")
	}

	m, _ = press(t, m, ch('y'))
	if m.state != viewRecordScope {
		t.Errorf("state after y = %s, want the Records screen", viewStateNames[m.state])
	}
	if got := readFixture(t, root, "clasm", "0001"); !strings.Contains(got, newLine) {
		t.Errorf("the file was not updated:\n%s", got)
	}
	rec, err := resolveRecordForWrite(m.kb, "clasm/DR-0001", recordFlags{})
	if err != nil || !strings.Contains(rec.Body, "amended") {
		t.Errorf("the database was not updated: %v", err)
	}
	if !strings.Contains(m.notice, "clasm/DR-0001") {
		t.Errorf("notice = %q, want it to name the record", m.notice)
	}
	if _, err := os.Stat(draftPath); !os.IsNotExist(err) {
		t.Errorf("the draft was left behind: %s", draftPath)
	}
}

func TestEdit_NQAndEscDiscardTheDraftAndChangeNothing(t *testing.T) {
	for name, key := range map[string]tea.Msg{"n": ch('n'), "q": ch('q'), "Esc": keyEsc} {
		t.Run(name, func(t *testing.T) {
			m, root := draftEditModel(t)
			before, _ := os.ReadFile(realPath(root, "0001"))
			var draftPath string
			fakeDraftEditor(t, func(call int, path string) {
				draftPath = path
				amendFile(t, path, oldLine, newLine)
			})
			m = pressE(t, m, "clasm/DR-0001")
			if m.state != viewRecordEdit {
				t.Fatalf("state = %s, want the diff screen", viewStateNames[m.state])
			}
			m, _ = press(t, m, key)
			if m.state != viewRecordScope {
				t.Errorf("state = %s, want the Records screen", viewStateNames[m.state])
			}
			if now, _ := os.ReadFile(realPath(root, "0001")); string(now) != string(before) {
				t.Error("the real file changed on a discard")
			}
			if _, err := os.Stat(draftPath); !os.IsNotExist(err) {
				t.Errorf("the draft was left behind: %s", draftPath)
			}
			if !strings.Contains(m.notice, "unchanged") {
				t.Errorf("notice = %q, want it to say the record is unchanged", m.notice)
			}
		})
	}
}

func TestEdit_EnterDoesNotApply(t *testing.T) {
	m, root := draftEditModel(t)
	before, _ := os.ReadFile(realPath(root, "0001"))
	fakeDraftEditor(t, func(call int, path string) { amendFile(t, path, oldLine, newLine) })
	m = pressE(t, m, "clasm/DR-0001")
	m, _ = press(t, m, keyEnter)
	if m.state != viewRecordEdit {
		t.Errorf("Enter left the diff screen (state %s)", viewStateNames[m.state])
	}
	if now, _ := os.ReadFile(realPath(root, "0001")); string(now) != string(before) {
		t.Error("Enter applied the edit")
	}
}

func TestEdit_NoChangeSaysSoAndEndsThere(t *testing.T) {
	m, root := draftEditModel(t)
	before, _ := os.ReadFile(realPath(root, "0001"))
	var draftPath string
	fakeDraftEditor(t, func(call int, path string) { draftPath = path })
	m = pressE(t, m, "clasm/DR-0001")
	if m.state != viewRecordScope || !strings.Contains(m.notice, "no changes") {
		t.Errorf("state %s, notice %q; want the Records screen and 'no changes'", viewStateNames[m.state], m.notice)
	}
	if now, _ := os.ReadFile(realPath(root, "0001")); string(now) != string(before) {
		t.Error("the file changed")
	}
	if _, err := os.Stat(draftPath); !os.IsNotExist(err) {
		t.Errorf("the draft was left behind: %s", draftPath)
	}
}

func TestEdit_AnInvalidDraftIsRefusedWithTheReasonAndCanBeEditedAgain(t *testing.T) {
	m, root := draftEditModel(t)
	before, _ := os.ReadFile(realPath(root, "0001"))
	seam := fakeDraftEditor(t, func(call int, path string) {
		switch call {
		case 1: // tries to accept the record by hand
			amendFile(t, path, "status: proposed", "status: accepted")
		case 2: // the second pass keeps the first pass's text, repairs the status and edits the body
			amendFile(t, path, "status: accepted", "status: proposed")
			amendFile(t, path, oldLine, newLine)
		}
	})
	m = pressE(t, m, "clasm/DR-0001")
	v := m.View().Content
	if !strings.Contains(v, "status") || !strings.Contains(v, "edit again") {
		t.Errorf("the refusal should name the field and offer to edit again:\n%s", v)
	}
	if strings.Contains(v, "y apply") {
		t.Errorf("an invalid draft must not offer to apply:\n%s", v)
	}
	m, _ = press(t, m, ch('y'))
	if now, _ := os.ReadFile(realPath(root, "0001")); string(now) != string(before) {
		t.Fatal("y applied an invalid draft")
	}

	// e reopens the same draft, the person's changes still in it.
	m, cmd := press(t, m, ch('e'))
	if cmd == nil {
		t.Fatal("e did not reopen the editor")
	}
	next, _ := m.Update(cmd())
	m = next.(*tuiModel)
	if seam.calls != 2 || seam.paths[0] != seam.paths[1] {
		t.Fatalf("calls %d, paths %v: want the same draft opened twice", seam.calls, seam.paths)
	}
	if m.state != viewRecordEdit || !strings.Contains(m.View().Content, "y apply") {
		t.Errorf("after the repair the screen should offer to apply:\n%s", m.View().Content)
	}
	if now, _ := os.ReadFile(realPath(root, "0001")); string(now) != string(before) {
		t.Error("the real file changed before y")
	}
}

func TestEdit_RefusesWhatIsNotProposed(t *testing.T) {
	m, root := draftEditModel(t)
	seam := fakeDraftEditor(t, nil)
	for ref, want := range map[string]string{"clasm/DR-0002": "supersede", "clasm/DR-0003": "supersede"} {
		before, _ := os.ReadFile(realPath(root, ref[len("clasm/DR-"):]))
		m = pressE(t, m, ref)
		if m.state != viewRecordScope || !strings.Contains(m.notice, want) {
			t.Errorf("%s: state %s, notice %q; want the Records screen and a reason with %q", ref, viewStateNames[m.state], m.notice, want)
		}
		after, _ := os.ReadFile(realPath(root, ref[len("clasm/DR-"):]))
		if string(after) != string(before) {
			t.Errorf("%s changed", ref)
		}
	}
	if seam.calls != 0 {
		t.Errorf("the editor was started %d times for records that may not be edited", seam.calls)
	}
}

func TestEdit_NoEditorConfiguredSaysSo(t *testing.T) {
	m, _ := draftEditModel(t)
	t.Setenv("VISUAL", "")
	t.Setenv("EDITOR", "")
	seam := fakeDraftEditor(t, nil)
	m = pressE(t, m, "clasm/DR-0001")
	if seam.calls != 0 {
		t.Error("an editor was started with none configured")
	}
	if m.state != viewRecordScope || !strings.Contains(m.notice, "EDITOR") {
		t.Errorf("state %s, notice %q; want the Records screen and a note about $EDITOR", viewStateNames[m.state], m.notice)
	}
}

func TestEdit_AChangeMadeMeanwhileIsNotOverwritten(t *testing.T) {
	m, root := draftEditModel(t)
	real := realPath(root, "0001")
	fakeDraftEditor(t, func(call int, path string) { amendFile(t, path, oldLine, "Fixture record 0001, my edit.") })
	m = pressE(t, m, "clasm/DR-0001")
	// A model amends the real file while the diff is on screen.
	amendFile(t, real, oldLine, "Fixture record 0001, a model's edit.")
	m, _ = press(t, m, ch('y'))
	if got, _ := os.ReadFile(real); !strings.Contains(string(got), "a model's edit") || strings.Contains(string(got), "my edit") {
		t.Errorf("the real file was overwritten:\n%s", got)
	}
	edited := strings.TrimSuffix(real, ".md") + ".edited"
	if got, err := os.ReadFile(edited); err != nil || !strings.Contains(string(got), "my edit") {
		t.Errorf("the person's version was not kept at %s: %v", edited, err)
	}
	if !strings.Contains(m.notice, ".edited") {
		t.Errorf("notice = %q, want it to name the .edited file", m.notice)
	}
	rec, _ := resolveRecordForWrite(m.kb, "clasm/DR-0001", recordFlags{})
	if strings.Contains(rec.Body, "my edit") {
		t.Error("the database took the draft despite the conflict")
	}
}

func TestEdit_TheLegendsOfferE(t *testing.T) {
	m, _ := draftEditModel(t)
	if v := m.View().Content; !strings.Contains(v, "e edit") {
		t.Errorf("the Records screen legend lacks 'e edit':\n%s", v)
	}
	tab := browserAt(t, viewRecords)
	if v := tab.View().Content; !strings.Contains(v, "e edit") {
		t.Errorf("a project's Records tab legend lacks 'e edit':\n%s", v)
	}
}

func TestEdit_FromTheBuiltInViewerWhileReading(t *testing.T) {
	fakePagerSeam(t)
	m, root := draftEditModel(t)
	t.Setenv("KB_PAGER", "")
	t.Setenv("PATH", t.TempDir()) // no bat, no less: the built-in viewer
	fakeDraftEditor(t, func(call int, path string) { amendFile(t, path, oldLine, newLine) })
	selectRef(t, m, "clasm/DR-0001")
	m, _ = press(t, m, keyEnter)
	if m.state != viewText {
		t.Fatalf("state = %s, want the built-in viewer", viewStateNames[m.state])
	}
	if v := m.View().Content; !strings.Contains(v, "e edit") {
		t.Errorf("the viewer legend lacks 'e edit' while reading:\n%s", v)
	}
	m, cmd := press(t, m, ch('e'))
	if cmd == nil {
		t.Fatal("e in the viewer did not start the editor")
	}
	next, _ := m.Update(cmd())
	m = next.(*tuiModel)
	if m.state != viewRecordEdit {
		t.Fatalf("state = %s, want the diff screen", viewStateNames[m.state])
	}
	m, _ = press(t, m, ch('y'))
	if m.state != viewRecordScope {
		t.Errorf("state after y = %s, want back on the Records screen", viewStateNames[m.state])
	}
	if got := readFixture(t, root, "clasm", "0001"); !strings.Contains(got, newLine) {
		t.Errorf("the file was not updated:\n%s", got)
	}
}

func TestEdit_TheViewerDoesNotOfferEWhileChoosingAStatus(t *testing.T) {
	fakePagerSeam(t)
	m, _ := draftEditModel(t)
	t.Setenv("KB_PAGER", "")
	t.Setenv("PATH", t.TempDir())
	selectRef(t, m, "clasm/DR-0001")
	m, _ = press(t, m, ch('s'))
	if m.state != viewText {
		t.Fatalf("state = %s, want the built-in viewer", viewStateNames[m.state])
	}
	if v := m.View().Content; strings.Contains(v, "e edit") {
		t.Errorf("a status review offered e edit:\n%s", v)
	}
	if _, cmd := press(t, m, ch('e')); cmd != nil {
		t.Error("e started an editor during a status review")
	}
}

// A real editor process on a real terminal: the stand-in proves the logic, this
// proves the hand-off (the interface suspends, the program runs on the draft, the
// interface resumes with the diff).
func TestBinary_TUIEditARecordWithARealEditorProcess(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("pseudo-terminal test is Linux only")
	}
	_, root := fixtureWorkspace(t, "clasm",
		testRecord{ID: "0001", Title: "The proposed one", Kind: "decision", Trigger: "design", Status: "proposed", Date: "2026-08-01"})
	script := filepath.Join(t.TempDir(), "editor.sh")
	body := "#!/bin/sh\nsed -i 's/Fixture record 0001\\./Fixture record 0001, amended by a real editor./' \"$1\"\n"
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("VISUAL", "")
	t.Setenv("EDITOR", script)
	real := realPath(root, "0001")
	before, _ := os.ReadFile(real)

	master, screen, wait := startOnATerminal(t, root, "-i", "record", "pending")
	screen.waitFor(t, "The proposed one")
	master.WriteString("e")
	screen.waitFor(t, "amended by a real editor")
	screen.waitFor(t, "y apply")
	if now, _ := os.ReadFile(real); string(now) != string(before) {
		t.Error("the file changed before y")
	}
	master.WriteString("y")
	screen.waitFor(t, "updated from your edit")
	if got, _ := os.ReadFile(real); !strings.Contains(string(got), "amended by a real editor") {
		t.Errorf("the file was not updated:\n%s", got)
	}
	master.WriteString("qqq")
	if code := wait(); code != 0 {
		t.Errorf("exit = %d, want 0:\n%s", code, screen.text())
	}
}
