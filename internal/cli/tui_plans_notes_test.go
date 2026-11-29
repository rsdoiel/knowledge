package cli

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	knowledge "github.com/rsdoiel/knowledge"
)

// A project's Plans and Notes tabs. Plans are the project's records of kind design
// and plan; Notes are its documents under notes/. Both read the database; a header
// counts the files on disk that are not in it (or have changed since), and i
// ingests them. Opening a tab never writes.

const (
	fixtureNote      = "---\ntitle: First note\ndescription: about zebras\n---\n\n# First note\n\nBody text.\n"
	fixturePlainNote = "# Second note\n\nMore body text.\n"
	fixtureHandOff   = "# A hand-off\n\nSomething handed off.\n"
)

// projectFS is a workspace whose project alpha has a design, a plan and a decision
// (ingested), two notes and a hand-off (ingested as documents), and a working
// directory that is not the workspace root.
type projectFS struct {
	root, dir string
	kb        *knowledge.KnowledgeBase
}

func (p projectFS) path(rel string) string { return filepath.Join(p.dir, rel) }

func (p projectFS) write(t *testing.T, rel, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p.path(rel)), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p.path(rel), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func newProjectFS(t *testing.T) projectFS {
	t.Helper()
	t.Setenv("KB_PAGER", "cat")
	t.Setenv("KB_PROJECT", "")
	kb, root := openWorkspaceKB(t)
	p := projectFS{root: root, dir: filepath.Join(root, "agents", "projects", "alpha"), kb: kb}
	for _, r := range []struct {
		dir string
		rec testRecord
	}{
		{"design", testRecord{ID: "DS-0001", Title: "A design brief", Kind: "design", Trigger: "design", Status: "proposed", Date: "2026-08-01"}},
		{"plans", testRecord{ID: "PL-0001", Title: "A plan", Kind: "plan", Trigger: "design", Status: "accepted", Date: "2026-08-02"}},
		{"decisions", testRecord{ID: "0001", Title: "A decision", Kind: "decision", Trigger: "design", Status: "proposed", Date: "2026-08-03"}},
	} {
		r.rec.Project = "alpha"
		r.rec.write(t, p.path(r.dir))
	}
	runIngest(t, kb, p.dir)
	p.write(t, "notes/20261101-first-note.md", fixtureNote)
	p.write(t, "notes/second-note.md", fixturePlainNote)
	p.write(t, "hand-off/20261102-hand-off.md", fixtureHandOff)
	pr, err := kb.ProjectByName("alpha")
	if err != nil || pr == nil {
		t.Fatalf("ProjectByName(alpha): %v", err)
	}
	t.Chdir(root) // the stored paths are relative to the workspace root
	for _, f := range []string{"notes/20261101-first-note.md", "notes/second-note.md", "hand-off/20261102-hand-off.md"} {
		if _, err := kb.IngestDocument(pr.ID, filepath.Join("agents", "projects", "alpha", f), knowledge.DocumentIngestOptions{}); err != nil {
			t.Fatalf("IngestDocument %s: %v", f, err)
		}
	}
	t.Chdir(t.TempDir()) // the TUI must not depend on where it was started
	return p
}

// openProject is the TUI on the tabs of project alpha.
func (p projectFS) openProject(t *testing.T) *tuiModel {
	t.Helper()
	m, err := newTUIModelAt(p.kb, nil, tuiStart{state: viewProjects})
	if err != nil {
		t.Fatalf("newTUIModelAt: %v", err)
	}
	next, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	m = next.(*tuiModel)
	selectProject(t, m, "alpha")
	m, _ = press(t, m, keyEnter)
	if m.state != viewObservations {
		t.Fatalf("state = %s, want the project's tabs", viewStateNames[m.state])
	}
	return m
}

func rowCounts(t *testing.T, kb *knowledge.KnowledgeBase) (records, documents int) {
	t.Helper()
	recs, err := kb.ListRecords(knowledge.RecordFilter{})
	if err != nil {
		t.Fatal(err)
	}
	docs, err := kb.Documents(0)
	if err != nil {
		t.Fatal(err)
	}
	return len(recs), len(docs)
}

// ─── Plans ───────────────────────────────────────────────────────────────────

func TestPlans_TheTabListsTheProjectsDesignsAndPlansOnly(t *testing.T) {
	m := newProjectFS(t).openProject(t)
	m, _ = press(t, m, ch('p'))
	if m.state != viewPlans {
		t.Fatalf("state = %s, want the Plans tab", viewStateNames[m.state])
	}
	v := m.View().Content
	for _, want := range []string{"A design brief", "A plan", "Plans (2)", "Records (3)", "Notes (2)"} {
		if !strings.Contains(v, want) {
			t.Errorf("the Plans tab lacks %q:\n%s", want, v)
		}
	}
	if strings.Contains(v, "A decision") {
		t.Errorf("a decision is on the Plans tab:\n%s", v)
	}
}

func TestPlans_EnterReadsAndEEditsAProposedOne(t *testing.T) {
	p := newProjectFS(t)
	m := p.openProject(t)
	seam := fakePagerSeam(t)
	m, _ = press(t, m, ch('p'))
	selectPlan(t, m, "A design brief")
	m, _ = press(t, m, keyEnter)
	if seam.calls != 1 || !strings.Contains(seam.raw, "A design brief") {
		t.Fatalf("Enter did not show the record in the pager: calls %d, raw %q", seam.calls, seam.raw)
	}
	m, _ = donePager(t, m, func() tea.Msg { return pagerDoneMsg{purpose: "read"} })
	if m.state != viewPlans {
		t.Fatalf("after reading, state = %s, want the Plans tab", viewStateNames[m.state])
	}

	t.Setenv("VISUAL", "")
	t.Setenv("EDITOR", "stand-in-editor")
	fakeDraftEditor(t, func(call int, path string) {
		amendFile(t, path, "Fixture record DS-0001.", "Fixture record DS-0001, amended.")
	})
	m, cmd := press(t, m, ch('e'))
	if cmd == nil {
		t.Fatal("e did not start the editor")
	}
	next, _ := m.Update(cmd())
	m = next.(*tuiModel)
	if m.state != viewRecordEdit {
		t.Fatalf("state = %s, want the diff", viewStateNames[m.state])
	}
	m, _ = press(t, m, ch('y'))
	if m.state != viewPlans {
		t.Errorf("after y, state = %s, want back on the Plans tab", viewStateNames[m.state])
	}
	if got, _ := os.ReadFile(p.path("design/DS-0001-fixture.md")); !strings.Contains(string(got), "amended") {
		t.Errorf("the design file was not updated:\n%s", got)
	}

	// An accepted plan is superseded, not edited.
	selectPlan(t, m, "A plan")
	m, _ = press(t, m, ch('e'))
	if m.state != viewPlans || !strings.Contains(m.notice, "supersede") {
		t.Errorf("state %s, notice %q; want the Plans tab and a note to supersede", viewStateNames[m.state], m.notice)
	}
}

func TestPlans_FilesNotIngestedAreCountedAndIIngestsThem(t *testing.T) {
	p := newProjectFS(t)
	// A new plan on disk, and a design changed on disk since it was ingested.
	(testRecord{ID: "PL-0002", Title: "A newer plan", Kind: "plan", Trigger: "design", Status: "proposed", Project: "alpha", Date: "2026-08-04"}).write(t, p.path("plans"))
	amendFile(t, p.path("design/DS-0001-fixture.md"), "Fixture record DS-0001.", "Fixture record DS-0001, changed on disk.")
	m := p.openProject(t)
	m, _ = press(t, m, ch('p'))
	v := m.View().Content
	if !strings.Contains(v, "2 on disk") || !strings.Contains(v, "i ingest") {
		t.Fatalf("the tab should count the 2 files and offer i:\n%s", v)
	}
	if strings.Contains(v, "A newer plan") {
		t.Fatal("a file that was never ingested is listed")
	}
	recs, _ := rowCounts(t, p.kb)

	m, _ = press(t, m, ch('i'))
	v = m.View().Content
	if strings.Contains(v, "on disk") {
		t.Errorf("the count is still shown after i:\n%s", v)
	}
	if !strings.Contains(v, "A newer plan") || !strings.Contains(v, "Plans (3)") {
		t.Errorf("the new plan is not listed after i:\n%s", v)
	}
	if after, _ := rowCounts(t, p.kb); after != recs+1 {
		t.Errorf("records %d -> %d, want one more", recs, after)
	}
	rec, err := resolveRecordForWrite(p.kb, "alpha/DS-0001", recordFlags{})
	if err != nil || !strings.Contains(rec.Body, "changed on disk") {
		t.Errorf("the changed design was not re-ingested: %v", err)
	}
	if !strings.Contains(m.notice, "ingested") {
		t.Errorf("notice = %q, want it to say what was ingested", m.notice)
	}
}

func TestPlans_NHasNoNewKeyAndOpeningATabWritesNothing(t *testing.T) {
	p := newProjectFS(t)
	(testRecord{ID: "PL-0002", Title: "A newer plan", Kind: "plan", Trigger: "design", Status: "proposed", Project: "alpha"}).write(t, p.path("plans"))
	p.write(t, "notes/third-note.md", "# Third\n\ntext\n")
	beforeRecs, beforeDocs := rowCounts(t, p.kb)
	m := p.openProject(t)
	m, _ = press(t, m, ch('p'))
	m, _ = press(t, m, ch('n'))
	if m.state != viewPlans {
		t.Errorf("n on the Plans tab left it (state %s): there is no new key", viewStateNames[m.state])
	}
	m, _ = press(t, m, ch('N'))
	if m.state != viewNotes {
		t.Fatalf("state = %s, want the Notes tab", viewStateNames[m.state])
	}
	m, _ = press(t, m, ch('n'))
	if m.state != viewNotes {
		t.Errorf("n on the Notes tab left it (state %s): there is no new key", viewStateNames[m.state])
	}
	if recs, docs := rowCounts(t, p.kb); recs != beforeRecs || docs != beforeDocs {
		t.Errorf("opening the tabs wrote: records %d -> %d, documents %d -> %d", beforeRecs, recs, beforeDocs, docs)
	}
}

func TestPlans_TheTabsHaveKeysAndTheStripFitsEightyColumns(t *testing.T) {
	p := newProjectFS(t)
	m, err := newTUIModelAt(p.kb, nil, tuiStart{state: viewProjects})
	if err != nil {
		t.Fatal(err)
	}
	next, _ := m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	m = next.(*tuiModel)
	selectProject(t, m, "alpha")
	m, _ = press(t, m, keyEnter)
	strip, _ := stripAndRule(t, m.View().Content)
	for _, want := range []string{"Observations", "Concepts", "Records", "Plans", "Notes"} {
		if !strings.Contains(strip, want) {
			t.Errorf("at 80 columns the strip lacks %q: %q", want, strip)
		}
	}
	for _, k := range []tea.Msg{ch('p'), ch('N'), ch('r'), ch('c'), ch('o')} {
		m, _ = press(t, m, k)
	}
	if m.state != viewObservations {
		t.Errorf("p N r c o should end on Observations, got %s", viewStateNames[m.state])
	}
}

func selectPlan(t *testing.T, m *tuiModel, title string) {
	t.Helper()
	for i, it := range m.planList.Items() {
		if r, ok := it.(recordItem); ok && r.r.Title == title {
			m.planList.Select(i)
			return
		}
	}
	t.Fatalf("no plan titled %q on the Plans tab", title)
}

// ─── Notes ───────────────────────────────────────────────────────────────────

func TestNotes_TheTabListsTheProjectsNotesAndNotItsHandOffs(t *testing.T) {
	m := newProjectFS(t).openProject(t)
	m, _ = press(t, m, ch('N'))
	if m.state != viewNotes {
		t.Fatalf("state = %s, want the Notes tab", viewStateNames[m.state])
	}
	v := m.View().Content
	for _, want := range []string{"First note", "Second note", "Notes (2)"} {
		if !strings.Contains(v, want) {
			t.Errorf("the Notes tab lacks %q:\n%s", want, v)
		}
	}
	if strings.Contains(v, "A hand-off") {
		t.Errorf("a hand-off is on the Notes tab:\n%s", v)
	}
}

func selectNote(t *testing.T, m *tuiModel, title string) {
	t.Helper()
	for i, it := range m.noteList.Items() {
		if d, ok := it.(documentItem); ok && d.d.Title == title {
			m.noteList.Select(i)
			return
		}
	}
	t.Fatalf("no note titled %q on the Notes tab", title)
}

func TestNotes_EnterReadsTheFileInThePager(t *testing.T) {
	m := newProjectFS(t).openProject(t)
	seam := fakePagerSeam(t)
	m, _ = press(t, m, ch('N'))
	selectNote(t, m, "First note")
	m, _ = press(t, m, keyEnter)
	if seam.calls != 1 || !strings.Contains(seam.raw, "Body text.") {
		t.Fatalf("calls %d, raw %q; want the note's file in the pager", seam.calls, seam.raw)
	}
	m, _ = donePager(t, m, func() tea.Msg { return pagerDoneMsg{purpose: "read"} })
	if m.state != viewNotes {
		t.Errorf("after reading, state = %s, want the Notes tab", viewStateNames[m.state])
	}
}

func TestNotes_EEditsADraftAndTheNoteIsIngestedAgain(t *testing.T) {
	p := newProjectFS(t)
	m := p.openProject(t)
	t.Setenv("VISUAL", "")
	t.Setenv("EDITOR", "stand-in-editor")
	var draft string
	fakeDraftEditor(t, func(call int, path string) {
		draft = path
		amendFile(t, path, "Body text.", "Body text, amended.")
	})
	m, _ = press(t, m, ch('N'))
	selectNote(t, m, "First note")
	m, cmd := press(t, m, ch('e'))
	if cmd == nil {
		t.Fatal("e did not start the editor")
	}
	if got, _ := os.ReadFile(p.path("notes/20261101-first-note.md")); !strings.Contains(string(got), "Body text.") {
		t.Fatal("the note changed before the editor ran")
	}
	next, _ := m.Update(cmd())
	m = next.(*tuiModel)
	v := m.View().Content
	if m.state != viewRecordEdit || !strings.Contains(v, "+Body text, amended.") || !strings.Contains(v, "y apply") {
		t.Fatalf("state %s; want the diff with y apply:\n%s", viewStateNames[m.state], v)
	}
	if got, _ := os.ReadFile(p.path("notes/20261101-first-note.md")); strings.Contains(string(got), "amended") {
		t.Fatal("the note changed before y")
	}
	m, _ = press(t, m, ch('y'))
	if m.state != viewNotes {
		t.Errorf("after y, state = %s, want the Notes tab", viewStateNames[m.state])
	}
	if got, _ := os.ReadFile(p.path("notes/20261101-first-note.md")); !strings.Contains(string(got), "Body text, amended.") {
		t.Errorf("the note was not updated:\n%s", got)
	}
	// Ingested again: the stored checksum is the file's, so nothing is stale.
	if strings.Contains(m.View().Content, "on disk") {
		t.Errorf("the edited note is counted as not ingested:\n%s", m.View().Content)
	}
	if _, err := os.Stat(draft); !os.IsNotExist(err) {
		t.Errorf("the draft was left behind: %s", draft)
	}
	if notes, _ := notesIn(t, p); len(notes) != 2 {
		t.Errorf("the notes list has %d entries, want 2", len(notes))
	}
}

func notesIn(t *testing.T, p projectFS) ([]knowledge.Document, error) {
	t.Helper()
	pr, _ := p.kb.ProjectByName("alpha")
	docs, err := p.kb.Documents(pr.ID)
	var out []knowledge.Document
	for _, d := range docs {
		if strings.Contains(d.Path, "/notes/") {
			out = append(out, d)
		}
	}
	return out, err
}

func TestNotes_ABrokenFrontmatterDraftIsRefused(t *testing.T) {
	p := newProjectFS(t)
	m := p.openProject(t)
	t.Setenv("VISUAL", "")
	t.Setenv("EDITOR", "stand-in-editor")
	fakeDraftEditor(t, func(call int, path string) { amendFile(t, path, "title: First note", "title: [First note") })
	m, _ = press(t, m, ch('N'))
	selectNote(t, m, "First note")
	m, cmd := press(t, m, ch('e'))
	next, _ := m.Update(cmd())
	m = next.(*tuiModel)
	v := m.View().Content
	if m.state != viewRecordEdit || !strings.Contains(v, "frontmatter") || strings.Contains(v, "y apply") {
		t.Errorf("state %s; want a refusal naming the frontmatter and no y apply:\n%s", viewStateNames[m.state], v)
	}
}

func TestNotes_ANoteHasNoStatusGateAndAConflictKeepsBoth(t *testing.T) {
	p := newProjectFS(t)
	m := p.openProject(t)
	t.Setenv("VISUAL", "")
	t.Setenv("EDITOR", "stand-in-editor")
	fakeDraftEditor(t, func(call int, path string) { amendFile(t, path, "More body text.", "More body text, mine.") })
	m, _ = press(t, m, ch('N'))
	selectNote(t, m, "Second note")
	m, cmd := press(t, m, ch('e'))
	next, _ := m.Update(cmd())
	m = next.(*tuiModel)
	if m.state != viewRecordEdit {
		t.Fatalf("state = %s, want the diff (a note can always be edited)", viewStateNames[m.state])
	}
	amendFile(t, p.path("notes/second-note.md"), "More body text.", "More body text, a model's.")
	m, _ = press(t, m, ch('y'))
	if got, _ := os.ReadFile(p.path("notes/second-note.md")); !strings.Contains(string(got), "a model's") {
		t.Errorf("the concurrent change was overwritten:\n%s", got)
	}
	if got, err := os.ReadFile(p.path("notes/second-note.edited")); err != nil || !strings.Contains(string(got), "mine") {
		t.Errorf("the person's version was not kept: %v", err)
	}
	if !strings.Contains(m.notice, ".edited") {
		t.Errorf("notice = %q, want it to name the .edited file", m.notice)
	}
}

func TestNotes_FilesNotIngestedAreCountedAndIIngestsThem(t *testing.T) {
	p := newProjectFS(t)
	p.write(t, "notes/third-note.md", "# Third note\n\ntext\n")
	amendFile(t, p.path("notes/second-note.md"), "More body text.", "More body text, changed on disk.")
	m := p.openProject(t)
	m, _ = press(t, m, ch('N'))
	v := m.View().Content
	if !strings.Contains(v, "2 on disk") || !strings.Contains(v, "i ingest") {
		t.Fatalf("the tab should count 2 files and offer i:\n%s", v)
	}
	_, docs := rowCounts(t, p.kb)
	m, _ = press(t, m, ch('i'))
	v = m.View().Content
	if strings.Contains(v, "on disk") || !strings.Contains(v, "Third note") || !strings.Contains(v, "Notes (3)") {
		t.Errorf("after i the note should be listed and nothing counted:\n%s", v)
	}
	if _, after := rowCounts(t, p.kb); after != docs+1 {
		t.Errorf("documents %d -> %d, want one more", docs, after)
	}
}

func TestNotes_EWhileReadingInTheBuiltInViewer(t *testing.T) {
	p := newProjectFS(t)
	m := p.openProject(t)
	fakePagerSeam(t)
	t.Setenv("KB_PAGER", "")
	t.Setenv("PATH", t.TempDir())
	t.Setenv("VISUAL", "")
	t.Setenv("EDITOR", "stand-in-editor")
	fakeDraftEditor(t, func(call int, path string) { amendFile(t, path, "Body text.", "Body text, from the viewer.") })
	m, _ = press(t, m, ch('N'))
	selectNote(t, m, "First note")
	m, _ = press(t, m, keyEnter)
	if m.state != viewText {
		t.Fatalf("state = %s, want the built-in viewer", viewStateNames[m.state])
	}
	m, cmd := press(t, m, ch('e'))
	if cmd == nil {
		t.Fatal("e in the viewer did not start the editor")
	}
	next, _ := m.Update(cmd())
	m = next.(*tuiModel)
	m, _ = press(t, m, ch('y'))
	if m.state != viewNotes {
		t.Errorf("state after y = %s, want the Notes tab", viewStateNames[m.state])
	}
	if got, _ := os.ReadFile(p.path("notes/20261101-first-note.md")); !strings.Contains(string(got), "from the viewer") {
		t.Errorf("the note was not updated:\n%s", got)
	}
}

// ─── the checks behind the tabs ──────────────────────────────────────────────

func TestValidateEditedNote(t *testing.T) {
	before := []byte(fixtureNote)
	for name, c := range map[string]struct {
		after string
		ok    bool
	}{
		"a body edit":                   {strings.Replace(fixtureNote, "Body text.", "Body text, more.", 1), true},
		"frontmatter still fine":        {strings.Replace(fixtureNote, "First note", "Renamed", 1), true},
		"no frontmatter at all":         {fixturePlainNote, true},
		"broken frontmatter":            {strings.Replace(fixtureNote, "title: First note", "title: [First", 1), false},
		"an unclosed frontmatter fence": {"---\ntitle: x\n\n# Body\n", false},
		"an emptied file":               {"", false},
		"only whitespace":               {"  \n\n", false},
	} {
		err := validateEditedNote(before, []byte(c.after))
		if (err == nil) != c.ok {
			t.Errorf("%s: err = %v, want ok=%v", name, err, c.ok)
		}
	}
}

func TestPlanFilesStale_CountsOnlyDesignAndPlanRecordsThatDiffer(t *testing.T) {
	p := newProjectFS(t)
	// A free-form file in design/ is not a record and is not counted.
	p.write(t, "design/an-old-brief.md", "# Old\n")
	if n, err := stalePlanFiles(p.kb, p.root, "alpha"); err != nil || n != 0 {
		t.Fatalf("stalePlanFiles = %d, %v; want 0", n, err)
	}
	(testRecord{ID: "DS-0002", Title: "Another", Kind: "design", Trigger: "design", Status: "proposed", Project: "alpha"}).write(t, p.path("design"))
	amendFile(t, p.path("plans/PL-0001-fixture.md"), "Fixture record PL-0001.", "Fixture record PL-0001, edited.")
	if n, err := stalePlanFiles(p.kb, p.root, "alpha"); err != nil || n != 2 {
		t.Errorf("stalePlanFiles = %d, %v; want 2 (one new, one changed)", n, err)
	}
}

func TestStaleNoteFiles_UsesTheDocumentIngestsOwnVerdictFromAnyDirectory(t *testing.T) {
	p := newProjectFS(t)
	pr, _ := p.kb.ProjectByName("alpha")
	if n, err := staleNoteFiles(p.kb, p.root, "alpha", pr.ID); err != nil || n != 0 {
		t.Fatalf("staleNoteFiles = %d, %v; want 0 from a working directory that is not the root", n, err)
	}
	p.write(t, "notes/new-note.md", "# New\n")
	amendFile(t, p.path("notes/second-note.md"), "More body text.", "More, changed.")
	if n, err := staleNoteFiles(p.kb, p.root, "alpha", pr.ID); err != nil || n != 2 {
		t.Errorf("staleNoteFiles = %d, %v; want 2", n, err)
	}
	// Counting writes nothing.
	if _, docs := rowCounts(t, p.kb); docs != 3 {
		t.Errorf("documents = %d, want the 3 that were ingested", docs)
	}
}

// A real editor process on a real terminal, from the Notes tab of the built binary.
func TestBinary_TUIEditANoteFromTheNotesTabWithARealEditor(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("pseudo-terminal test is Linux only")
	}
	builtKB(t) // builds from the package directory, before the fixture moves away from it
	p := newProjectFS(t)
	script := filepath.Join(t.TempDir(), "editor.sh")
	body := "#!/bin/sh\nsed -i 's/Body text\\./Body text, by a real editor./' \"$1\"\n"
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("VISUAL", "")
	t.Setenv("EDITOR", script)
	master, screen, wait := startOnATerminal(t, p.root, "-i", "project", "list")
	screen.waitFor(t, "alpha")
	master.WriteString("\r")
	screen.waitFor(t, "Notes (2)")
	master.WriteString("N")
	screen.waitFor(t, "Second note")
	master.WriteString("/")
	screen.waitFor(t, "Filter:")
	master.WriteString("First")
	master.WriteString("\r")
	master.WriteString("e")
	screen.waitFor(t, "by a real editor")
	screen.waitFor(t, "y apply")
	master.WriteString("y")
	screen.waitFor(t, "updated from your edit")
	if got, _ := os.ReadFile(p.path("notes/20261101-first-note.md")); !strings.Contains(string(got), "by a real editor") {
		t.Errorf("the note was not updated:\n%s", got)
	}
	master.WriteString("qqqq")
	if code := wait(); code != 0 {
		t.Errorf("exit = %d, want 0:\n%s", code, screen.text())
	}
}
