package cli

import (
	"errors"
	"os"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// An edit that ends without being applied keeps the person's text beside the file
// as NAME.edited (knowledge issue #6).

// editedDraft opens an edit of clasm/DR-0001 that changes its context line.
func editedDraft(t *testing.T) (*tuiModel, string) {
	t.Helper()
	m, root := draftEditModel(t)
	fakeDraftEditor(t, func(call int, path string) { amendFile(t, path, oldLine, newLine) })
	return pressE(t, m, "clasm/DR-0001"), root
}

func keptPath(root, name string) string {
	return strings.TrimSuffix(realPath(root, "0001"), ".md") + name
}

func wantKept(t *testing.T, path string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(got), newLine) {
		t.Errorf("the person's version was not kept at %s: %v", path, err)
	}
}

func TestKeepDraft_DiscardingSavesItBesideTheRecord(t *testing.T) {
	for name, key := range map[string]tea.Msg{"n": ch('n'), "q": ch('q'), "Esc": keyEsc, "Ctrl-C": keyCtrlC} {
		t.Run(name, func(t *testing.T) {
			m, root := editedDraft(t)
			m, _ = press(t, m, key)
			wantKept(t, keptPath(root, ".edited"))
			if name != "Ctrl-C" && !strings.Contains(m.notice, "0001-fixture.edited") {
				t.Errorf("notice = %q, want it to name the .edited file", m.notice)
			}
		})
	}
}

func TestKeepDraft_AnEarlierEditedFileIsNotOverwritten(t *testing.T) {
	m, root := editedDraft(t)
	if err := os.WriteFile(keptPath(root, ".edited"), []byte("an earlier one"), 0o644); err != nil {
		t.Fatal(err)
	}
	m, _ = press(t, m, ch('n'))
	if got, _ := os.ReadFile(keptPath(root, ".edited")); string(got) != "an earlier one" {
		t.Errorf("the earlier .edited file was overwritten:\n%s", got)
	}
	wantKept(t, keptPath(root, "-2.edited"))
	if !strings.Contains(m.notice, "-2.edited") {
		t.Errorf("notice = %q", m.notice)
	}
}

func TestKeepDraft_AConflictDoesNotOverwriteAnEarlierEditedFile(t *testing.T) {
	m, root := editedDraft(t)
	if err := os.WriteFile(keptPath(root, ".edited"), []byte("an earlier one"), 0o644); err != nil {
		t.Fatal(err)
	}
	amendFile(t, realPath(root, "0001"), oldLine, "a model's edit.")
	m, _ = press(t, m, ch('y'))
	if got, _ := os.ReadFile(keptPath(root, ".edited")); string(got) != "an earlier one" {
		t.Errorf("the earlier .edited file was overwritten:\n%s", got)
	}
	wantKept(t, keptPath(root, "-2.edited"))
	if _, err := os.Stat(keptPath(root, "-3.edited")); !os.IsNotExist(err) {
		t.Error("the draft was saved twice")
	}
}

func TestKeepDraft_AFailedWriteKeepsTheTextAndNamesIt(t *testing.T) {
	m, root := editedDraft(t)
	m.edit.apply = func(string, []byte) (string, error) { return "", errors.New("disk full") }
	m, _ = press(t, m, ch('y'))
	wantKept(t, keptPath(root, ".edited"))
	if !strings.Contains(m.notice, "disk full") || !strings.Contains(m.notice, ".edited") {
		t.Errorf("notice = %q, want the failure and the .edited file", m.notice)
	}
}

func TestKeepDraft_AFailedEditorKeepsWhatWasSaved(t *testing.T) {
	m, root := draftEditModel(t)
	fakeDraftEditor(t, func(call int, path string) { amendFile(t, path, oldLine, newLine) })
	selectRef(t, m, "clasm/DR-0001")
	m, cmd := press(t, m, ch('e'))
	cmd()
	next, _ := m.Update(editorDoneMsg{err: errors.New("exit status 1")})
	m = next.(*tuiModel)
	wantKept(t, keptPath(root, ".edited"))
	if !strings.Contains(m.notice, ".edited") {
		t.Errorf("notice = %q", m.notice)
	}
}

func TestKeepDraft_NothingIsKeptWhenAppliedOrUnchanged(t *testing.T) {
	m, root := editedDraft(t)
	press(t, m, ch('y'))
	if _, err := os.Stat(keptPath(root, ".edited")); !os.IsNotExist(err) {
		t.Error("an applied edit left a .edited file")
	}

	m, root = draftEditModel(t)
	fakeDraftEditor(t, nil)
	m = pressE(t, m, "clasm/DR-0001")
	if _, err := os.Stat(keptPath(root, ".edited")); !os.IsNotExist(err) {
		t.Error("an unchanged draft left a .edited file")
	}
	if !strings.Contains(m.notice, "--wait") {
		t.Errorf("notice = %q, want it to mention the editor's wait flag", m.notice)
	}
}
