package cli

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	knowledge "github.com/rsdoiel/knowledge"
)

// Editing a record from the TUI (recordedit.go has the parts that need no terminal).
// `e` copies the record's file to a draft, runs $VISUAL or $EDITOR on the draft with
// the interface suspended, checks what comes back, shows it as a diff, and writes it
// to the real file only on y.

// recordEdit is the edit in progress: what is being edited, its file as it was, the
// draft, and how a draft is checked and applied. A record and a note share the step
// and differ in those two functions.
type recordEdit struct {
	ref     string            // what the screens call it: a record's reference, a note's path
	rec     *knowledge.Record // the record, nil for a note
	root    string
	before  []byte // the file as it was when the editor started
	sum     string // sumBytes(before)
	draft   string // the draft's path
	path    string // the file being edited, beside which an unapplied draft is kept
	back    viewState
	waiting bool  // the editor is running
	invalid error // why the draft cannot be applied, when it cannot
	// validate checks a draft against the file as it was.
	validate func(before, after []byte) error
	// apply puts a validated draft in the file and the database; on a conflict it
	// returns the NAME.edited path and an error wrapping errEditConflict.
	apply func(sum string, draft []byte) (edited string, err error)
	// reload refreshes the list the edit began on once it is over.
	reload func()
}

// editSelected starts editing the record under the cursor on the Records screen or a
// project's Records tab.
func (m *tuiModel) editSelected() (tea.Model, tea.Cmd) {
	ref, ok := m.selectedRecordRef()
	if !ok {
		return m, nil
	}
	return m.startRecordEdit(ref, m.state)
}

/** startRecordEdit begins an edit of the record with that reference: it refuses a
 * record that is not proposed and a missing editor, otherwise copies the file to a
 * draft and runs the editor on it.
 *
 * Parameters:
 *   ref (string) — the record's qualified reference, such as clasm/DR-0001
 *   back (viewState) — the screen to return to when the edit ends
 *
 * Returns:
 *   (tea.Model, tea.Cmd) — the model and the command that runs the editor, if any
 *
 * Example:
 *   return m.startRecordEdit("clasm/DR-0001", viewRecordScope)
 */
func (m *tuiModel) startRecordEdit(ref string, back viewState) (tea.Model, tea.Cmd) {
	rec, err := resolveRecordForWrite(m.kb, ref, recordFlags{})
	if err != nil {
		m.notice = err.Error()
		return m, nil
	}
	root := recordRoot(m.kb, recordFlags{})
	rf, raw, err := loadRecordFile(root, rec)
	if err != nil {
		m.notice = err.Error()
		return m, nil
	}
	if err := recordEditRefusal(rf.Record.Status); err != nil {
		m.notice = fmt.Sprintf("%s: %v", ref, err)
		return m, nil
	}
	argv := editorArgv()
	if argv == nil {
		m.notice = "no editor: set $VISUAL or $EDITOR and start kb again"
		return m, nil
	}
	f, err := os.CreateTemp("", "kb-edit-*-"+filepath.Base(rec.Path))
	if err != nil {
		m.notice = fmt.Sprintf("cannot make a draft for the editor: %v", err)
		return m, nil
	}
	_, werr := f.Write(raw)
	if cerr := f.Close(); werr == nil {
		werr = cerr
	}
	if werr != nil {
		os.Remove(f.Name())
		m.notice = fmt.Sprintf("cannot make a draft for the editor: %v", werr)
		return m, nil
	}
	m.edit = &recordEdit{ref: ref, rec: rec, root: root, before: raw, sum: sumBytes(raw), draft: f.Name(), path: filepath.Join(root, rec.Path), back: back, waiting: true,
		validate: func(before, after []byte) error { return validateEditedRecord(before, after, rec.Path) },
		apply: func(sum string, draft []byte) (string, error) {
			return applyRecordEdit(m.kb, rec, root, sum, draft)
		},
		reload: func() {
			m.reviewRef, m.reviewRec = ref, rec
			m.reloadRecords()
		},
	}
	m.dl.Log("tui_record_edit_start", map[string]any{"ref": ref, "bytes": len(raw)})
	return m, execEditor(argv, f.Name())
}

// finishEditor takes the editor's answer: no change ends the edit; a draft that does
// not validate is explained; one that does is shown as a diff.
func (m *tuiModel) finishEditor(msg editorDoneMsg) (tea.Model, tea.Cmd) {
	e := m.edit
	e.waiting = false
	if msg.err != nil {
		return m.leaveEdit("the editor failed (%v); %s is unchanged", msg.err, e.ref)
	}
	draft, err := os.ReadFile(e.draft)
	if err != nil {
		return m.leaveEdit("cannot read the draft: %v; %s is unchanged", err, e.ref)
	}
	if bytes.Equal(draft, e.before) {
		return m.leaveEdit("no changes: %s is unchanged (a GUI editor needs its wait flag, such as code --wait)", e.ref)
	}
	e.invalid = e.validate(e.before, draft)
	m.dl.Log("tui_record_edit_done", map[string]any{"ref": e.ref, "bytes": len(draft), "valid": e.invalid == nil})
	m.showEditDiff(string(draft))
	m.setState(viewRecordEdit)
	return m, nil
}

// showEditDiff fills the viewer with the diff of the file against the draft, or with
// the reason the draft is refused.
func (m *tuiModel) showEditDiff(draft string) {
	e := m.edit
	var lines []string
	if e.invalid != nil {
		lines = []string{"This draft cannot be used:", "", e.invalid.Error(), "",
			"Your changes are still in the draft: e opens the editor on it again."}
	} else {
		lines = lineDiff(string(e.before), draft)
	}
	h := m.bodyHeight()
	if h <= 0 {
		h = 20
	}
	vp := viewport.New(viewport.WithWidth(m.cols()-4), viewport.WithHeight(h))
	vp.SetContent(strings.Join(lines, "\n"))
	m.text = vp
}

// keepDraft saves a draft that is about to be dropped beside the file, as
// NAME.edited, and returns where the person's text now is. It returns "" when there
// is nothing to keep: the draft is unchanged, unreadable, or already in the file.
func (m *tuiModel) keepDraft() string {
	e := m.edit
	if e == nil {
		return ""
	}
	draft, err := os.ReadFile(e.draft)
	if err != nil || bytes.Equal(draft, e.before) {
		return ""
	}
	if current, err := os.ReadFile(e.path); err == nil && bytes.Equal(draft, current) {
		return ""
	}
	kept, err := saveEdited(e.path, draft)
	if err != nil {
		m.dl.Log("tui_record_edit_keep_failed", map[string]any{"ref": e.ref, "error": err.Error()})
		return e.draft
	}
	return kept
}

// leaveEdit keeps an unapplied draft, removes the temporary copy, goes back to the
// screen the edit began on, reloads its list and says what happened.
func (m *tuiModel) leaveEdit(format string, args ...any) (tea.Model, tea.Cmd) {
	e := m.edit
	if e == nil {
		return m, nil
	}
	kept := m.keepDraft()
	m.edit = nil
	// The temporary copy stays only when it could not be saved anywhere else.
	if kept != e.draft {
		os.Remove(e.draft)
	}
	m.setState(e.back)
	if e.reload != nil {
		e.reload()
	}
	m.notice = fmt.Sprintf(format, args...)
	if kept != "" && !strings.Contains(m.notice, kept) {
		m.notice += "; your version is saved as " + kept
	}
	return m, nil
}

// updateRecordEdit handles a key on the diff screen: y applies a draft that
// validated; e opens the editor on the draft again; n, q and Esc discard it; the
// scrolling keys move the diff. Enter does nothing, so a habitual key cannot apply a
// write.
func (m *tuiModel) updateRecordEdit(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	e := m.edit
	if e == nil {
		m.setState(viewRecordScope)
		return m, nil
	}
	switch msg.String() {
	case "y":
		if e.invalid != nil {
			return m, nil
		}
		return m.applyEdit()
	case "e":
		argv := editorArgv()
		if argv == nil {
			m.notice = "no editor: set $VISUAL or $EDITOR and start kb again"
			return m, nil
		}
		e.waiting = true
		return m, execEditor(argv, e.draft)
	case "n", "q", "esc":
		return m.leaveEdit("%s is unchanged", e.ref)
	case "enter":
		return m, nil
	}
	var cmd tea.Cmd
	m.text, cmd = m.text.Update(msg)
	return m, cmd
}

// applyEdit writes the draft to the record's file, if the file is still as it was.
func (m *tuiModel) applyEdit() (tea.Model, tea.Cmd) {
	e := m.edit
	draft, err := os.ReadFile(e.draft)
	if err != nil {
		return m.leaveEdit("cannot read the draft: %v; %s is unchanged", err, e.ref)
	}
	// The draft is checked again: it is read from disk, and an editor may have been
	// left running on it.
	if err := e.validate(e.before, draft); err != nil {
		e.invalid = err
		m.showEditDiff(string(draft))
		return m, nil
	}
	_, err = e.apply(e.sum, draft)
	switch {
	case errors.Is(err, errEditConflict):
		m.dl.Log("tui_record_edit_conflict", map[string]any{"ref": e.ref})
		return m.leaveEdit("%s: %v", e.ref, err)
	case err != nil:
		return m.leaveEdit("%s: %v", e.ref, err)
	}
	m.dl.Log("tui_record_edit_applied", map[string]any{"ref": e.ref, "bytes": len(draft)})
	return m.leaveEdit("✓ %s updated from your edit", e.ref)
}

// recordEditScreen is the diff, or the reason the draft is refused.
func (m *tuiModel) recordEditScreen() (string, []string) {
	title := "edit " + m.edit.ref
	return title, strings.Split(strings.TrimRight(m.text.View(), "\n"), "\n")
}

// recordEditLegend names the keys of the diff screen.
func (m *tuiModel) recordEditLegend() string {
	if m.edit != nil && m.edit.invalid != nil {
		return "e edit again   n q Esc discard   Ctrl-C quit"
	}
	return "↑/↓ j/k scroll   space page   y apply   e edit again   n q Esc discard   Ctrl-C quit"
}
