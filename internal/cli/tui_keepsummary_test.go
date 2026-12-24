package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// A summary a person wrote and did not approve is saved beside the document as
// NAME.section-ID.edited, the rule DR-0104 set for record edits.

const mySummary = "My unapproved summary."

// summaryKeptPath is beside the fixture's one document, whose workspace is not
// the current directory.
func summaryKeptPath(t *testing.T, m *tuiModel, id int64) string {
	t.Helper()
	d, err := m.kb.DocumentByID(1)
	if err != nil || d == nil {
		t.Fatalf("the fixture's document is missing: %v", err)
	}
	return filepath.Join(filepath.Dir(d.Path), fmt.Sprintf("note.section-%d.edited", id))
}

// writtenSummary is a model on the review screen holding a summary the person
// typed in the built-in text area and has not approved.
func writtenSummary(t *testing.T) (*tuiModel, string) {
	t.Helper()
	m, _, it := summaryModel(t)
	m, _ = press(t, m, keyEnter)
	m, _ = press(t, m, append(typed(mySummary), keyEnter)...)
	if m.state != viewSummary || !m.unit.reviewing {
		t.Fatalf("could not reach the review (%s)", viewStateNames[m.state])
	}
	return m, summaryKeptPath(t, m, it.ID)
}

func wantSummaryKept(t *testing.T, path string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil || strings.TrimSpace(string(got)) != mySummary {
		t.Errorf("the summary was not kept at %s: %q, %v", path, got, err)
	}
}

func TestKeepSummary_LeavingTheReviewSavesIt(t *testing.T) {
	for name, key := range map[string]tea.Msg{"n": ch('n'), "q": ch('q'), "Esc": keyEsc, "Q": ch('Q'), "Ctrl-C": keyCtrlC} {
		t.Run(name, func(t *testing.T) {
			m, kept := writtenSummary(t)
			m, _ = press(t, m, key)
			wantSummaryKept(t, kept)
			if !m.quitting && !strings.Contains(m.notice, filepath.Base(kept)) {
				t.Errorf("notice = %q, want it to name the .edited file", m.notice)
			}
		})
	}
}

// Writing a summary, pressing e and leaving the editor without a change must not
// discard what was written.
func TestKeepSummary_AnUnchangedSecondEditSavesIt(t *testing.T) {
	fakeEditorSeam(t, func(old string) string {
		if strings.Contains(old, mySummary) {
			return old
		}
		return strings.Replace(old, summarySourceMarker, mySummary+"\n\n"+summarySourceMarker, 1)
	})
	m, _, it := summaryModel(t)
	t.Setenv("EDITOR", "ed")
	m, cmd := press(t, m, keyEnter)
	m = doneEditor(t, m, cmd)
	m, cmd = press(t, m, ch('e'))
	m = doneEditor(t, m, cmd)
	// Either the review still holds it, or it is in the file.
	if m.unit != nil && m.unit.candidate == mySummary {
		return
	}
	wantSummaryKept(t, summaryKeptPath(t, m, it.ID))
}

// Nothing is saved for a summary that was approved, or for a draft that the
// person only looked at.
func TestKeepSummary_NothingToKeepSavesNothing(t *testing.T) {
	t.Run("approved", func(t *testing.T) {
		m, kept := writtenSummary(t)
		press(t, m, ch('y'))
		if _, err := os.Stat(kept); !os.IsNotExist(err) {
			t.Errorf("an approved summary left %s", kept)
		}
	})
	t.Run("a model's draft", func(t *testing.T) {
		m, kb, it := summaryModel(t)
		if err := kb.DraftDocumentSummary(it.ID, "A model's draft.", "model", nil); err != nil {
			t.Fatal(err)
		}
		m, _ = press(t, m, ch('q'), ch('q'))
		m = openLeaf(t, m, "Documents", "Review queue")
		press(t, m, keyEnter, ch('n'))
		if _, err := os.Stat(summaryKeptPath(t, m, it.ID)); !os.IsNotExist(err) {
			t.Error("a draft nobody changed was saved to a file")
		}
	})
}

// Text still in the built-in text area is kept too.
func TestKeepSummary_LeavingTheTextAreaSavesIt(t *testing.T) {
	for name, key := range map[string]tea.Msg{"Esc": keyEsc, "Ctrl-C": keyCtrlC} {
		t.Run(name, func(t *testing.T) {
			m, _, it := summaryModel(t)
			m, _ = press(t, m, keyEnter)
			m, _ = press(t, m, typed(mySummary)...)
			press(t, m, key)
			wantSummaryKept(t, summaryKeptPath(t, m, it.ID))
		})
	}
}

// As for a record (DR-0104), an editor that fails does not take the text with it.
func TestKeepSummary_AFailedEditorSavesIt(t *testing.T) {
	old := execEditor
	t.Cleanup(func() { execEditor = old })
	execEditor = func(argv []string, path string) tea.Cmd {
		return func() tea.Msg {
			b, _ := os.ReadFile(path)
			_ = os.WriteFile(path, []byte(strings.Replace(string(b), summarySourceMarker, mySummary+"\n\n"+summarySourceMarker, 1)), 0o644)
			return editorDoneMsg{err: fmt.Errorf("exit status 1")}
		}
	}
	m, _, it := summaryModel(t)
	t.Setenv("EDITOR", "ed")
	m, cmd := press(t, m, keyEnter)
	m = doneEditor(t, m, cmd)
	wantSummaryKept(t, summaryKeptPath(t, m, it.ID))
}
