package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"

	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
)

// What is on disk and not in the database, and the two keys that ingest it: i on a
// project's tabs and I on the project list. Both run `kb ingest`, and every count
// is a dry run of it, so the interface and the command line cannot differ.

// ingestRun runs `kb ingest ARG` from root and returns its summary.
func (m *tuiModel) ingestRun(root, arg string, dry bool) (ingestSummary, error) {
	args := []string{arg, "--root", root}
	if dry {
		args = append(args, "--dry-run")
	}
	var buf bytes.Buffer
	return decodeIngest(&buf, cmdIngest(m.kb, nil, true, args, &buf))
}

// recordsWaiting is a dry run over the records of one directory.
func (m *tuiModel) recordsWaiting(root, dir string) (ingestSummary, error) {
	var buf bytes.Buffer
	return decodeIngest(&buf, ingestRecords(m.kb, true, root, dir, true, &buf))
}

// decodeIngest reads the summary an ingest wrote, keeping the run's own error.
func decodeIngest(buf *bytes.Buffer, err error) (ingestSummary, error) {
	var s ingestSummary
	// A failed run writes the summary and then an error object; read the first.
	if jerr := json.NewDecoder(buf).Decode(&s); jerr != nil && err == nil {
		err = jerr
	}
	return s, err
}

// waiting is how many files a dry run would add or update.
func waiting(s ingestSummary) int {
	return s.Added + s.Updated + s.Notes.Added + s.Notes.Updated
}

// refreshPending recounts what the project list shows: a mark for each project and
// the workspace's total. A project with no directory has nothing waiting.
func (m *tuiModel) refreshPending() {
	root := recordRoot(m.kb, recordFlags{})
	clear(m.projectPending)
	for _, it := range m.projectList.Items() {
		if p, ok := it.(projectItem); ok && isDirectory(projectDir(root, p.p.Name)) {
			s, _ := m.ingestRun(root, p.p.Name, true)
			if n := waiting(s); n > 0 {
				m.projectPending[p.p.Name] = n
			}
		}
	}
	s, _ := m.ingestRun(root, "workspace", true)
	m.workspacePending = waiting(s)
	m.projectList.SetSize(m.cols()-4, m.staleHeight(m.listHeight(), m.workspacePending))
}

// projectWaiting is how many files of the selected project are waiting: its
// records, designs and plans among them, and its notes.
func (m *tuiModel) projectWaiting() int { return m.recordStale + m.noteStale }

// sizeSharedTabs makes room above the Observations and Concepts lists for the line
// that says something is waiting.
func (m *tuiModel) sizeSharedTabs() {
	h := m.staleHeight(m.tabHeight(), m.projectWaiting())
	m.observationList.SetSize(m.cols()-4, h)
	m.conceptList.SetSize(m.cols()-4, h)
}

// staleHeight is h less the line that counts n files waiting, if any.
func (m *tuiModel) staleHeight(h, n int) int {
	if n > 0 && h > 1 {
		h--
	}
	return h
}

// ingestNotice says what an ingest did.
func ingestNotice(what string, s ingestSummary, err error) string {
	msg := fmt.Sprintf("ingested %s: %d added, %d updated", what, s.Added+s.Notes.Added, s.Updated+s.Notes.Updated)
	if n := len(s.Missing); n > 0 {
		msg += fmt.Sprintf(", %d with no file (kb ingest names them)", n)
	}
	// No plan was shown first, so the result says what the plan would have
	// (DR-0068): statuses that came from a file, and concepts created.
	var told bytes.Buffer
	writeStatusChanges(&told, s.StatusChanges[:min(len(s.StatusChanges), 3)])
	if more := len(s.StatusChanges) - 3; more > 0 {
		fmt.Fprintf(&told, "status: %d more (kb ingest --dry-run lists them before a run)\n", more)
	}
	writeNewConcepts(&told, s.ConceptsCreated, false)
	if t := strings.TrimRight(told.String(), "\n"); t != "" {
		msg += "\n" + t
	}
	if err != nil {
		if len(s.Errors) > 0 {
			return msg + "\n" + s.Errors[0]
		}
		return msg + "\n" + err.Error()
	}
	return msg
}

// ingestProject is i on any of a project's tabs: it ingests the project's records
// and notes, then reloads all five views, each keeping its selected row's position.
func (m *tuiModel) ingestProject() (tea.Model, tea.Cmd) {
	root := recordRoot(m.kb, recordFlags{})
	name := m.selectedProject.Name
	if !isDirectory(projectDir(root, name)) {
		m.notice = fmt.Sprintf("%s has no directory under agents/projects: nothing to ingest", name)
		return m, nil
	}
	s, err := m.ingestRun(root, name, false)
	lists := []*list.Model{&m.observationList, &m.conceptList, &m.recordList, &m.planList, &m.noteList}
	for i, load := range []func() error{m.loadObservations, m.loadConcepts, m.loadRecords, m.loadPlans, m.loadNotes} {
		at := lists[i].Index()
		if lerr := load(); lerr != nil {
			m.setErr(lerr)
			return m, nil
		}
		if n := len(lists[i].Items()); n > 0 {
			lists[i].Select(min(at, n-1))
		}
	}
	m.sizeSharedTabs()
	m.notice = ingestNotice(name, s, err)
	return m, nil
}

// ingestWorkspace is I on the project list, and the top menu's Ingest: it ingests the whole workspace and
// reloads the list, which may gain projects.
func (m *tuiModel) ingestWorkspace() (tea.Model, tea.Cmd) {
	s, err := m.ingestRun(recordRoot(m.kb, recordFlags{}), "workspace", false)
	projects, perr := m.kb.Projects()
	if perr != nil {
		m.setErr(perr)
		return m, nil
	}
	at := m.projectList.Index()
	m.clearFilter(viewProjects)
	m.projectList.SetItems(m.projectItems(projects))
	if n := len(projects); n > 0 {
		m.projectList.Select(min(at, n-1))
	}
	m.refreshPending()
	m.notice = ingestNotice("the workspace", s, err)
	return m, nil
}
