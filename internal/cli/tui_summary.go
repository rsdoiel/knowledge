package cli

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	knowledge "github.com/rsdoiel/knowledge"
)

// The document summary workflow (knowledge DR-0069, v0.0.20 U7). The Review queue
// is the triage list; Enter on a section starts a unit of two steps. A summary is
// written (an external editor with the TUI suspended, else a built-in text area)
// and then shown beside its source; y drafts it as a person and promotes it. A
// draft that is already there skips the first step, which is the review form for
// promote. The writes are the library's DraftDocumentSummary and
// PromoteDocumentSummary, which the commands call, so the two cannot disagree; the
// terminal rule for promote (DR-0070) is met by being in the interface.

// editorDoneMsg says the external editor has exited.
type editorDoneMsg struct{ err error }

// execEditor runs the editor argv on path with the TUI suspended and delivers an
// editorDoneMsg when it ends. It is a variable so tests can stand in for one.
var execEditor = func(argv []string, path string) tea.Cmd {
	cmd := exec.Command(argv[0], append(append([]string(nil), argv[1:]...), path)...)
	return tea.ExecProcess(cmd, func(err error) tea.Msg { return editorDoneMsg{err: err} })
}

// summarySourceMarker ends the part of the external editor's file that is the
// summary: it and everything below it (the source, for reference) is dropped.
const summarySourceMarker = "# ---- source text, for reference; this line and everything below it is ignored ----"

// reviewQueueItem is one section waiting for a person.
type reviewQueueItem struct{ it knowledge.DocumentReviewItem }

func (i reviewQueueItem) Title() string {
	conf := "-"
	if i.it.Confidence != nil {
		conf = fmt.Sprintf("%.2f", *i.it.Confidence)
	}
	stale := ""
	if i.it.SummaryStale {
		stale = " STALE"
	}
	heading := unitHeading(i.it)
	return fmt.Sprintf("%-4d %-12s %-7s %s — %s   size %d  density %d  conf %s%s",
		i.it.ID, i.it.SummaryStatus, i.it.Level, i.it.DocumentTitle, heading, i.it.SourceSize, i.it.TagDensity, conf, stale)
}
func (i reviewQueueItem) Description() string { return "" }
func (i reviewQueueItem) FilterValue() string { return i.it.DocumentTitle + " " + i.it.Heading }

// unitHeading names a section for a title: its heading, or "(whole document)".
func unitHeading(it knowledge.DocumentReviewItem) string {
	if it.Heading == "" {
		return "(whole document)"
	}
	return it.Heading
}

// summaryUnit is one section's two-step unit in progress.
type summaryUnit struct {
	item      knowledge.DocumentReviewItem
	text      string // what is summarised: the section's text, or for a gist the whole document's
	candidate string // the summary under review
	edited    bool   // a person wrote or changed it, so it is drafted by a person
	reviewing bool   // false while it is being written
	edit      *editModel
	tmp       string // the external editor's file
	source    viewport.Model
	sum       viewport.Model // the candidate summary, scrollable
	focusSum  bool           // j/k scroll the summary rather than the source
}

// loadReviewQueue loads the queue for the scope: a project's, or every project's.
func (m *tuiModel) loadReviewQueue() error {
	var projectID int64
	if name := m.recordScopeName(); name != "all scopes" {
		p, err := m.kb.ProjectByName(name)
		if err != nil || p == nil {
			return fmt.Errorf("no project %q", name)
		}
		projectID = p.ID
	}
	queue, err := m.kb.DocumentReviewQueue(projectID, "")
	if err != nil {
		return err
	}
	items := make([]list.Item, len(queue))
	for i, it := range queue {
		items[i] = reviewQueueItem{it}
	}
	l := newCompactList(m.isDark, items, fmt.Sprintf("Review queue — %s  (%d)", m.recordScopeName(), len(items)), m.cols()-4, m.listHeight())
	l.SetStatusBarItemName("section", "sections")
	m.queueList = l
	m.clearFilter(viewReviewQueue)
	return nil
}

// reloadReviewQueue refreshes the queue after a write, keeping the cursor's place.
func (m *tuiModel) reloadReviewQueue() {
	at := m.queueList.Index()
	if err := m.loadReviewQueue(); err != nil {
		m.setErr(err)
		return
	}
	if n := len(m.queueList.Items()); n > 0 {
		if at >= n {
			at = n - 1
		}
		m.queueList.Select(at)
	}
}

// updateReviewQueue handles a key on the queue. Enter starts the unit; q goes back
// to the Documents menu; a widens the scope.
func (m *tuiModel) updateReviewQueue(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q":
		return m.openGroup("document")
	case "esc":
		return m, nil
	case "a":
		m.scopeAll = !m.scopeAll
		m.reloadReviewQueue()
		return m, nil
	case "enter":
		if it, ok := m.queueList.SelectedItem().(reviewQueueItem); ok {
			return m.startSummary(it.it)
		}
		return m, nil
	}
	var cmd tea.Cmd
	m.queueList, cmd = m.queueList.Update(msg)
	return m, cmd
}

// editorArgv is $VISUAL, else $EDITOR, split into words; nil when neither is set.
func editorArgv() []string {
	for _, name := range []string{"VISUAL", "EDITOR"} {
		if v := strings.TrimSpace(os.Getenv(name)); v != "" {
			if words, err := splitCommandLine(v); err == nil && len(words) > 0 {
				return words
			}
		}
	}
	return nil
}

// startSummary begins a unit: a draft goes straight to the review, anything else
// to writing.
func (m *tuiModel) startSummary(it knowledge.DocumentReviewItem) (tea.Model, tea.Cmd) {
	u := &summaryUnit{item: it, text: strings.TrimSpace(it.Body)}
	if u.text == "" && it.Level == "gist" {
		// A gist row holds no text of its own: it summarises the document, whose
		// text is its sections in order.
		if secs, err := m.kb.DocumentSections(it.DocumentID); err == nil {
			var parts []string
			for _, s := range secs {
				if s.Level == "gist" || strings.TrimSpace(s.Body) == "" {
					continue
				}
				if s.Heading != "" {
					parts = append(parts, "## "+s.Heading)
				}
				parts = append(parts, strings.TrimSpace(s.Body), "")
			}
			u.text = strings.TrimSpace(strings.Join(parts, "\n"))
		}
	}
	m.unit = u
	if it.SummaryStatus == "drafted" && strings.TrimSpace(it.SummaryBody) != "" {
		u.candidate = it.SummaryBody
		return m.reviewSummary()
	}
	return m.writeSummary(u.text)
}

// writeSummary opens the editor on initial: the external one with the TUI
// suspended, or the built-in text area.
func (m *tuiModel) writeSummary(initial string) (tea.Model, tea.Cmd) {
	u := m.unit
	u.reviewing = false
	m.setState(viewSummary)
	// Only the summary is edited: a draft being revised, else nothing. The
	// section text is reference, shown or placed below, never part of it.
	mine := ""
	if u.candidate != "" {
		mine = initial
	}
	if argv := editorArgv(); argv != nil {
		f, err := os.CreateTemp("", "kb-summary-*.md")
		if err != nil {
			return m.leaveUnit("cannot make a file for the editor: %v", err)
		}
		header := fmt.Sprintf("# Write the summary of this section below. Lines at the top that start with # are removed.\n# %s — %s (section %d)\n\n",
			u.item.DocumentTitle, unitHeading(u.item), u.item.ID)
		// The file holds the summary and only the summary: a draft being
		// edited is in it, a fresh one starts empty, and the source text
		// sits below the marker for reference and is dropped on the way back.
		_, werr := f.WriteString(header + mine + "\n\n" + summarySourceMarker + "\n" + u.text + "\n")
		f.Close()
		if werr != nil {
			os.Remove(f.Name())
			return m.leaveUnit("cannot write the editor's file: %v", werr)
		}
		u.tmp = f.Name()
		u.edit = nil
		return m, execEditor(argv, f.Name())
	}
	e := newEdit(mine, false, m.cols()-8)
	e.allowSame = true
	// Half the body: the other half shows the source it summarises.
	h := (m.bodyHeight() - 6) / 2
	if h < 5 {
		h = 5
	}
	e.ta.SetHeight(h)
	u.edit = e
	return m, nil
}

// stripComments removes everything from the source marker down and the header of
// # lines the editor's file started with.
func stripComments(s string) string {
	if i := strings.Index(s, summarySourceMarker); i >= 0 {
		s = s[:i]
	}
	lines := strings.Split(s, "\n")
	i := 0
	for i < len(lines) && strings.HasPrefix(lines[i], "#") {
		i++
	}
	return strings.TrimSpace(strings.Join(lines[i:], "\n"))
}

// handleEditorDone takes what the external editor left in its file.
func (m *tuiModel) handleEditorDone(msg editorDoneMsg) (tea.Model, tea.Cmd) {
	if m.edit != nil && m.edit.waiting {
		return m.finishEditor(msg)
	}
	u := m.unit
	if u == nil || m.state != viewSummary || u.tmp == "" {
		return m, nil
	}
	b, err := os.ReadFile(u.tmp)
	os.Remove(u.tmp)
	u.tmp = ""
	fields := map[string]any{"section": u.item.ID, "bytes": len(b), "summary_bytes": len(stripComments(string(b)))}
	if msg.err != nil {
		fields["editor_error"] = msg.err.Error()
	}
	if err != nil {
		fields["read_error"] = err.Error()
	}
	m.dl.Log("tui_summary_editor_done", fields)
	if msg.err != nil {
		// What the editor did write is kept, as for a record (DR-0104).
		if t := stripComments(string(b)); t != "" && t != strings.TrimSpace(u.candidate) {
			u.candidate, u.edited = t, true
		}
		return m.leaveUnit("the editor failed (%v); nothing was changed", msg.err)
	}
	if err != nil {
		return m.leaveUnit("cannot read what the editor wrote: %v", err)
	}
	return m.acceptSummary(stripComments(string(b)))
}

// acceptSummary takes written text: an empty or unchanged one is refused and the
// unit ends with a notice; anything else goes to the review.
func (m *tuiModel) acceptSummary(text string) (tea.Model, tea.Cmd) {
	u := m.unit
	if text == "" {
		return m.leaveUnit("the summary is empty; nothing was changed")
	}
	if text == strings.TrimSpace(u.candidate) || (u.candidate == "" && text == u.text) {
		return m.leaveUnit("the summary is unchanged from the %s; nothing was changed", map[bool]string{true: "draft", false: "section text"}[u.candidate != ""])
	}
	u.candidate, u.edited = text, true
	return m.reviewSummary()
}

// reviewSummary shows the candidate summary above its source.
func (m *tuiModel) reviewSummary() (tea.Model, tea.Cmd) {
	u := m.unit
	u.reviewing = true
	h := m.bodyHeight() - 9
	if m.bodyHeight() <= 0 {
		h = 11
	}
	if h < 3 {
		h = 3
	}
	sumLines := strings.Split(lipgloss.NewStyle().Width(m.cols()-4).Render(u.candidate), "\n")
	sumH := len(sumLines)
	if limit := max(3, h/2); sumH > limit {
		sumH = limit
	}
	sv := viewport.New(viewport.WithWidth(m.cols()-4), viewport.WithHeight(sumH))
	sv.SetContent(strings.Join(sumLines, "\n"))
	u.sum, u.focusSum = sv, false
	vp := viewport.New(viewport.WithWidth(m.cols()-4), viewport.WithHeight(max(3, h-sumH+4)))
	vp.SetContent(lipgloss.NewStyle().Width(m.cols() - 4).Render(u.text))
	u.source = vp
	m.setState(viewSummary)
	return m, nil
}

// unapprovedSummary is the text a person has written in the unit that nothing has
// saved yet, or "" when there is none.
func (m *tuiModel) unapprovedSummary() string {
	u := m.unit
	if u == nil {
		return ""
	}
	if !u.reviewing && u.edit != nil {
		if t := strings.TrimSpace(u.edit.value()); t != "" && t != strings.TrimSpace(u.candidate) {
			return t
		}
	}
	if u.edited {
		return u.candidate
	}
	return ""
}

// keepSummary saves a summary that is about to be dropped beside its document, as
// NAME.section-ID.edited (the rule DR-0104 set for records), and returns where it
// is. It returns "" when there is nothing to keep. When it cannot be saved there it
// goes to a temporary file, which is named.
func (m *tuiModel) keepSummary() string {
	text := m.unapprovedSummary()
	if text == "" {
		return ""
	}
	id := m.unit.item.ID
	draft := []byte(text + "\n")
	kept := ""
	doc, err := m.kb.DocumentByID(m.unit.item.DocumentID)
	if err == nil && doc == nil {
		err = fmt.Errorf("no document %d", m.unit.item.DocumentID)
	}
	if err == nil {
		path := doc.Path
		if !filepath.IsAbs(path) {
			path = filepath.Join(recordRoot(m.kb, recordFlags{}), path)
		}
		stem := strings.TrimSuffix(path, filepath.Ext(path))
		kept, err = saveEdited(fmt.Sprintf("%s.section-%d.md", stem, id), draft)
	}
	if err != nil {
		m.dl.Log("tui_summary_keep_failed", map[string]any{"section": id, "error": err.Error()})
		f, ferr := os.CreateTemp("", "kb-summary-*.edited")
		if ferr != nil {
			return ""
		}
		defer f.Close()
		if _, ferr = f.Write(draft); ferr != nil {
			return ""
		}
		return f.Name()
	}
	return kept
}

// withKept adds to a notice where the person's summary was saved.
func withKept(notice, kept string) string {
	if kept == "" {
		return notice
	}
	return notice + "; your summary is saved as " + kept
}

// leaveUnit keeps an unapproved summary, goes back to the queue and says what
// happened.
func (m *tuiModel) leaveUnit(format string, a ...any) (tea.Model, tea.Cmd) {
	kept := m.keepSummary()
	m.unit = nil
	m.setState(viewReviewQueue)
	m.notice = withKept(fmt.Sprintf(format, a...), kept)
	m.dl.Log("tui_summary_notice", map[string]any{"notice": m.notice})
	return m, nil
}

// updateSummary takes a key of the unit: text while writing in the built-in area,
// otherwise y, e, the cancels and scrolling.
func (m *tuiModel) updateSummary(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	u := m.unit
	if u == nil {
		m.setState(viewReviewQueue)
		return m, nil
	}
	if !u.reviewing {
		if u.edit == nil {
			return m, nil // the external editor has the terminal
		}
		u.edit.Update(msg)
		switch {
		case u.edit.cancelled:
			if u.candidate != "" {
				kept := ""
				if strings.TrimSpace(u.edit.value()) != strings.TrimSpace(u.candidate) {
					kept = m.keepSummary()
				}
				next, cmd := m.reviewSummary()
				m.notice = strings.TrimPrefix(withKept("", kept), "; ")
				return next, cmd
			}
			return m.leaveUnit("cancelled; section %d is unchanged", u.item.ID)
		case u.edit.submitted:
			text := strings.TrimSpace(u.edit.value())
			u.edit.submitted = false
			if text == "" || text == u.text && u.candidate == "" || text == strings.TrimSpace(u.candidate) && u.candidate != "" {
				u.edit.message = "empty or unchanged: write the summary, or Esc to cancel"
				return m, nil
			}
			return m.acceptSummary(text)
		}
		return m, nil
	}
	for _, k := range keysOf(msg) {
		switch k.String() {
		case "y":
			return m.approveSummary()
		case "e":
			return m.writeSummary(u.candidate)
		case "n", "q", "esc":
			return m.leaveUnit("cancelled; section %d is unchanged (summaries approved earlier are kept)", u.item.ID)
		case "tab":
			u.focusSum = !u.focusSum
		case "j", "k", "up", "down", "space", "pgup", "pgdown":
			if u.focusSum {
				u.sum, _ = u.sum.Update(k)
			} else {
				u.source, _ = u.source.Update(k)
			}
		}
	}
	return m, nil
}

// approveSummary drafts the summary as a person when one wrote it, and promotes it.
// A draft left as it was is only promoted, so its author stays.
func (m *tuiModel) approveSummary() (tea.Model, tea.Cmd) {
	u := m.unit
	id := u.item.ID
	if u.edited || u.item.SummaryStatus != "drafted" {
		err := m.kb.DraftDocumentSummary(id, u.candidate, "human", nil)
		m.dl.Log("tui_summary_draft", map[string]any{"section": id, "bytes": len(u.candidate), "error": errString(err)})
		if err != nil {
			return m.leaveUnit("%v", err)
		}
		// The text is in the database now; there is nothing left to keep.
		u.edited, u.edit = false, nil
	}
	err := m.kb.PromoteDocumentSummary(id)
	m.dl.Log("tui_summary_promote", map[string]any{"section": id, "error": errString(err)})
	if err != nil {
		return m.leaveUnit("drafted, but not promoted: %v\nequivalent:  kb document review promote %d", err, id)
	}
	m.unit = nil
	m.reloadReviewQueue()
	m.setState(viewReviewQueue)
	sid := strconv.FormatInt(id, 10)
	m.notice = "✓ section " + sid + " summarised and reviewed"
	if u.edited || u.item.SummaryStatus != "drafted" {
		m.notice += "\nequivalent:  kb document draft " + sid + " BODY --by human"
	}
	m.notice += "\nequivalent:  kb document review promote " + sid
	return m, nil
}

// summaryScreen is the unit's screen: the text area while writing, else the
// summary above its source.
func (m *tuiModel) summaryScreen() (string, []string) {
	u := m.unit
	title := "Summary — " + u.item.DocumentTitle + " — " + unitHeading(u.item) + " (section " + strconv.FormatInt(u.item.ID, 10) + ")"
	wrap := func(s string) []string {
		return strings.Split(lipgloss.NewStyle().Width(m.cols()-4).Render(s), "\n")
	}
	if !u.reviewing {
		if u.edit == nil {
			return title, []string{"the editor is open"}
		}
		body := wrap("Write the summary; the section's text is below for reference. Enter accepts, Ctrl-J starts a new line, Esc cancels.")
		body = append(append(body, ""), strings.Split(u.edit.render(), "\n")...)
		src := wrap(u.text)
		if limit := max(3, m.bodyHeight()-len(body)-4); len(src) > limit {
			src = append(src[:limit], "…")
		}
		return title, append(append(body, "", "source:"), src...)
	}
	label := "summary — what will be saved:"
	if !u.sum.AtTop() || !u.sum.AtBottom() {
		label += "  (Tab: scroll the summary, now " + map[bool]string{true: "on", false: "off"}[u.focusSum] + ")"
	}
	body := []string{label}
	body = append(body, strings.Split(strings.TrimRight(u.sum.View(), "\n"), "\n")...)
	body = append(body, "", "source:")
	body = append(body, strings.Split(strings.TrimRight(u.source.View(), "\n"), "\n")...)
	return title, body
}

// summaryLegend names the keys of the unit's current step.
func (m *tuiModel) summaryLegend() string {
	if m.unit != nil && m.unit.reviewing {
		return "↑/↓ j/k scroll   Tab summary/source   y approve   e edit   n q Esc cancel   Ctrl-C quit"
	}
	return "Enter accept   Ctrl-J newline   Esc cancel   Ctrl-C quit"
}

// openFromCommand opens the review form for a section named at the `:` prompt
// (`document review promote ID`): it must have a draft to show.
func (m *tuiModel) openFromCommand(id int64) (tea.Model, tea.Cmd) {
	queue, err := m.kb.DocumentReviewQueue(0, "")
	if err != nil {
		return m.refuse("%v", err)
	}
	for _, it := range queue {
		if it.ID != id {
			continue
		}
		if it.SummaryStatus != "drafted" {
			return m.refuse("section %d has no draft to promote; summarise it from Documents → Review queue, or draft it first: kb document draft %d BODY --by WHO", id, id)
		}
		if err := m.loadReviewQueue(); err != nil {
			return m.refuse("%v", err)
		}
		m.setState(viewReviewQueue)
		return m.startSummary(it)
	}
	return m.refuse("section %d is not waiting for review (it does not exist, or is already reviewed)", id)
}

// errString is err's text, or "" for nil, for the debug log.
func errString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
