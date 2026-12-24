package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	knowledge "github.com/rsdoiel/knowledge"
	"gopkg.in/yaml.v3"
)

// A project's Plans and Notes tabs. Plans are the project's records of kind design
// and plan, so everything a record can do from the Records tab works on them; Notes
// are the project's documents that live under notes/. Both read the database. Files
// on disk that are not in it, or have changed since, are counted at the top of the
// tab and i ingests them; a file edited from the tab is ingested again by the edit
// itself. Opening a tab writes nothing.

// documentItem is one note in the Notes list.
type documentItem struct{ d knowledge.Document }

func (i documentItem) Title() string       { return i.d.Title }
func (i documentItem) Description() string { return i.d.Path }
func (i documentItem) FilterValue() string { return i.d.Title + " " + i.d.Path }

// planFileItem is a row of the Plans tab for a file under design/ or plans/ that
// is not a record. It has no status: it can be read and edited, and nothing else.
type planFileItem struct{ d knowledge.Document }

func (i planFileItem) Title() string       { return i.d.Title }
func (i planFileItem) Description() string { return "not a record · " + i.d.Path }
func (i planFileItem) FilterValue() string { return i.d.Title + " " + i.d.Path }

// planFiles are the markdown files under a project's design and plans directories
// that are not records, dated names first, newest at the top. index.md and files named as
// records (DS-NNNN-slug.md, PL-NNNN-slug.md) are left out.
func planFiles(root string, p knowledge.Project, records []knowledge.Record) []knowledge.Document {
	isRecord := map[string]bool{}
	for _, r := range records {
		isRecord[filepath.ToSlash(r.Path)] = true
	}
	var out []knowledge.Document
	for _, sub := range []string{"design", "plans"} {
		_ = filepath.WalkDir(filepath.Join(projectDir(root, p.Name), sub), func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.EqualFold(filepath.Ext(path), ".md") || d.Name() == "index.md" {
				return nil
			}
			// A record file waiting for ingest is counted above the list instead.
			if isDesignOrPlanFileName(d.Name()) && isRecordFileName(d.Name()) {
				return nil
			}
			rel, rerr := filepath.Rel(root, path)
			if rerr != nil || isRecord[filepath.ToSlash(rel)] {
				return nil
			}
			out = append(out, knowledge.Document{ProjectID: p.ID, Path: rel, Title: markdownTitle(path)})
			return nil
		})
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := filepath.Base(out[i].Path), filepath.Base(out[j].Path)
		if da, db := startsWithDigit(a), startsWithDigit(b); da != db {
			return da
		}
		return a > b
	})
	return out
}

// startsWithDigit reports whether a file name opens with a date or number.
func startsWithDigit(name string) bool { return name != "" && name[0] >= '0' && name[0] <= '9' }

// markdownTitle is a file's front matter title, else its first level one heading,
// else its name.
func markdownTitle(path string) string {
	raw, err := os.ReadFile(path)
	if err != nil {
		return filepath.Base(path)
	}
	lines := strings.Split(strings.ReplaceAll(strings.TrimPrefix(string(raw), "\xef\xbb\xbf"), "\r\n", "\n"), "\n")
	if len(lines) > 0 && lines[0] == "---" {
		for i := 1; i < len(lines); i++ {
			if lines[i] != "---" {
				continue
			}
			var front struct {
				Title string `yaml:"title"`
			}
			if yaml.Unmarshal([]byte(strings.Join(lines[1:i], "\n")), &front) == nil && front.Title != "" {
				return front.Title
			}
			lines = lines[i+1:]
			break
		}
	}
	for _, l := range lines {
		if t, ok := strings.CutPrefix(l, "# "); ok {
			return strings.TrimSpace(t)
		}
	}
	return filepath.Base(path)
}

// projectDir is a project's directory under the workspace root.
func projectDir(root, project string) string {
	return filepath.Join(root, "agents", "projects", project)
}

// isNotePath reports whether a stored document path is a note: a file in a
// directory named notes.
func isNotePath(path string) bool {
	for _, part := range strings.Split(filepath.ToSlash(filepath.Dir(path)), "/") {
		if part == "notes" {
			return true
		}
	}
	return false
}

/** validateEditedNote checks a draft of a note. A note needs no frontmatter, so the
 * draft only has to be more than whitespace and, if it opens a frontmatter block,
 * the block must close and parse as YAML.
 *
 * Parameters:
 *   before ([]byte) — the note as it was (unused: a note has no identity to keep)
 *   after ([]byte) — the draft
 *
 * Returns:
 *   error — nil when the draft may be applied; otherwise what is wrong
 *
 * Example:
 *   if err := validateEditedNote(raw, draft); err != nil { ... }
 */
func validateEditedNote(before, after []byte) error {
	if strings.TrimSpace(string(after)) == "" {
		return errors.New("the draft is empty")
	}
	if !hasFrontmatterBlock(after) {
		return nil
	}
	lines := strings.Split(strings.TrimPrefix(string(after), "\xef\xbb\xbf"), "\n")
	closed := -1
	for i := 1; i < len(lines); i++ {
		if strings.TrimRight(lines[i], "\r") == "---" {
			closed = i
			break
		}
	}
	if closed < 0 {
		return errors.New("the frontmatter block is not closed: it needs a closing --- line")
	}
	var into map[string]any
	if err := yaml.Unmarshal([]byte(strings.Join(lines[1:closed], "\n")), &into); err != nil {
		return fmt.Errorf("the frontmatter does not parse: %v", err)
	}
	return nil
}

/** ingestDocumentFile ingests one note with kb.IngestDocument, from the workspace
 * root, so the path it stores is relative to the root as every document's is, wherever
 * the program was started. With dry it writes nothing and says what it would do.
 *
 * Parameters:
 *   kb (*knowledge.KnowledgeBase) — the open database
 *   projectID (int64) — the project the note belongs to
 *   root (string) — the workspace root
 *   rel (string) — the file's path relative to root
 *   dry (bool) — report only
 *
 * Returns:
 *   knowledge.DocumentIngestResult — its Action is "added", "updated" or "skipped"
 *   error — when the file cannot be read or parsed
 *
 * Example:
 *   res, err := ingestDocumentFile(kb, pid, root, "agents/projects/p/notes/n.md", true)
 */
func ingestDocumentFile(kb *knowledge.KnowledgeBase, projectID int64, root, rel string, dry bool) (knowledge.DocumentIngestResult, error) {
	old, err := os.Getwd()
	if err != nil {
		return knowledge.DocumentIngestResult{}, err
	}
	if err := os.Chdir(root); err != nil {
		return knowledge.DocumentIngestResult{}, err
	}
	defer os.Chdir(old)
	return kb.IngestDocument(projectID, rel, knowledge.DocumentIngestOptions{DryRun: dry})
}

// noteFiles are the markdown files under a project's notes directory, as paths
// relative to the root.
func noteFiles(root, project string) []string {
	var out []string
	dir := filepath.Join(projectDir(root, project), "notes")
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.EqualFold(filepath.Ext(p), ".md") {
			return nil
		}
		if rel, rerr := filepath.Rel(root, p); rerr == nil {
			out = append(out, rel)
		}
		return nil
	})
	sort.Strings(out)
	return out
}

/** stalePlanFiles counts the design and plan files of a project that are not
 * ingested or have changed since: a dry run of `kb ingest` over its design and
 * plans directories, so the answer is ingest's own. It writes nothing.
 *
 * Parameters:
 *   kb (*knowledge.KnowledgeBase) — the open database
 *   root (string) — the workspace root
 *   project (string) — the project's name
 *
 * Returns:
 *   int — files that would be added or updated
 *   error — when a directory cannot be read
 *
 * Example:
 *   n, err := stalePlanFiles(kb, root, "knowledge")
 */
func stalePlanFiles(kb *knowledge.KnowledgeBase, root, project string) (int, error) {
	n := 0
	for _, sub := range []string{"design", "plans"} {
		dir := filepath.Join(projectDir(root, project), sub)
		if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
			continue
		}
		var buf bytes.Buffer
		err := cmdIngest(kb, nil, true, []string{dir, "--root", root, "--dry-run"}, &buf)
		var s ingestSummary
		if jerr := json.Unmarshal(buf.Bytes(), &s); jerr != nil {
			if err != nil {
				return n, err
			}
			continue
		}
		n += s.Added + s.Updated
	}
	return n, nil
}

/** staleNoteFiles counts the note files of a project that are not ingested or have
 * changed since, by the verdict a dry run of the document ingest gives. It writes
 * nothing and does not depend on where the program was started.
 *
 * Parameters:
 *   kb (*knowledge.KnowledgeBase) — the open database
 *   root (string) — the workspace root
 *   project (string) — the project's name
 *   projectID (int64) — the project's id
 *
 * Returns:
 *   int — notes that would be added or updated
 *   error — never, today: a file that cannot be parsed is not counted
 *
 * Example:
 *   n, err := staleNoteFiles(kb, root, "knowledge", 3)
 */
func staleNoteFiles(kb *knowledge.KnowledgeBase, root, project string, projectID int64) (int, error) {
	n := 0
	for _, rel := range noteFiles(root, project) {
		res, err := ingestDocumentFile(kb, projectID, root, rel, true)
		if err == nil && res.Action != "skipped" {
			n++
		}
	}
	return n, nil
}

// planKinds are the kinds of record the Plans tab lists.
func isPlanKind(kind string) bool { return kind == "plan" || kind == "design" }

// staleLine is the line under a tab's strip that counts the files on disk that are
// not in the database, or "" when there are none.
func staleLine(n int) string {
	if n <= 0 {
		return ""
	}
	return fmt.Sprintf("%d on disk not yet ingested or changed since — i ingests them", n)
}

// loadPlans fills the Plans tab: the project's designs and plans, newest first.
func (m *tuiModel) loadPlans() error {
	pid := m.selectedProject.ID
	records, err := logKBCall(m.dl, "RecordsByProject", map[string]any{"project_id": pid}, func() ([]knowledge.Record, error) {
		return m.kb.RecordsByProject(pid)
	})
	if err != nil {
		return err
	}
	var kept []knowledge.Record
	for _, r := range records {
		if isPlanKind(r.Kind) {
			kept = append(kept, r)
		}
	}
	items := make([]list.Item, len(kept))
	for i, r := range kept {
		items[len(kept)-1-i] = recordItem{r}
	}
	for _, d := range planFiles(recordRoot(m.kb, recordFlags{}), *m.selectedProject, records) {
		items = append(items, planFileItem{d})
	}
	m.planStale, _ = stalePlanFiles(m.kb, recordRoot(m.kb, recordFlags{}), m.selectedProject.Name)
	h := m.tabHeight()
	if m.planStale > 0 && h > 1 {
		h--
	}
	m.planList = newBrowserList(m.isDark, items, fmt.Sprintf("Plans — %s", m.selectedProject.Name), m.cols()-4, h)
	m.clearFilter(viewPlans)
	return nil
}

// loadNotes fills the Notes tab: the project's documents under notes/.
func (m *tuiModel) loadNotes() error {
	p := m.selectedProject
	docs, err := m.kb.Documents(p.ID)
	if err != nil {
		return err
	}
	var kept []knowledge.Document
	for _, d := range docs {
		if isNotePath(d.Path) {
			kept = append(kept, d)
		}
	}
	// Dated names sort newest first when the order is reversed.
	sort.SliceStable(kept, func(i, j int) bool { return kept[i].Path > kept[j].Path })
	items := make([]list.Item, len(kept))
	for i, d := range kept {
		items[i] = documentItem{d}
	}
	m.noteStale, _ = staleNoteFiles(m.kb, recordRoot(m.kb, recordFlags{}), p.Name, p.ID)
	h := m.tabHeight()
	if m.noteStale > 0 && h > 1 {
		h--
	}
	m.noteList = newBrowserList(m.isDark, items, fmt.Sprintf("Notes — %s", p.Name), m.cols()-4, h)
	m.clearFilter(viewNotes)
	return nil
}

// updatePlans handles a key on the Plans tab. A plan is a record, so Enter, s, e, u,
// l and d are the Records tab's; i ingests the files on disk that are not in.
func (m *tuiModel) updatePlans(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	if it, ok := m.planList.SelectedItem().(planFileItem); ok {
		switch msg.String() {
		case "enter":
			return m.readNote(it.d)
		case "e":
			return m.startNoteEdit(it.d, viewPlans)
		case "s", "u", "l", "d":
			m.notice = fmt.Sprintf("%s is not a record: it can be read and edited", it.d.Path)
			return m, nil
		}
	}
	switch msg.String() {
	case "enter":
		return m.showSelected("read")
	case "s":
		return m.showSelected("status")
	case "e":
		return m.editSelected()
	case "u":
		return m.supersedeSelected()
	case "l":
		return m.relateSelected()
	case "d":
		return m.removeSelected()
	case "i":
		return m.ingestProject()
	case "q":
		return m.goTo(viewProjects, nil)
	case "esc":
		return m, nil
	case "o":
		return m.goTo(viewObservations, nil)
	case "c":
		return m.goTo(viewConcepts, nil)
	case "r":
		return m.goTo(viewRecords, nil)
	case "N":
		return m.goTo(viewNotes, nil)
	}
	var cmd tea.Cmd
	m.planList, cmd = m.planList.Update(msg)
	return m, cmd
}

// updateNotes handles a key on the Notes tab: Enter reads the note, e edits it, i
// ingests the files on disk that are not in.
func (m *tuiModel) updateNotes(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "enter":
		if it, ok := m.noteList.SelectedItem().(documentItem); ok {
			return m.readNote(it.d)
		}
		return m, nil
	case "e":
		if it, ok := m.noteList.SelectedItem().(documentItem); ok {
			return m.startNoteEdit(it.d, viewNotes)
		}
		return m, nil
	case "i":
		return m.ingestProject()
	case "q":
		return m.goTo(viewProjects, nil)
	case "esc":
		return m, nil
	case "o":
		return m.goTo(viewObservations, nil)
	case "c":
		return m.goTo(viewConcepts, nil)
	case "r":
		return m.goTo(viewRecords, nil)
	case "p":
		return m.goTo(viewPlans, nil)
	}
	var cmd tea.Cmd
	m.noteList, cmd = m.noteList.Update(msg)
	return m, cmd
}

// readNote shows a note's file in the pager, or the built-in viewer with none.
func (m *tuiModel) readNote(d knowledge.Document) (tea.Model, tea.Cmd) {
	root := recordRoot(m.kb, recordFlags{})
	path, err := resolveWithinRoot(root, d.Path)
	if err != nil {
		m.notice = err.Error()
		return m, nil
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		m.notice = fmt.Sprintf("cannot read %s: %v", d.Path, err)
		return m, nil
	}
	m.reviewRec, m.reviewRef, m.reviewBack, m.reviewRaw = nil, d.Path, m.state, raw
	m.reviewNote = &d
	if argv := pagerCommand(os.Getenv); argv != nil {
		return m, execPager(argv, raw, "read")
	}
	m.openViewer("read")
	return m, nil
}

// startNoteEdit begins an edit of a note: the same draft, check, diff and apply as a
// record's, with no status to hold and the note ingested again when it is applied.
func (m *tuiModel) startNoteEdit(d knowledge.Document, back viewState) (tea.Model, tea.Cmd) {
	root := recordRoot(m.kb, recordFlags{})
	path, err := resolveWithinRoot(root, d.Path)
	if err != nil {
		m.notice = err.Error()
		return m, nil
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		m.notice = fmt.Sprintf("cannot read %s: %v", d.Path, err)
		return m, nil
	}
	argv := editorArgv()
	if argv == nil {
		m.notice = "no editor: set $VISUAL or $EDITOR and start kb again"
		return m, nil
	}
	draft, err := m.writeDraft(filepath.Base(d.Path), raw)
	if err != nil {
		m.notice = err.Error()
		return m, nil
	}
	m.edit = &recordEdit{ref: d.Path, root: root, before: raw, sum: sumBytes(raw), draft: draft, path: path, back: back, waiting: true,
		validate: validateEditedNote,
		apply: func(sum string, body []byte) (string, error) {
			edited, err := replaceFileGuarded(path, sum, body)
			if err != nil {
				return edited, err
			}
			// A file of the Plans tab is not a document, so it is not ingested.
			if !isNotePath(d.Path) {
				return "", nil
			}
			if _, err := ingestDocumentFile(m.kb, d.ProjectID, root, d.Path, false); err != nil {
				return "", fmt.Errorf("the file was written but ingesting it failed: %w", err)
			}
			return "", nil
		},
		reload: func() {
			if !isNotePath(d.Path) {
				if err := m.loadPlans(); err != nil {
					m.setErr(err)
				}
				for i, it := range m.planList.Items() {
					if f, ok := it.(planFileItem); ok && f.d.Path == d.Path {
						m.planList.Select(i)
					}
				}
				return
			}
			if err := m.loadNotes(); err != nil {
				m.setErr(err)
			}
			for i, it := range m.noteList.Items() {
				if n, ok := it.(documentItem); ok && n.d.Path == d.Path {
					m.noteList.Select(i)
				}
			}
		},
	}
	m.dl.Log("tui_record_edit_start", map[string]any{"ref": d.Path, "bytes": len(raw)})
	return m, execEditor(argv, draft)
}

// writeDraft writes bytes to a temporary file that keeps the original's name, for
// the editor to open, and returns its path.
func (m *tuiModel) writeDraft(base string, raw []byte) (string, error) {
	f, err := os.CreateTemp("", "kb-edit-*-"+base)
	if err != nil {
		return "", fmt.Errorf("cannot make a draft for the editor: %v", err)
	}
	_, werr := f.Write(raw)
	if cerr := f.Close(); werr == nil {
		werr = cerr
	}
	if werr != nil {
		os.Remove(f.Name())
		return "", fmt.Errorf("cannot make a draft for the editor: %v", werr)
	}
	return f.Name(), nil
}

// plansScreen and notesScreen are the tabs' bodies: the strip, the count of files
// not yet ingested when there is one, and the list.
func (m *tuiModel) plansScreen() (string, []string) {
	return m.projectTitle(), append(append(m.tabStrip(), staleLines(m.planStale)...), m.filteredLines(viewPlans)...)
}

func (m *tuiModel) notesScreen() (string, []string) {
	return m.projectTitle(), append(append(m.tabStrip(), staleLines(m.noteStale)...), m.filteredLines(viewNotes)...)
}

func staleLines(n int) []string {
	if l := staleLine(n); l != "" {
		return []string{l}
	}
	return nil
}
