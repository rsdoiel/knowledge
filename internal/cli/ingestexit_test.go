package cli

import (
	"bytes"
	"encoding/json"
	knowledge "github.com/rsdoiel/knowledge"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// `kb ingest` with two bad records out of three printed two errors and exited 0.
// A bulk command still does everything it can (the good records are ingested),
// but it now says it did not fully succeed: it exits with the class of the first
// failure, in path order so the answer does not depend on directory listing
// order, and still prints the counts (workspace DR-0003 rule 4, DR-0047 item 6).

const badRecord = "---\nid: \"0002\"\ntitle: \"\"\n---\nbroken\n"

func ingestDir(t *testing.T) (dir string, run func(jsonOut bool, extra ...string) (int, string, string)) {
	t.Helper()
	kb, root := openWorkspaceKB(t)
	dir = filepath.Join(root, "agents", "projects", "clasm", "decisions")
	return dir, func(jsonOut bool, extra ...string) (int, string, string) {
		var out, errOut bytes.Buffer
		code := dispatch(verbs, kb, nil, jsonOut, append([]string{"ingest", "clasm"}, extra...), &out, &errOut)
		return code, out.String(), errOut.String()
	}
}

func TestCmdIngest_MalformedRecordsExit65AfterIngestingTheGoodOnes(t *testing.T) {
	dir, run := ingestDir(t)
	testRecord{ID: "0001", Project: "clasm"}.write(t, dir)
	writeRaw(t, dir, "0002-bad.md", badRecord)
	writeRaw(t, dir, "0003-none.md", "no frontmatter at all\n")

	code, out, errOut := run(false)
	if code != 65 {
		t.Errorf("exit %d, want 65 (data); stderr %q", code, errOut)
	}
	if !strings.Contains(out, "1 added") || !strings.Contains(out, "2 failed") {
		t.Errorf("stdout %q should still print the counts: 1 added, 2 failed", out)
	}
	if !strings.Contains(out, "0002-bad.md") || !strings.Contains(out, "0003-none.md") {
		t.Errorf("stdout %q should still list each failure", out)
	}
	if !strings.Contains(errOut, "2") {
		t.Errorf("stderr %q should say how many failed", errOut)
	}
	// The good record was ingested despite the failures.
	code, out, _ = run(false)
	if !strings.Contains(out, "1 skipped") {
		t.Errorf("second run stdout %q: the good record should now be skipped (already ingested)", out)
	}
}

func TestCmdIngest_AllGoodExitsZero(t *testing.T) {
	dir, run := ingestDir(t)
	testRecord{ID: "0001", Project: "clasm"}.write(t, dir)
	if code, out, errOut := run(false); code != 0 || errOut != "" {
		t.Errorf("exit %d stderr %q stdout %q, want a clean 0", code, errOut, out)
	}
}

// Warnings and unresolved references are information, not failures: the record
// was ingested. Only a file that could not be ingested is an error.
func TestCmdIngest_WarningsAndUnresolvedReferencesStayExitZero(t *testing.T) {
	dir, run := ingestDir(t)
	testRecord{ID: "0001", Project: "clasm", Trigger: "weird"}.write(t, dir) // vocabulary warning
	code, out, errOut := run(false)
	if code != 0 {
		t.Errorf("exit %d, want 0 for a warning; stderr %q stdout %q", code, errOut, out)
	}
}

func TestCmdIngest_JSONPrintsTheSummaryAndTheClass(t *testing.T) {
	dir, run := ingestDir(t)
	testRecord{ID: "0001", Project: "clasm"}.write(t, dir)
	writeRaw(t, dir, "0002-bad.md", badRecord)
	code, out, errOut := run(true)
	if code != 65 {
		t.Errorf("exit %d, want 65", code)
	}
	var sum struct{ Added, Failed int }
	// stdout is a stream: the summary, then the error object (DR-0011).
	dec := json.NewDecoder(strings.NewReader(out))
	if err := dec.Decode(&sum); err != nil || sum.Added != 1 || sum.Failed != 1 {
		t.Errorf("stdout = %q (%v), want the summary with added 1, failed 1", out, err)
	}
	var env struct {
		Class string
		Code  int
	}
	if err := dec.Decode(&env); err != nil || env.Class != "data" || env.Code != 65 {
		t.Errorf("stdout after the summary: %v, want a data envelope", err)
	}
	if !strings.HasPrefix(errOut, "kb: ") {
		t.Errorf("stderr = %q, want the plain kb: line", errOut)
	}
}

func TestCmdIngest_DryRunReportsFailuresToo(t *testing.T) {
	dir, run := ingestDir(t)
	writeRaw(t, dir, "0002-bad.md", badRecord)
	if code, _, _ := run(false, "--dry-run"); code != 65 {
		t.Errorf("--dry-run exit %d, want 65: a failure it would hit is still a failure", code)
	}
}

// An identity collision, two files claiming one record id under different uuids,
// is wrong content: 65.
func TestCmdIngest_IdentityCollisionExits65(t *testing.T) {
	dir, run := ingestDir(t)
	writeRaw(t, dir, "0001-a.md", workspaceRecord("0001", "First", "11111111-1111-7111-8111-111111111111"))
	writeRaw(t, dir, "0001-b.md", workspaceRecord("0001", "Second", "22222222-2222-7222-8222-222222222222"))
	code, out, _ := run(false)
	if code != 65 {
		t.Errorf("exit %d, want 65; stdout %q", code, out)
	}
	if !strings.Contains(out, "1 failed") {
		t.Errorf("stdout %q should count one failure", out)
	}
}

// The class is the first failure's, in path order: an unreadable 0001 (permission,
// 77) comes before a malformed 0002 (data, 65), so the exit is 77, and both are
// still reported.
func TestCmdIngest_ExitsWithTheFirstFailuresClassInPathOrder(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("running as root: permissions are not enforced")
	}
	dir, run := ingestDir(t)
	locked := writeRaw(t, dir, "0001-locked.md", "x")
	if err := os.Chmod(locked, 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(locked, 0o644) })
	writeRaw(t, dir, "0002-bad.md", badRecord)
	testRecord{ID: "0003", Project: "clasm"}.write(t, dir)

	code, out, _ := run(false)
	if code != 77 {
		t.Errorf("exit %d, want 77: the first failure in path order is the unreadable file", code)
	}
	if !strings.Contains(out, "2 failed") || !strings.Contains(out, "1 added") {
		t.Errorf("stdout %q should report 1 added, 2 failed", out)
	}
}

// The merge identity collision is wrong content too (65), and nothing is written.
func TestMerge_CollisionIsExit65(t *testing.T) {
	dir := t.TempDir()
	aPath := filepath.Join(dir, "a.db")
	buildTestDB(t, aPath, func(kb *knowledge.KnowledgeBase) { kb.AddProject("shared-name", "a") })
	bPath := filepath.Join(dir, "b.db")
	buildTestDB(t, bPath, func(kb *knowledge.KnowledgeBase) { kb.AddProject("shared-name", "b") })
	var out bytes.Buffer
	err := cmdMerge(nil, nil, false, []string{"-a", aPath, "-b", bPath, "-out", filepath.Join(dir, "m.db")}, &out)
	if err == nil {
		t.Fatal("want a collision error")
	}
	if got := exitCodeFor(err); got != classData {
		t.Errorf("class = %v, want data (65)", got)
	}
}

// Ingesting records under the wrong workspace name (`--root` naming another
// directory) finds no record by identity, tries to insert each, and every insert
// hits UNIQUE constraint failed: records.uuid. That is data that conflicts with
// what is stored, not an I/O failure: 65, and the failures are counted (DR-0049).
func TestCmdIngest_WrongRootHitsUniqueConstraintsAndExits65(t *testing.T) {
	dir, run := ingestDir(t)
	// Workspace-tier records carrying their uuids, as real record files do.
	writeRaw(t, dir, "0001-a.md", workspaceRecord("0001", "First", "11111111-1111-7111-8111-111111111111"))
	writeRaw(t, dir, "0002-b.md", workspaceRecord("0002", "Second", "22222222-2222-7222-8222-222222222222"))
	if code, out, errOut := run(false); code != 0 {
		t.Fatalf("first ingest: exit %d, stdout %q stderr %q", code, out, errOut)
	}
	other := filepath.Join(filepath.Dir(dir), "..", "otherworkspace")
	if err := os.MkdirAll(other, 0o755); err != nil {
		t.Fatal(err)
	}
	// The same files, reached as another workspace's agents tree.
	if err := os.Symlink(filepath.Dir(filepath.Dir(filepath.Dir(dir))), filepath.Join(other, "agents")); err != nil {
		t.Fatal(err)
	}
	code, out, errOut := run(false, "--root", other)
	if code != 65 {
		t.Errorf("exit %d, want 65 (data conflict); stdout %q stderr %q", code, out, errOut)
	}
	// A record that could not be inserted was not added: it is counted once, as a
	// failure. It used to be counted as added and failed ("2 added ... 2 failed").
	if !strings.HasPrefix(out, "0 added, 0 updated, 0 skipped, 2 failed") || !strings.Contains(out, "UNIQUE") {
		t.Errorf("stdout %q should say 0 added and 2 failed, and show the constraint", out)
	}
}

// A bulk command under --json writes one error object per failed item, after
// the summary (workspace DR-0011), not one object for the whole run.
func TestCmdIngest_JSONWritesOneErrorObjectPerFailedRecord(t *testing.T) {
	dir, run := ingestDir(t)
	testRecord{ID: "0001", Project: "clasm"}.write(t, dir)
	writeRaw(t, dir, "0002-bad.md", badRecord)
	writeRaw(t, dir, "0003-none.md", "no frontmatter at all\n")
	code, out, errOut := run(true)
	if code != 65 {
		t.Fatalf("exit %d, want 65; stderr %q", code, errOut)
	}
	items := decodeStream(t, out)
	if len(items) != 3 {
		t.Fatalf("stdout holds %d values, want the summary and two error objects:\n%s", len(items), out)
	}
	for i, want := range []string{"0002-bad.md", "0003-none.md"} {
		env := items[i+1]
		if env["class"] != "data" || env["code"] != float64(65) {
			t.Errorf("object %d = %v, want class data, code 65", i+1, env)
		}
		if msg, _ := env["error"].(string); !strings.Contains(msg, want) {
			t.Errorf("object %d error %q should name %s", i+1, msg, want)
		}
	}
	if n := strings.Count(errOut, "\n"); n != 1 {
		t.Errorf("stderr has %d lines, want the one count line: %q", n, errOut)
	}
}

// decodeStream reads every JSON value in s.
func decodeStream(t *testing.T, s string) []map[string]any {
	t.Helper()
	var all []map[string]any
	dec := json.NewDecoder(strings.NewReader(s))
	for dec.More() {
		var m map[string]any
		if err := dec.Decode(&m); err != nil {
			t.Fatalf("stdout is not a stream of JSON objects: %v\n%s", err, s)
		}
		all = append(all, m)
	}
	return all
}
