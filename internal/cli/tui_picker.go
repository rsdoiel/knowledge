package cli

import (
	"fmt"
	"sort"
	"strings"

	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"

	knowledge "github.com/rsdoiel/knowledge"
)

// The record picker: where a link or a supersession asks which record is the other
// end, the person chooses from a filterable list of records instead of typing a
// reference. The list is the one the other screens use (so `/` filters it by
// reference or title, and Esc clears the filter before it cancels); Enter chooses;
// a widens it where that makes sense. What is chosen goes to the change's own
// validation and then to its confirmation, unchanged.

/** pickerFlow is a record picker in progress, on its way to a change.
 *
 * Fields:
 *   flow  (*changeFlow) — the change the chosen record is for
 *   title (string)      — the question the list answers
 *   items (func(all bool) ([]list.Item, error)) — the rows: this tier's, or every scope's
 *   widen (bool)        — a toggles between the two
 *   all   (bool)        — every scope is showing
 */
type pickerFlow struct {
	flow  *changeFlow
	title string
	items func(all bool) ([]list.Item, error)
	widen bool
	all   bool
}

/** pickerRecords returns the rows a picker offers for a record being changed: the
 * records of its own tier, newest first, or with all every record in every scope.
 * The record itself is never offered.
 *
 * Parameters:
 *   from (*knowledge.Record) — the record the change starts from
 *   all (bool) — every scope, not only the record's own tier
 *
 * Returns:
 *   []list.Item — rows for the Records list component
 *   error — when the records cannot be read
 *
 * Example:
 *   items, err := m.pickerRecords(rec, false)
 */
func (m *tuiModel) pickerRecords(from *knowledge.Record, all bool) ([]list.Item, error) {
	names := projectNames(m.kb)
	f := recordFlags{all: all}
	if !all {
		if from.Scope == "workspace" {
			f.workspace = true
		} else {
			f.project = names[from.ProjectID]
		}
	}
	scopes, err := recordScopes(m.kb, f)
	if err != nil {
		return nil, err
	}
	records, err := listRecordsIn(m.kb, knowledge.RecordFilter{}, scopes)
	if err != nil {
		return nil, err
	}
	// Newest first, as the Records screen shows them.
	sort.SliceStable(records, func(i, j int) bool {
		if records[i].Date != records[j].Date {
			return records[i].Date > records[j].Date
		}
		return records[i].RecordID > records[j].RecordID
	})
	var items []list.Item
	for _, r := range records {
		if r.ID == from.ID {
			continue
		}
		items = append(items, scopedRecordItem{toEntry(r, names)})
	}
	return items, nil
}

/** outgoingLinks returns the records a record's own file cites with relates_to.
 * Only these can be removed from it: a record that cites this one holds that link
 * in its own file.
 *
 * Parameters:
 *   kb (*knowledge.KnowledgeBase) — the open database
 *   from (*knowledge.Record) — the record whose links are wanted
 *
 * Returns:
 *   []knowledge.Record — the cited records, in the order the database gives them
 *   error — when the file or the database cannot be read
 *
 * Example:
 *   cited, err := outgoingLinks(kb, rec)
 */
func outgoingLinks(kb *knowledge.KnowledgeBase, from *knowledge.Record) ([]knowledge.Record, error) {
	rf, _, err := loadRecordFile(recordRoot(kb, recordFlags{}), from)
	if err != nil {
		return nil, err
	}
	rels, err := kb.RelationsFor(from.ID)
	if err != nil {
		return nil, err
	}
	names := projectNames(kb)
	var out []knowledge.Record
	seen := map[int64]bool{}
	for _, rel := range rels {
		if rel.Relationship != "relates_to" || seen[rel.RecordID] {
			continue
		}
		to, err := kb.RecordByID(rel.RecordID)
		if err != nil || to == nil {
			continue
		}
		targetProject := ""
		if to.Scope != "workspace" {
			targetProject = names[to.ProjectID]
		}
		for _, entry := range rf.RelatesTo {
			key, ok := parseReference(entry, rf.ProjectName, rf.Record.Scope)
			if ok && key.recordID == to.RecordID && key.scope == to.Scope && key.project == targetProject {
				seen[rel.RecordID] = true
				out = append(out, *to)
				break
			}
		}
	}
	return out, nil
}

// beginPicker opens a picker. The change's own back screen must be set already.
func (m *tuiModel) beginPicker(pf *pickerFlow) (tea.Model, tea.Cmd) {
	m.picker = pf
	m.change = pf.flow
	if err := m.loadPicker(); err != nil {
		m.picker = nil
		m.notice = err.Error()
		m.setState(pf.flow.back)
		return m, nil
	}
	m.setState(viewPicker)
	return m, nil
}

// loadPicker builds the list for the picker's current width of scope.
func (m *tuiModel) loadPicker() error {
	pf := m.picker
	items, err := pf.items(pf.all)
	if err != nil {
		return err
	}
	title := fmt.Sprintf("%s  (%d)", pf.title, len(items))
	l := newCompactList(m.isDark, items, title, m.cols()-4, m.listHeight())
	l.SetStatusBarItemName("record", "records")
	m.pickList = l
	m.clearFilter(viewPicker)
	return nil
}

// updatePicker handles a key in the picker: Enter chooses, a widens or narrows
// where that is offered, q and Esc cancel (Esc first clears a filter), and the
// arrow keys move. `/` and what is typed after it are the list filter's.
func (m *tuiModel) updatePicker(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	pf := m.picker
	if pf == nil {
		m.setState(viewRecordScope)
		return m, nil
	}
	switch msg.String() {
	case "q", "esc":
		m.picker = nil
		m.setState(pf.flow.back)
		m.notice = fmt.Sprintf("cancelled; %s is unchanged", pf.flow.subject)
		return m, nil
	case "a":
		if !pf.widen {
			return m, nil
		}
		pf.all = !pf.all
		if err := m.loadPicker(); err != nil {
			m.notice = err.Error()
			pf.all = !pf.all
		}
		return m, nil
	case "enter":
		return m.chooseFromPicker()
	}
	var cmd tea.Cmd
	m.pickList, cmd = m.pickList.Update(msg)
	return m, cmd
}

// chooseFromPicker takes the row under the cursor; when the filter has left no
// row, the filter text is taken as a typed reference, which is how a record that
// is not in the list (another scope, say) is reached.
func (m *tuiModel) chooseFromPicker() (tea.Model, tea.Cmd) {
	pf := m.picker
	ref := ""
	if it, ok := m.pickList.SelectedItem().(scopedRecordItem); ok {
		ref = it.e.Ref
	} else if lf := m.filterOf(viewPicker); lf != nil && strings.TrimSpace(lf.text) != "" {
		rec, err := resolveRecord(m.kb, strings.TrimSpace(lf.text), recordFlags{})
		if err != nil {
			m.notice = err.Error()
			return m, nil
		}
		ref = refOf(*rec, projectNames(m.kb)).String()
	} else {
		return m, nil
	}
	f := pf.flow
	lines, err := f.validate(ref)
	if err != nil {
		m.notice = err.Error()
		return m, nil
	}
	f.summary = lines
	f.toConfirm(ref)
	m.picker = nil
	m.change = f
	m.setState(viewChange)
	return m, nil
}

// pickerLegend names the keys of the picker.
func (m *tuiModel) pickerLegend() string {
	keys := "↑/↓ j/k move   Enter choose   / filter"
	if m.picker != nil && m.picker.widen {
		if m.picker.all {
			keys += "   a this scope"
		} else {
			keys += "   a all scopes"
		}
	}
	return keys + "   q cancel"
}
