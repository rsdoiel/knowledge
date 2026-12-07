package cli

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// addPending puts a decision, a plan and a note on disk that are not ingested.
func addPending(t *testing.T, p projectFS) {
	t.Helper()
	testRecord{ID: "0002", Project: "alpha", Title: "A later decision", Status: "proposed", Body: "\n[[Zebra]]\n"}.write(t, p.path("decisions"))
	testRecord{ID: "PL-0002", Project: "alpha", Title: "A later plan", Kind: "plan", Status: "proposed"}.write(t, p.path("plans"))
	p.write(t, "notes/third-note.md", "# Third note\n\nText.\n")
}

// Every tab of a project ingests the project (issue #5): i reads its records,
// designs, plans and notes from disk and reloads all five views.
func TestProjectIngest_IOnAnyTabIngestsTheWholeProject(t *testing.T) {
	for _, tab := range []rune{'o', 'c', 'r', 'p', 'N'} {
		p := newProjectFS(t)
		addPending(t, p)
		m := p.openProject(t)
		records, documents := rowCounts(t, p.kb)
		if tab != 'o' {
			m, _ = press(t, m, ch(tab))
		}
		at := m.state
		m, _ = press(t, m, ch('i'))
		r, d := rowCounts(t, p.kb)
		if r != records+2 || d != documents+1 {
			t.Errorf("%c: records %d->%d, documents %d->%d, want +2 and +1", tab, records, r, documents, d)
		}
		if m.state != at {
			t.Errorf("%c: left the tab for %s", tab, viewStateNames[m.state])
		}
		for state, want := range map[viewState]int{viewRecords: 5, viewPlans: 3, viewNotes: 3} {
			if got := m.totalRows(state); got != want {
				t.Errorf("%c: %s has %d rows, want %d", tab, viewStateNames[state], got, want)
			}
		}
		if !strings.Contains(m.notice, "3 added") {
			t.Errorf("%c: notice %q", tab, m.notice)
		}
		if strip, _ := stripAndRule(t, m.View().Content); strings.Contains(strip, "+") {
			t.Errorf("%c: marks remain: %q", tab, strip)
		}
	}
}

// The tab strip marks each category with something waiting, from any tab.
func TestProjectIngest_TheStripMarksWhatIsWaiting(t *testing.T) {
	p := newProjectFS(t)
	addPending(t, p)
	m := p.openProject(t)
	m, _ = press(t, m, tea.WindowSizeMsg{Width: 140, Height: 30})
	strip, _ := stripAndRule(t, m.View().Content)
	for _, want := range []string{"Observations (0)", "Concepts (0 +1)", "Records (3 +2)", "Plans (2 +1)", "Notes (2 +1)"} {
		if !strings.Contains(strip, want) {
			t.Errorf("strip lacks %q: %q", want, strip)
		}
	}
	if v := m.View().Content; !strings.Contains(v, "3 on disk not yet ingested") {
		t.Errorf("no count on Observations:\n%s", v)
	}
	m, _ = press(t, m, ch('r'))
	if v := m.View().Content; !strings.Contains(v, "2 on disk not yet ingested") {
		t.Errorf("no count on Records:\n%s", v)
	}
}

// The project list marks projects with files waiting, and I ingests the workspace,
// a project that is only on disk included.
func TestProjectIngest_TheProjectListMarksAndIIngestsTheWorkspace(t *testing.T) {
	p := newProjectFS(t)
	addPending(t, p)
	testRecord{ID: "0001", Title: "A workspace decision"}.write(t, p.root+"/agents/decisions")
	m := p.openProject(t)
	m, _ = press(t, m, ch('q'))
	v := m.View().Content
	for _, want := range []string{"alpha (+3)", "4 on disk not yet ingested", "I ingests the workspace"} {
		if !strings.Contains(v, want) {
			t.Errorf("lacks %q:\n%s", want, v)
		}
	}
	records, documents := rowCounts(t, p.kb)
	m, _ = press(t, m, ch('I'))
	r, d := rowCounts(t, p.kb)
	if r != records+3 || d != documents+1 {
		t.Errorf("records %d->%d, documents %d->%d, want +3 and +1", records, r, documents, d)
	}
	if v := m.View().Content; strings.Contains(v, "(+") || strings.Contains(v, "not yet ingested") {
		t.Errorf("marks remain:\n%s", v)
	}
}

// A resized window resizes every tab's list, not only the first three.
func TestProjectIngest_AResizeReachesEveryTab(t *testing.T) {
	m := newProjectFS(t).openProject(t)
	m, _ = press(t, m, tea.WindowSizeMsg{Width: 140, Height: 50})
	for name, w := range map[string]int{"plans": m.planList.Width(), "notes": m.noteList.Width()} {
		if w != 136 {
			t.Errorf("%s list is %d wide, want 136", name, w)
		}
	}
}

// The top menu's Ingest is the project list's I.
func TestProjectIngest_TheTopMenuIngestIsI(t *testing.T) {
	p := newProjectFS(t)
	addPending(t, p)
	m, err := newTUIModelAt(p.kb, nil, tuiStart{state: viewMenu})
	if err != nil {
		t.Fatal(err)
	}
	for i, it := range topMenu() {
		if it.Verb == "ingest" {
			m.menuCursor = i
		}
	}
	records, documents := rowCounts(t, p.kb)
	m, _ = press(t, m, keyEnter)
	r, d := rowCounts(t, p.kb)
	if r != records+2 || d != documents+1 {
		t.Errorf("records %d->%d, documents %d->%d, want +2 and +1", records, r, documents, d)
	}
	if m.state != viewMenu || !strings.Contains(m.notice, "ingested the workspace: 3 added") {
		t.Errorf("state %s, notice %q", viewStateNames[m.state], m.notice)
	}
}

// Ingesting from a key shows no plan, so the result must say what DR-0068 asks:
// a status that arrived from a file, and the concepts that were created.
func TestProjectIngest_TheNoticeReportsStatusesAndNewConcepts(t *testing.T) {
	p := newProjectFS(t)
	testRecord{ID: "0002", Project: "alpha", Status: "accepted", Body: "\n[[Zebra]]\n"}.write(t, p.path("decisions"))
	m := p.openProject(t)
	m, _ = press(t, m, ch('i'))
	for _, want := range []string{"alpha/DR-0002 arrived accepted", "created Zebra"} {
		if !strings.Contains(m.View().Content, want) {
			t.Errorf("lacks %q: %q", want, m.notice)
		}
	}
}
