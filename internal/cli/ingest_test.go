package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	knowledge "github.com/rsdoiel/knowledge"
)

// testRecord describes a decision record to write into a fixture tree.
type testRecord struct {
	ID           string
	Project      string
	Title        string
	Date         string
	Status       string
	Kind         string
	Trigger      string
	Supersedes   []string
	SupersededBy []string
	RelatesTo    []string
	Initiative   string
	Body         string
	Tags         []string
}

// flowList renders a string slice as a flow sequence of quoted items.
func flowList(items []string) string {
	if len(items) == 0 {
		return "[]"
	}
	quoted := make([]string, len(items))
	for i, s := range items {
		quoted[i] = `"` + s + `"`
	}
	return "[" + strings.Join(quoted, ", ") + "]"
}

// write renders the record and writes it into dir, returning its path.
func (r testRecord) write(t *testing.T, dir string) string {
	t.Helper()
	if r.Date == "" {
		r.Date = "2026-08-01"
	}
	if r.Status == "" {
		r.Status = "accepted"
	}
	if r.Kind == "" {
		r.Kind = "decision"
	}
	if r.Title == "" {
		r.Title = "Record " + r.ID
	}
	if r.Body == "" {
		r.Body = "\n**Context.** Fixture record " + r.ID + ".\n"
	}
	src := fmt.Sprintf(`---
id: "%s"
title: "%s"
date: "%s"
status: %s
kind: %s
trigger: %s
project: %s
phase: ""
supersedes: %s
superseded_by: %s
relates_to: %s
initiative: "%s"
session: ""
decisions: []
tags: %s
uuid: ""
origin_host: ""
---%s`,
		r.ID, r.Title, r.Date, r.Status, r.Kind,
		quoteIfEmpty(r.Trigger), quoteIfEmpty(r.Project),
		flowList(r.Supersedes), flowList(r.SupersededBy), flowList(r.RelatesTo),
		r.Initiative, flowList(r.Tags), r.Body)

	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("MkdirAll %s: %v", dir, err)
	}
	path := filepath.Join(dir, r.ID+"-fixture.md")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatalf("WriteFile %s: %v", path, err)
	}
	return path
}

// quoteIfEmpty renders "" for an empty value and the bare value otherwise,
// matching the canonical rendering of trigger, project and session.
func quoteIfEmpty(s string) string {
	if s == "" {
		return `""`
	}
	return s
}

// openWorkspaceKB creates a workspace root with agents/knowledge.db inside it,
// so that ingest's default root (the parent of the database's directory) is
// the workspace root.
func openWorkspaceKB(t *testing.T) (*knowledge.KnowledgeBase, string) {
	t.Helper()
	root := t.TempDir()
	kb, err := knowledge.Open(knowledge.DefaultPath(root))
	if err != nil {
		t.Fatalf("knowledge.Open: %v", err)
	}
	t.Cleanup(func() { kb.Close() })
	return kb, root
}

// runIngest calls cmdIngest and decodes its JSON summary.
func runIngest(t *testing.T, kb *knowledge.KnowledgeBase, args ...string) ingestSummary {
	t.Helper()
	var out bytes.Buffer
	if err := cmdIngest(kb, nil, true, args, &out); err != nil {
		t.Fatalf("cmdIngest %v: %v", args, err)
	}
	assertValidJSON(t, out.Bytes())
	var s ingestSummary
	if err := json.Unmarshal(out.Bytes(), &s); err != nil {
		t.Fatalf("decoding summary: %v\n%s", err, out.String())
	}
	return s
}

// runIngestExpectingFailure is runIngest for a run that has failures. The summary
// is printed before the error is returned (the good records were still ingested),
// so it is decoded here and returned with the error, which must be non-nil: since
// X3 a bulk command that had failures exits with the class of the first one.
func runIngestExpectingFailure(t *testing.T, kb *knowledge.KnowledgeBase, args ...string) (ingestSummary, error) {
	t.Helper()
	var out bytes.Buffer
	err := cmdIngest(kb, nil, true, args, &out)
	if err == nil {
		t.Fatalf("cmdIngest %v succeeded, want it to report the failure as an error", args)
	}
	var s ingestSummary
	if jerr := json.Unmarshal(out.Bytes(), &s); jerr != nil {
		t.Fatalf("decoding summary: %v\n%s", jerr, out.String())
	}
	return s, err
}

func TestCmdIngest_AddsRecords(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	dir := filepath.Join(root, "agents", "clasm", "decisions")
	testRecord{ID: "0001", Project: "clasm", Trigger: "design"}.write(t, dir)
	testRecord{ID: "0002", Project: "clasm", Trigger: "live-test"}.write(t, dir)
	testRecord{ID: "0003", Project: "clasm"}.write(t, dir)

	s := runIngest(t, kb, dir)
	if s.Added != 3 || s.Updated != 0 || s.Skipped != 0 || s.Failed != 0 {
		t.Errorf("summary = %+v, want 3 added and nothing else", s)
	}

	p, err := kb.ProjectByName("clasm")
	if err != nil || p == nil {
		t.Fatalf("ingest did not create the clasm project: %v", err)
	}
	recs, err := kb.RecordsByProject(p.ID)
	if err != nil {
		t.Fatalf("RecordsByProject: %v", err)
	}
	if len(recs) != 3 {
		t.Errorf("got %d records in the database, want 3", len(recs))
	}
}

func TestCmdIngest_StoresPathsRelativeToRoot(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	dir := filepath.Join(root, "agents", "clasm", "decisions")
	testRecord{ID: "0001", Project: "clasm"}.write(t, dir)

	runIngest(t, kb, dir)

	p, _ := kb.ProjectByName("clasm")
	recs, _ := kb.RecordsByProject(p.ID)
	if len(recs) != 1 {
		t.Fatalf("got %d records, want 1", len(recs))
	}
	want := filepath.Join("agents", "clasm", "decisions", "0001-fixture.md")
	if recs[0].Path != want {
		t.Errorf("Path = %q, want %q — absolute paths do not survive merge between machines", recs[0].Path, want)
	}
}

func TestCmdIngest_SecondRunSkipsUnchanged(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	dir := filepath.Join(root, "agents", "clasm", "decisions")
	for _, id := range []string{"0001", "0002", "0003"} {
		testRecord{ID: id, Project: "clasm"}.write(t, dir)
	}

	if s := runIngest(t, kb, dir); s.Added != 3 {
		t.Fatalf("first run added %d, want 3", s.Added)
	}
	s := runIngest(t, kb, dir)
	if s.Skipped != 3 || s.Updated != 0 || s.Added != 0 {
		t.Errorf("second run = %+v, want 3 skipped, 0 updated, 0 added", s)
	}
}

func TestCmdIngest_ChangedFileIsUpdated(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	dir := filepath.Join(root, "agents", "clasm", "decisions")
	for _, id := range []string{"0001", "0002", "0003"} {
		testRecord{ID: id, Project: "clasm"}.write(t, dir)
	}
	runIngest(t, kb, dir)

	testRecord{ID: "0002", Project: "clasm", Body: "\n**Context.** Rewritten body.\n"}.write(t, dir)

	s := runIngest(t, kb, dir)
	if s.Updated != 1 || s.Skipped != 2 || s.Added != 0 {
		t.Errorf("summary = %+v, want exactly 1 updated and 2 skipped", s)
	}
}

// Two passes: a record may reference one that has not been read yet, so
// resolution cannot happen during the walk.
func TestCmdIngest_ForwardReferenceResolves(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	dir := filepath.Join(root, "agents", "clasm", "decisions")
	// 0002 supersedes 0003, which the walk reaches afterwards.
	testRecord{ID: "0002", Project: "clasm", Supersedes: []string{"0003"}}.write(t, dir)
	testRecord{ID: "0003", Project: "clasm", SupersededBy: []string{"0002"}}.write(t, dir)

	s := runIngest(t, kb, dir)
	if s.Supersedes != 1 {
		t.Fatalf("summary = %+v, want 1 supersedes relation from a forward reference", s)
	}

	p, _ := kb.ProjectByName("clasm")
	newer, err := kb.RecordByIdentity(kb.Workspace(), p.ID, "project", "0002")
	if err != nil {
		t.Fatalf("RecordByIdentity 0002: %v", err)
	}
	older, err := kb.RecordByIdentity(kb.Workspace(), p.ID, "project", "0003")
	if err != nil {
		t.Fatalf("RecordByIdentity 0003: %v", err)
	}
	rels, err := kb.RelationsFor(older.ID)
	if err != nil {
		t.Fatalf("RelationsFor: %v", err)
	}
	if len(rels) != 1 || rels[0].Relationship != "superseded_by" || rels[0].RecordID != newer.ID {
		t.Errorf("relations for 0003 = %+v, want one superseded_by pointing at 0002", rels)
	}
}

// superseded_by in a file is the inverse of a stored supersedes, never
// inserted in its own right; otherwise the pair would be stored twice.
func TestCmdIngest_SupersededByIsNotStoredDirectly(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	dir := filepath.Join(root, "agents", "clasm", "decisions")
	testRecord{ID: "0002", Project: "clasm", Supersedes: []string{"0003"}}.write(t, dir)
	testRecord{ID: "0003", Project: "clasm", SupersededBy: []string{"0002"}}.write(t, dir)

	runIngest(t, kb, dir)

	p, _ := kb.ProjectByName("clasm")
	newer, _ := kb.RecordByIdentity(kb.Workspace(), p.ID, "project", "0002")
	rels, _ := kb.RelationsFor(newer.ID)
	if len(rels) != 1 {
		t.Errorf("relations for 0002 = %+v, want exactly one (the stored supersedes)", rels)
	}
}

// Plan finding 1: a partial supersession leaves the older record accepted.
func TestCmdIngest_DoesNotDeriveStatusFromSupersession(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	dir := filepath.Join(root, "agents", "clasm", "decisions")
	testRecord{ID: "0159", Project: "clasm", Supersedes: []string{"0160"}}.write(t, dir)
	testRecord{ID: "0160", Project: "clasm", Status: "accepted", SupersededBy: []string{"0159"}}.write(t, dir)

	runIngest(t, kb, dir)

	p, _ := kb.ProjectByName("clasm")
	older, _ := kb.RecordByIdentity(kb.Workspace(), p.ID, "project", "0160")
	if older.Status != "accepted" {
		t.Errorf("status = %q, want accepted — ingest stores what the file says", older.Status)
	}
}

// A relates_to entry is [<scope>:]<id>. The workspace tier is scope
// "workspace" with a null project; a bare id inherits the citing record's own
// scope and project.
func TestCmdIngest_CrossTierRelatesToResolves(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	clasmDir := filepath.Join(root, "agents", "clasm", "decisions")
	wsDir := filepath.Join(root, "agents", "decisions")
	testRecord{ID: "0160", Project: "clasm"}.write(t, clasmDir)
	testRecord{ID: "0001", Project: "", RelatesTo: []string{"clasm:0160"}}.write(t, wsDir)

	runIngest(t, kb, clasmDir)
	s := runIngest(t, kb, wsDir)
	if s.RelatesTo != 1 {
		t.Fatalf("summary = %+v, want 1 relates_to resolved across tiers", s)
	}

	ws, err := kb.RecordByIdentity(kb.Workspace(), 0, "workspace", "0001")
	if err != nil {
		t.Fatalf("RecordByIdentity workspace 0001: %v", err)
	}
	if ws.Scope != "workspace" {
		t.Errorf("Scope = %q, want workspace for a record with an empty project", ws.Scope)
	}
	rels, _ := kb.RelationsFor(ws.ID)
	if len(rels) != 1 || rels[0].Relationship != "relates_to" {
		t.Errorf("relations = %+v, want one relates_to", rels)
	}
}

// TODO.md "kb ingest does not prune a relation removed from a record's
// frontmatter": record_relations only ever grew, since linkRelation inserted
// what a file declared but never deleted what it no longer declared.
func TestCmdIngest_RemovedRelatesToIsPruned(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	dir := filepath.Join(root, "agents", "clasm", "decisions")
	testRecord{ID: "0002", Project: "clasm", RelatesTo: []string{"0003"}}.write(t, dir)
	testRecord{ID: "0003", Project: "clasm"}.write(t, dir)
	runIngest(t, kb, dir)

	older := recordDBID(t, kb, "clasm", "0003")
	if rels, _ := kb.RelationsFor(older); len(rels) != 1 {
		t.Fatalf("relations for 0003 before removal = %+v, want 1", rels)
	}

	testRecord{ID: "0002", Project: "clasm"}.write(t, dir) // relates_to dropped
	runIngest(t, kb, dir)

	rels, err := kb.RelationsFor(older)
	if err != nil {
		t.Fatalf("RelationsFor: %v", err)
	}
	if len(rels) != 0 {
		t.Errorf("relations for 0003 after removal = %+v, want none — a relation dropped from the file should not survive re-ingest", rels)
	}
}

func TestCmdIngest_WorkspaceQualifiedRelatesToResolves(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	wsDir := filepath.Join(root, "agents", "decisions")
	clasmDir := filepath.Join(root, "agents", "clasm", "decisions")
	testRecord{ID: "0001", Project: ""}.write(t, wsDir)
	testRecord{ID: "0160", Project: "clasm", RelatesTo: []string{"workspace:0001"}}.write(t, clasmDir)

	runIngest(t, kb, wsDir)
	if s := runIngest(t, kb, clasmDir); s.RelatesTo != 1 {
		t.Errorf("summary = %+v, want 1 relates_to resolved to the workspace tier", s)
	}
}

// A stray DR- prefix in a reference should not fail a run.
func TestCmdIngest_StripsDRPrefixFromReferences(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	dir := filepath.Join(root, "agents", "clasm", "decisions")
	testRecord{ID: "0001", Project: "clasm"}.write(t, dir)
	testRecord{ID: "0002", Project: "clasm", RelatesTo: []string{"DR-0001"}}.write(t, dir)

	if s := runIngest(t, kb, dir); s.RelatesTo != 1 {
		t.Errorf("summary = %+v, want the DR- prefixed reference to resolve", s)
	}
}

// An unresolvable reference is reported and skipped, never fatal: failing
// would make ingest order significant, which two passes exist to avoid.
func TestCmdIngest_UnresolvedReferenceIsReportedNotFatal(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	wsDir := filepath.Join(root, "agents", "decisions")
	clasmDir := filepath.Join(root, "agents", "clasm", "decisions")
	testRecord{ID: "0160", Project: "clasm"}.write(t, clasmDir)
	testRecord{ID: "0001", Project: "", RelatesTo: []string{"clasm:0160"}}.write(t, wsDir)

	// Workspace tier first: clasm has not been ingested, so the target is absent.
	s := runIngest(t, kb, wsDir)
	if s.Added != 1 {
		t.Errorf("summary = %+v, want the record itself to be ingested", s)
	}
	if s.RelatesTo != 0 {
		t.Errorf("summary = %+v, want no relation written yet", s)
	}
	if len(s.Unresolved) != 1 || !strings.Contains(s.Unresolved[0], "clasm:0160") {
		t.Errorf("Unresolved = %v, want one entry naming clasm:0160", s.Unresolved)
	}

	// Re-running after clasm arrives resolves it, which is the documented remedy.
	runIngest(t, kb, clasmDir)
	s = runIngest(t, kb, wsDir)
	if s.RelatesTo != 1 {
		t.Errorf("summary = %+v, want the relation to resolve on the later run", s)
	}
	if len(s.Unresolved) != 0 {
		t.Errorf("Unresolved = %v, want none once the target exists", s.Unresolved)
	}
}

// Supersession is same-tier only, so a qualified entry cannot be honoured:
// writing both sides would mean writing into another repository.
func TestCmdIngest_QualifiedSupersedesIsMalformed(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	clasmDir := filepath.Join(root, "agents", "clasm", "decisions")
	wsDir := filepath.Join(root, "agents", "decisions")
	testRecord{ID: "0160", Project: "clasm"}.write(t, clasmDir)
	testRecord{ID: "0001", Project: "", Supersedes: []string{"clasm:0160"}}.write(t, wsDir)

	runIngest(t, kb, clasmDir)
	s := runIngest(t, kb, wsDir)

	if s.Supersedes != 0 {
		t.Errorf("summary = %+v, want no cross-tier supersession written", s)
	}
	if len(s.Malformed) != 1 || !strings.Contains(s.Malformed[0], "clasm:0160") {
		t.Errorf("Malformed = %v, want one entry naming the qualified supersedes", s.Malformed)
	}
}

func TestCmdIngest_DryRunWritesNothing(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	dir := filepath.Join(root, "agents", "clasm", "decisions")
	testRecord{ID: "0001", Project: "clasm"}.write(t, dir)
	testRecord{ID: "0002", Project: "clasm", Supersedes: []string{"0001"}}.write(t, dir)

	s := runIngest(t, kb, dir, "--dry-run")
	if s.Added != 2 {
		t.Errorf("summary = %+v, want --dry-run to report the same counts", s)
	}
	if !s.DryRun {
		t.Error("summary does not report DryRun")
	}
	// ProjectByName reports "not found" as (nil, nil), not as an error.
	if p, _ := kb.ProjectByName("clasm"); p != nil {
		t.Error("--dry-run created the clasm project")
	}

	// And a real run afterwards still reports them as additions.
	if s := runIngest(t, kb, dir); s.Added != 2 {
		t.Errorf("summary after a dry run = %+v, want 2 added", s)
	}
}

// Ingest never writes to record files; only kb record does.
func TestCmdIngest_NeverWritesToRecordFiles(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	dir := filepath.Join(root, "agents", "clasm", "decisions")
	paths := []string{
		testRecord{ID: "0001", Project: "clasm"}.write(t, dir),
		testRecord{ID: "0002", Project: "clasm", Supersedes: []string{"0001"}}.write(t, dir),
	}
	before := make(map[string][]byte, len(paths))
	for _, p := range paths {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatalf("ReadFile %s: %v", p, err)
		}
		before[p] = b
	}

	runIngest(t, kb, dir)

	for _, p := range paths {
		after, err := os.ReadFile(p)
		if err != nil {
			t.Fatalf("ReadFile %s: %v", p, err)
		}
		if !bytes.Equal(before[p], after) {
			t.Errorf("ingest modified %s", filepath.Base(p))
		}
	}
}

func TestCmdIngest_ParseFailureIsReportedAndItsGoodNeighboursIngested(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	dir := filepath.Join(root, "agents", "clasm", "decisions")
	testRecord{ID: "0001", Project: "clasm"}.write(t, dir)
	if err := os.WriteFile(filepath.Join(dir, "0002-broken.md"), []byte("no frontmatter here\n"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	s, err := runIngestExpectingFailure(t, kb, dir)
	if got := exitCodeFor(err); got != classData {
		t.Errorf("class = %v, want data: the file's content is wrong", got)
	}
	if s.Added != 1 {
		t.Errorf("summary = %+v, want the good record still ingested", s)
	}
	if s.Failed != 1 || len(s.Errors) != 1 {
		t.Errorf("summary = %+v, want 1 failure reported", s)
	}
}

// Additive only: a record whose file has vanished stays in the database and is
// reported, never deleted.
func TestCmdIngest_VanishedFileIsReportedNotDeleted(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	dir := filepath.Join(root, "agents", "clasm", "decisions")
	testRecord{ID: "0001", Project: "clasm"}.write(t, dir)
	path := testRecord{ID: "0002", Project: "clasm"}.write(t, dir)
	runIngest(t, kb, dir)

	if err := os.Remove(path); err != nil {
		t.Fatalf("Remove: %v", err)
	}
	s := runIngest(t, kb, dir)

	if len(s.Missing) != 1 || !strings.Contains(s.Missing[0], "0002") {
		t.Errorf("Missing = %v, want one entry naming the removed record", s.Missing)
	}
	p, _ := kb.ProjectByName("clasm")
	recs, _ := kb.RecordsByProject(p.ID)
	if len(recs) != 2 {
		t.Errorf("got %d records, want 2 — a vanished file must not delete its row", len(recs))
	}
}

// TODO.md "kb ingest never updates records.path when a record file moves but
// its body is unchanged": a pure move always skips (the checksum still
// matches), and the skip branch never wrote the new path.
func TestCmdIngest_MovedFileUpdatesPath(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	oldDir := filepath.Join(root, "agents", "clasm", "decisions")
	newDir := filepath.Join(root, "agents", "projects", "clasm", "decisions")
	oldPath := testRecord{ID: "0001", Project: "clasm"}.write(t, oldDir)
	runIngest(t, kb, oldDir)

	newPath := filepath.Join(newDir, filepath.Base(oldPath))
	if err := os.MkdirAll(newDir, 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.Rename(oldPath, newPath); err != nil {
		t.Fatalf("Rename: %v", err)
	}

	s := runIngest(t, kb, newDir)
	if s.Skipped != 1 {
		t.Fatalf("summary = %+v, want the moved-but-unchanged file to skip", s)
	}

	p, _ := kb.ProjectByName("clasm")
	rec, err := kb.RecordByIdentity(kb.Workspace(), p.ID, "project", "0001")
	if err != nil {
		t.Fatalf("RecordByIdentity: %v", err)
	}
	want := filepath.Join("agents", "projects", "clasm", "decisions", "0001-fixture.md")
	if rec.Path != want {
		t.Errorf("Path = %q, want %q — a pure move must update the stored path", rec.Path, want)
	}
}

// TODO.md "the downstream remediation advice is actively dangerous": a
// record whose file moved out of the ingested prefix looks identical to one
// whose file was actually deleted, so the message must not assert deletion
// as the only explanation.
func TestCmdIngest_MissingFileMessageDoesNotFlatlyRecommendRemoval(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	dir := filepath.Join(root, "agents", "clasm", "decisions")
	path := testRecord{ID: "0001", Project: "clasm"}.write(t, dir)
	runIngest(t, kb, dir)

	if err := os.Remove(path); err != nil {
		t.Fatalf("Remove: %v", err)
	}
	s := runIngest(t, kb, dir)

	if len(s.Missing) != 1 {
		t.Fatalf("Missing = %v, want one entry", s.Missing)
	}
	msg := s.Missing[0]
	if strings.Contains(msg, "is gone; use kb record remove to drop it") {
		t.Errorf("message = %q, asserts deletion as the only cause; a moved file looks identical to a deleted one", msg)
	}
	if !strings.Contains(msg, "moved") {
		t.Errorf("message = %q, want it to name a move as a possible cause", msg)
	}
}

// Design decision 3: the initiative field is materialised as a concept link.
func TestCmdIngest_InitiativeBecomesAConcept(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	dir := filepath.Join(root, "agents", "clasm", "decisions")
	testRecord{ID: "0001", Project: "clasm", Initiative: "eprints-to-rdm"}.write(t, dir)

	runIngest(t, kb, dir)

	p, err := kb.ProjectByName("clasm")
	if err != nil || p == nil {
		t.Fatalf("ProjectByName: %v", err)
	}
	concepts, err := kb.ProjectConcepts(p.ID)
	if err != nil {
		t.Fatalf("ProjectConcepts: %v", err)
	}
	for _, c := range concepts {
		if c.Name == "eprints-to-rdm" {
			return
		}
	}
	t.Errorf("concepts = %+v, want one named eprints-to-rdm", concepts)
}

// ─── wikilink-tagging W2 ─────────────────────────────────────────────────────

// recordDBID looks up a record's internal database id by its display RecordID,
// scoped to one project — the tests need this because RecordConcepts takes
// the internal id, not the display id used in fixtures.
func recordDBID(t *testing.T, kb *knowledge.KnowledgeBase, projectName, recordID string) int64 {
	t.Helper()
	p, err := kb.ProjectByName(projectName)
	if err != nil || p == nil {
		t.Fatalf("ProjectByName(%q): %v", projectName, err)
	}
	recs, err := kb.RecordsByProject(p.ID)
	if err != nil {
		t.Fatalf("RecordsByProject: %v", err)
	}
	for _, r := range recs {
		if r.RecordID == recordID {
			return r.ID
		}
	}
	t.Fatalf("no record %q found in project %q", recordID, projectName)
	return 0
}

func TestCmdIngest_WikilinkInBodyBecomesConcept(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	dir := filepath.Join(root, "agents", "clasm", "decisions")
	testRecord{ID: "0001", Project: "clasm", Body: "\nSee [[Foo]] for background.\n"}.write(t, dir)

	runIngest(t, kb, dir)

	concepts, err := kb.RecordConcepts(recordDBID(t, kb, "clasm", "0001"))
	if err != nil {
		t.Fatalf("RecordConcepts: %v", err)
	}
	if len(concepts) != 1 || concepts[0].Name != "Foo" {
		t.Errorf("RecordConcepts = %+v, want one concept named Foo", concepts)
	}
}

func TestCmdIngest_TagsFrontmatterBecomesConcepts(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	dir := filepath.Join(root, "agents", "clasm", "decisions")
	testRecord{ID: "0001", Project: "clasm", Tags: []string{"bar", "baz"}}.write(t, dir)

	runIngest(t, kb, dir)

	concepts, err := kb.RecordConcepts(recordDBID(t, kb, "clasm", "0001"))
	if err != nil {
		t.Fatalf("RecordConcepts: %v", err)
	}
	names := map[string]bool{}
	for _, c := range concepts {
		names[c.Name] = true
	}
	if len(concepts) != 2 || !names["bar"] || !names["baz"] {
		t.Errorf("RecordConcepts = %+v, want bar and baz", concepts)
	}
}

func TestCmdIngest_WikilinkAndTagsAreCaseInsensitive(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	dir := filepath.Join(root, "agents", "clasm", "decisions")
	testRecord{ID: "0001", Project: "clasm", Body: "\n[[Computer]] hardware is discussed here. I use a [[computer]] daily.\n"}.write(t, dir)

	runIngest(t, kb, dir)

	concepts, err := kb.RecordConcepts(recordDBID(t, kb, "clasm", "0001"))
	if err != nil {
		t.Fatalf("RecordConcepts: %v", err)
	}
	if len(concepts) != 1 {
		t.Errorf("RecordConcepts = %+v, want exactly one concept (case-insensitive fold)", concepts)
	}
}

func TestCmdIngest_ReingestUnchangedFileDoesNotDuplicateLinks(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	dir := filepath.Join(root, "agents", "clasm", "decisions")
	testRecord{ID: "0001", Project: "clasm", Body: "\nSee [[Foo]].\n"}.write(t, dir)

	runIngest(t, kb, dir)
	runIngest(t, kb, dir)

	concepts, err := kb.RecordConcepts(recordDBID(t, kb, "clasm", "0001"))
	if err != nil {
		t.Fatalf("RecordConcepts: %v", err)
	}
	if len(concepts) != 1 {
		t.Errorf("RecordConcepts = %+v, want exactly 1 after re-ingesting an unchanged file", concepts)
	}
}

// TODO.md "kb ingest does not prune a concept link removed from a record":
// same defect as the relation-prune gap above, in record_concepts.
func TestCmdIngest_RemovedWikilinkConceptIsPruned(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	dir := filepath.Join(root, "agents", "clasm", "decisions")
	testRecord{ID: "0001", Project: "clasm", Body: "\nSee [[Foo]].\n"}.write(t, dir)
	runIngest(t, kb, dir)

	id := recordDBID(t, kb, "clasm", "0001")
	if concepts, _ := kb.RecordConcepts(id); len(concepts) != 1 {
		t.Fatalf("concepts before removal = %+v, want 1", concepts)
	}

	testRecord{ID: "0001", Project: "clasm", Body: "\nNo more mentions.\n"}.write(t, dir)
	runIngest(t, kb, dir)

	concepts, err := kb.RecordConcepts(id)
	if err != nil {
		t.Fatalf("RecordConcepts: %v", err)
	}
	if len(concepts) != 0 {
		t.Errorf("concepts after removal = %+v, want none — a wikilink dropped from the body should not survive re-ingest", concepts)
	}
}

// TODO.md "[[NNNN]] in a record body mints a junk concept instead of citing a
// record": [[0007]] is the natural way to write "see DR-0007", but was
// silently resolved into a concept named "0007".
func TestCmdIngest_WikilinkRecordIDWarnsInsteadOfMintingConcept(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	dir := filepath.Join(root, "agents", "clasm", "decisions")
	testRecord{ID: "0007", Project: "clasm"}.write(t, dir)
	testRecord{ID: "0001", Project: "clasm", Body: "\nSee [[0007]] and [[DR-0007]].\n"}.write(t, dir)

	s := runIngest(t, kb, dir)

	concepts, err := kb.RecordConcepts(recordDBID(t, kb, "clasm", "0001"))
	if err != nil {
		t.Fatalf("RecordConcepts: %v", err)
	}
	if len(concepts) != 0 {
		t.Errorf("concepts = %+v, want none — [[0007]]/[[DR-0007]] should not mint a concept", concepts)
	}
	if len(s.Warnings) == 0 {
		t.Fatal("expected a warning about a record-id-shaped wikilink, got none")
	}
	joined := strings.Join(s.Warnings, "\n")
	if !strings.Contains(joined, "0007") {
		t.Errorf("warnings = %v, want one naming 0007", s.Warnings)
	}
}

func TestCmdIngest_DryRunCreatesNoConceptsOrLinks(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	dir := filepath.Join(root, "agents", "clasm", "decisions")
	testRecord{ID: "0001", Project: "clasm", Body: "\nSee [[Foo]].\n"}.write(t, dir)

	runIngest(t, kb, dir, "--dry-run")

	concepts, err := kb.Concepts()
	if err != nil {
		t.Fatalf("Concepts: %v", err)
	}
	for _, c := range concepts {
		if c.Name == "Foo" {
			t.Errorf("expected no Foo concept after --dry-run, got %+v", concepts)
		}
	}
}

func TestCmdIngest_WikilinkWhitespaceIsTrimmed(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	dir := filepath.Join(root, "agents", "clasm", "decisions")
	testRecord{ID: "0001", Project: "clasm", Body: "\nSee [[ Foo ]].\n"}.write(t, dir)

	runIngest(t, kb, dir)

	concepts, err := kb.RecordConcepts(recordDBID(t, kb, "clasm", "0001"))
	if err != nil {
		t.Fatalf("RecordConcepts: %v", err)
	}
	if len(concepts) != 1 || concepts[0].Name != "Foo" {
		t.Errorf("RecordConcepts = %+v, want one concept named Foo (whitespace trimmed)", concepts)
	}
}

func TestCmdIngest_RecordsAreSearchable(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	dir := filepath.Join(root, "agents", "clasm", "decisions")
	testRecord{
		ID: "0001", Project: "clasm",
		Title: "Associate the IAM instance profile",
		Body:  "\n**Context.** A distinctive phrase: xyzzykeyword.\n",
	}.write(t, dir)

	runIngest(t, kb, dir)

	results, err := kb.Search("xyzzykeyword")
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(results) == 0 {
		t.Fatal("record body is not searchable after ingest")
	}
}

func TestCmdIngest_RequiresAPath(t *testing.T) {
	kb, _ := openWorkspaceKB(t)
	var out bytes.Buffer
	if err := cmdIngest(kb, nil, false, nil, &out); err == nil {
		t.Error("expected an error when PATH is missing")
	}
}

func TestCmdIngest_RootOverride(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	other := filepath.Join(root, "other")
	dir := filepath.Join(other, "agents", "clasm", "decisions")
	testRecord{ID: "0001", Project: "clasm"}.write(t, dir)

	runIngest(t, kb, dir, "--root", other)

	p, _ := kb.ProjectByName("clasm")
	recs, _ := kb.RecordsByProject(p.ID)
	if len(recs) != 1 {
		t.Fatalf("got %d records, want 1", len(recs))
	}
	want := filepath.Join("agents", "clasm", "decisions", "0001-fixture.md")
	if recs[0].Path != want {
		t.Errorf("Path = %q, want %q with --root", recs[0].Path, want)
	}
}

func TestCmdIngest_HumanReadableOutput(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	dir := filepath.Join(root, "agents", "clasm", "decisions")
	testRecord{ID: "0001", Project: "clasm"}.write(t, dir)

	var out bytes.Buffer
	if err := cmdIngest(kb, nil, false, []string{dir}, &out); err != nil {
		t.Fatalf("cmdIngest: %v", err)
	}
	if !strings.Contains(out.String(), "added") {
		t.Errorf("output = %q, want it to report counts", out.String())
	}
}

// ─── Live corpus ─────────────────────────────────────────────────────────────

// liveCorpus returns the path to a real decisions directory, skipping when
// ~/WorkLab is not on this machine.
func liveCorpus(t *testing.T, root string, parts ...string) string {
	t.Helper()
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skipf("no home directory: %v", err)
	}
	src := filepath.Join(append([]string{home, "WorkLab"}, parts...)...)
	if fi, err := os.Stat(src); err != nil || !fi.IsDir() {
		t.Skipf("no corpus at %s", src)
	}
	// ingest reads only the workspace's agents tree, so the corpus is copied in.
	dir := filepath.Join(append([]string{root, "agents", "live"}, parts...)...)
	if err := os.CopyFS(dir, os.DirFS(src)); err != nil {
		t.Fatalf("copying %s: %v", src, err)
	}
	return dir
}

// The value of this corpus is its size and its age -- 172 records and
// climbing, hand-written over years, exercising frontmatter shapes no fixture
// would think to produce. Its exact contents are not this repository's to
// pin: it gained three records between 2026-08-25 and 2026-08-27, which broke
// the counts this test used to hardcode without anything being wrong. Assert
// the properties instead, counting the corpus rather than remembering it.
func TestCmdIngest_ClasmCorpus(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	dir := liveCorpus(t, root, "clasm", "decisions")

	onDisk, err := collectRecordFiles(dir)
	if err != nil {
		t.Fatalf("collectRecordFiles: %v", err)
	}
	want := len(onDisk)
	if want < 100 {
		t.Fatalf("found %d record files in %s, expected the large live corpus", want, dir)
	}

	s := runIngest(t, kb, dir)
	if s.Added != want {
		t.Errorf("Added = %d, want %d (one per record file on disk)", s.Added, want)
	}
	if s.Failed != 0 {
		t.Errorf("Failed = %d (%v), want 0", s.Failed, s.Errors)
	}
	// This corpus is the only one carrying real supersessions, including the
	// partial supersession the sup flag exists for. The exact counts grow;
	// that they are non-zero is why this corpus is here.
	if s.Supersedes < 2 {
		t.Errorf("Supersedes = %d, want at least 2", s.Supersedes)
	}
	if s.RelatesTo < 3 {
		t.Errorf("RelatesTo = %d, want at least 3", s.RelatesTo)
	}

	again := runIngest(t, kb, dir)
	if again.Skipped != want || again.Updated != 0 {
		t.Errorf("second run = %+v, want %d skipped and 0 updated", again, want)
	}
}

// The first real cross-tier reference: agents/decisions DR-0001 cites
// clasm:0160.
func TestCmdIngest_LiveCrossTierReference(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	clasmDir := liveCorpus(t, root, "clasm", "decisions")
	wsDir := liveCorpus(t, root, "agents", "decisions")

	runIngest(t, kb, clasmDir)
	s := runIngest(t, kb, wsDir)

	if s.Failed != 0 {
		t.Errorf("Failed = %d (%v), want 0", s.Failed, s.Errors)
	}
	if s.RelatesTo < 1 {
		t.Errorf("RelatesTo = %d, want at least the clasm:0160 reference", s.RelatesTo)
	}

	ws, err := kb.RecordByIdentity(kb.Workspace(), 0, "workspace", "0001")
	if err != nil {
		t.Fatalf("RecordByIdentity workspace 0001: %v", err)
	}
	rels, err := kb.RelationsFor(ws.ID)
	if err != nil {
		t.Fatalf("RelationsFor: %v", err)
	}
	clasm, err := kb.ProjectByName("clasm")
	if err != nil || clasm == nil {
		t.Fatalf("ProjectByName: %v", err)
	}
	target, err := kb.RecordByIdentity(kb.Workspace(), clasm.ID, "project", "0160")
	if err != nil {
		t.Fatalf("RecordByIdentity clasm 0160: %v", err)
	}
	for _, rel := range rels {
		if rel.RecordID == target.ID && rel.Relationship == "relates_to" {
			return
		}
	}
	t.Errorf("relations for workspace DR-0001 = %+v, want one relates_to pointing at clasm DR-0160", rels)
}

// Ingesting the workspace tier before clasm leaves the cross-tier reference
// unwritten, reports it, and succeeds; a later run resolves it.
func TestCmdIngest_LiveCrossTierOrderIndependence(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	clasmDir := liveCorpus(t, root, "clasm", "decisions")
	wsDir := liveCorpus(t, root, "agents", "decisions")

	first := runIngest(t, kb, wsDir)
	if first.Failed != 0 {
		t.Errorf("Failed = %d (%v), want 0 — an absent target must not fail the run", first.Failed, first.Errors)
	}
	if len(first.Unresolved) == 0 {
		t.Error("Unresolved is empty, want the clasm:0160 reference reported")
	}

	runIngest(t, kb, clasmDir)
	second := runIngest(t, kb, wsDir)
	if len(second.Unresolved) != 0 {
		t.Errorf("Unresolved = %v, want none once clasm has been ingested", second.Unresolved)
	}
}

// ─── a wikilink inside code is not a tag (found 2026-09-23, DR-0037) ─────────
//
// A record that documents wikilink syntax writes [[Name]] inside a code span or
// a fenced block. Ingest treated it as a real tag and minted a concept for it
// (that is where junk concepts like "..." and "recall: ..." came from), though
// `kb document tag`, density-linking and fuzzy-tag all already exclude code.

func TestCmdIngest_WikilinkInsideCodeDoesNotMintOrLinkAConcept(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	dir := filepath.Join(root, "agents", "clasm", "decisions")
	body := "\nThe syntax is `[[InlineExample]]` in prose.\n\n```\n[[FencedExample]]\n```\n\nA real tag: [[RealOne]].\n"
	testRecord{ID: "0001", Project: "clasm", Body: body}.write(t, dir)

	runIngest(t, kb, dir)

	concepts, err := kb.RecordConcepts(recordDBID(t, kb, "clasm", "0001"))
	if err != nil {
		t.Fatalf("RecordConcepts: %v", err)
	}
	if len(concepts) != 1 || concepts[0].Name != "RealOne" {
		t.Errorf("RecordConcepts = %+v, want only RealOne linked", concepts)
	}
	all, _ := kb.Concepts()
	for _, c := range all {
		if c.Name == "InlineExample" || c.Name == "FencedExample" {
			t.Errorf("concept %q was minted from a wikilink inside code", c.Name)
		}
	}
}

func TestCmdIngest_WikilinkBothInAndOutOfCodeStillLinks(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	dir := filepath.Join(root, "agents", "clasm", "decisions")
	testRecord{ID: "0001", Project: "clasm", Body: "\nUse `[[Both]]` like [[Both]] here.\n"}.write(t, dir)
	runIngest(t, kb, dir)
	concepts, _ := kb.RecordConcepts(recordDBID(t, kb, "clasm", "0001"))
	if len(concepts) != 1 || concepts[0].Name != "Both" {
		t.Errorf("RecordConcepts = %+v, want Both linked by its real mention", concepts)
	}
}

// A hard-wrapped [[wikilink]] in a record body is the ordinary one-line concept,
// and a wikilink holding a control character is skipped with a warning rather
// than minting a concept or failing the record (DR-0046).
func TestCmdIngest_HardWrappedWikilinkIsTheOrdinaryConcept(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	dir := filepath.Join(root, "agents", "clasm", "decisions")
	testRecord{ID: "0001", Project: "clasm", Body: "\nSee [[deterministic\noutput]] and [[deterministic output]] again.\n"}.write(t, dir)

	runIngest(t, kb, dir)

	concepts, err := kb.RecordConcepts(recordDBID(t, kb, "clasm", "0001"))
	if err != nil {
		t.Fatalf("RecordConcepts: %v", err)
	}
	if len(concepts) != 1 || concepts[0].Name != "deterministic output" {
		t.Errorf("RecordConcepts = %+v, want one concept 'deterministic output'", concepts)
	}
}

func TestCmdIngest_ControlCharacterWikilinkIsSkipped(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	dir := filepath.Join(root, "agents", "clasm", "decisions")
	testRecord{ID: "0001", Project: "clasm", Body: "\nBad [[esc\x1bseq]] and good [[Keeper]].\n"}.write(t, dir)

	runIngest(t, kb, dir)

	concepts, err := kb.RecordConcepts(recordDBID(t, kb, "clasm", "0001"))
	if err != nil {
		t.Fatalf("RecordConcepts: %v", err)
	}
	if len(concepts) != 1 || concepts[0].Name != "Keeper" {
		t.Errorf("RecordConcepts = %+v, want only Keeper", concepts)
	}
}

// The advice on a row whose file is gone names the verb that removes it, and
// does not claim there is none: kb record delete is that verb.
func TestCmdIngest_MissingRowNamesRecordDelete(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	dir := filepath.Join(root, "agents", "clasm", "decisions")
	testRecord{ID: "0001", Project: "clasm"}.write(t, dir)
	path := testRecord{ID: "0002", Project: "clasm"}.write(t, dir)
	runIngest(t, kb, dir)
	if err := os.Remove(path); err != nil {
		t.Fatalf("Remove: %v", err)
	}
	s := runIngest(t, kb, dir)
	if len(s.Missing) != 1 {
		t.Fatalf("Missing = %v, want one entry", s.Missing)
	}
	got := s.Missing[0]
	if strings.Contains(got, "no verb") {
		t.Errorf("the advice says kb has no verb to remove the row: %q", got)
	}
	if !strings.Contains(got, "kb record delete clasm/DR-0002") {
		t.Errorf("the advice does not give the command that removes the row: %q", got)
	}
}

// Reported 2026-10-16: `kb ingest agents/projects/clasm` failed on
// notes/2026-09-29-....md, "no frontmatter". The year of a dated note's name
// satisfied the four-digit record id. Notes are not records and need no
// frontmatter; ingesting a project directory reads only its records.
func TestCmdIngest_DatedNotesAreNotRecords(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	proj := filepath.Join(root, "agents", "clasm")
	testRecord{ID: "0001", Project: "clasm"}.write(t, filepath.Join(proj, "decisions"))
	notes := filepath.Join(proj, "notes")
	if err := os.MkdirAll(notes, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"2026-09-29-ownership-verification-steps-0-2.md", "2026-09-30-cli-restore-forms-live-run.md"} {
		if err := os.WriteFile(filepath.Join(notes, name), []byte("# A note\n\nNo frontmatter.\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	s := runIngest(t, kb, proj)
	if s.Added != 1 || s.Failed != 0 {
		t.Errorf("summary = %+v, want 1 added and no failures", s)
	}
}

func TestRecordFilePattern(t *testing.T) {
	for name, want := range map[string]bool{
		"0001-slug.md":                 true,
		"0160-iam-instance-profile.md": true,
		"2026-0001-odd-but-fine.md":    true,
		"2026-09-29-a-note.md":         false,
		"2026-09-30.md":                false,
		"2026-09-29-0001-dated-id.md":  false,
		"index.md":                     false,
		"0001-slug.txt":                false,
		"0001.md":                      false,
	} {
		if got := isRecordFileName(name); got != want {
			t.Errorf("%q: matches = %v, want %v", name, got, want)
		}
	}
}

// Reported 2026-10-16: the closing "kb: ingest: ..." line repeated the first
// error that the summary had just listed. The closing error says how many and
// carries the class; the listing is the report.
func TestCmdIngest_ClosingErrorDoesNotRepeatTheListedFailure(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	dir := filepath.Join(root, "agents", "clasm", "decisions")
	testRecord{ID: "0001", Project: "clasm"}.write(t, dir)
	os.WriteFile(filepath.Join(dir, "0002-broken.md"), []byte("no frontmatter here\n"), 0o644)

	s, err := runIngestExpectingFailure(t, kb, dir)
	if len(s.Errors) != 1 || !strings.Contains(s.Errors[0], "no frontmatter") {
		t.Fatalf("summary errors = %v, want the listed failure", s.Errors)
	}
	if strings.Contains(err.Error(), "no frontmatter") || strings.Contains(err.Error(), "0002-broken") {
		t.Errorf("closing error repeats the listed failure: %v", err)
	}
	if !strings.Contains(err.Error(), "1 error") {
		t.Errorf("closing error does not count the failures: %v", err)
	}
	if got := exitCodeFor(err); got != classData {
		t.Errorf("class = %v, want data (the first failure's class)", got)
	}
}

// The walk is recursive, so ingesting a project directory reaches its design,
// plans, feature_requests, notes and hand-off directories, which never hold
// decision records. A file there named NNNN-... is not one.
func TestCmdIngest_SkipsTheProjectLayoutsNonRecordDirectories(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	proj := filepath.Join(root, "agents", "clasm")
	testRecord{ID: "0001", Project: "clasm"}.write(t, filepath.Join(proj, "decisions"))
	for _, d := range []string{"design", "plans", "feature_requests", "notes", "hand-off"} {
		sub := filepath.Join(proj, d)
		os.MkdirAll(sub, 0o755)
		os.WriteFile(filepath.Join(sub, "0001-not-a-record.md"), []byte("# plain\n"), 0o644)
	}
	if s := runIngest(t, kb, proj); s.Added != 1 || s.Failed != 0 {
		t.Errorf("summary = %+v, want 1 added and no failures", s)
	}
	// Pointed at one of them directly, the user asked for it: it is read.
	s, _ := runIngestExpectingFailure(t, kb, filepath.Join(proj, "design"))
	if s.Failed != 1 {
		t.Errorf("pointing at design/ directly: summary = %+v, want the file read and refused", s)
	}
}

// DR-0078: [[target|display]] links the target, not the whole span.
func TestCmdIngest_WikilinkAliasLinksTarget(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	dir := filepath.Join(root, "agents", "clasm", "decisions")
	testRecord{ID: "0001", Project: "clasm", Body: "\nSee [[the-long-fire/Anna|Anna]].\n"}.write(t, dir)

	runIngest(t, kb, dir)

	concepts, err := kb.RecordConcepts(recordDBID(t, kb, "clasm", "0001"))
	if err != nil {
		t.Fatalf("RecordConcepts: %v", err)
	}
	if len(concepts) != 1 || concepts[0].Name != "the-long-fire/Anna" {
		t.Errorf("RecordConcepts = %+v, want one concept the-long-fire/Anna", concepts)
	}
}

// A record's `sources:` key links what it cites, and a document's does too
// (DR-0081 item 4). The key is re-derived on every ingest of the file.
func withSourcesKey(t *testing.T, path, list string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	s := string(data)
	i := strings.Index(s, "\ntags:")
	if i < 0 {
		t.Fatalf("no tags line in %s", s)
	}
	j := i + 1 + strings.Index(s[i+1:], "\n")
	s = s[:j+1] + "sources: " + list + "\n" + s[j+1:]
	if err := os.WriteFile(path, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestCmdIngest_RecordSourcesKeyLinksAndRederives(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	proj := filepath.Join(root, "agents", "work")
	path := testRecord{ID: "0001", Project: "work"}.write(t, filepath.Join(proj, "decisions"))
	withSourcesKey(t, path, `["10.1234/sparql", "https://example.org/a", "doi:10.9/pasted"]`)

	s := runIngest(t, kb, proj)
	if s.Added != 1 || s.Failed != 0 {
		t.Fatalf("summary = %+v", s)
	}
	warned := false
	for _, w := range s.Warnings {
		warned = warned || strings.Contains(w, "doi:10.9/pasted")
	}
	if !warned {
		t.Errorf("warnings = %v, want the pasted DOI named", s.Warnings)
	}
	p, _ := kb.ProjectByName("work")
	recs, _ := kb.RecordsByProject(p.ID)
	links, err := kb.RecordSources(recs[0].ID)
	if err != nil || len(links) != 2 {
		t.Fatalf("record links = %+v, %v, want the two good entries", links, err)
	}

	// Run again, unchanged (skipped) with one link lost: it is rebuilt.
	for _, l := range links {
		if err := kb.UnlinkRecordSource(recs[0].ID, l.Source.ID); err != nil {
			t.Fatal(err)
		}
	}
	s = runIngest(t, kb, proj)
	if s.Skipped != 1 {
		t.Fatalf("summary = %+v, want the unchanged record skipped", s)
	}
	if links, _ := kb.RecordSources(recs[0].ID); len(links) != 2 {
		t.Errorf("a skipped ingest did not rebuild the links: %+v", links)
	}

	// A dry run writes nothing.
	relinked, _ := kb.RecordSources(recs[0].ID)
	for _, l := range relinked {
		kb.UnlinkRecordSource(recs[0].ID, l.Source.ID)
	}
	var out bytes.Buffer
	if err := cmdIngest(kb, nil, true, []string{"--dry-run", proj}, &out); err != nil {
		t.Fatal(err)
	}
	if links, _ := kb.RecordSources(recs[0].ID); len(links) != 0 {
		t.Errorf("a dry run linked sources: %+v", links)
	}
}

func TestCmdDocument_IngestReportsSourcesLinkedAndWarnings(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	kb.AddProject("work", "")
	path := writeDocFixture(t, root+"/docs", "s.md", "---\ntitle: S\nsources: [\"10.1/a\", \"nonsense\"]\n---\n\ntext\n")
	var out bytes.Buffer
	if err := cmdDocument(kb, nil, false, []string{"ingest", path, "--project", "work"}, &out); err != nil {
		t.Fatalf("document ingest: %v", err)
	}
	if !strings.Contains(out.String(), "1 source linked") || !strings.Contains(out.String(), "source warning:") ||
		!strings.Contains(out.String(), "nonsense") {
		t.Errorf("output = %q", out.String())
	}
	out.Reset()
	if err := cmdDocument(kb, nil, true, []string{"ingest", path, "--project", "work"}, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), `"sources_linked": 1`) || !strings.Contains(out.String(), `"source_warnings"`) {
		t.Errorf("json = %s", out.String())
	}
}

func TestHelp_DescribesTheSourcesFrontMatterKey(t *testing.T) {
	for name, text := range map[string]string{"document": DocumentHelpText, "ingest": IngestHelpText} {
		for _, want := range []string{"sources", "source:ID", "DR-0081"} {
			if !strings.Contains(text, want) {
				t.Errorf("kb %s help does not mention %q", name, want)
			}
		}
	}
}
