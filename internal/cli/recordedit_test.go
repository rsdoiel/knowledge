package cli

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	knowledge "github.com/rsdoiel/knowledge"
)

// The logic behind editing a record from the TUI: what may be edited, what a
// draft must keep, the diff shown before it is applied, and the apply with its
// guard against a change made while the editor was open.

// editFixture is a workspace whose record 0001 is proposed and 0002 accepted,
// with the stored record and the bytes of 0001's file.
func editFixture(t *testing.T) (kb *knowledge.KnowledgeBase, root string, rec *knowledge.Record, raw []byte) {
	t.Helper()
	kb, root = fixtureWorkspace(t, "clasm",
		testRecord{ID: "0001", Title: "The proposed one", Status: "proposed"},
		testRecord{ID: "0002", Title: "The accepted one", Status: "accepted"},
	)
	rec, err := resolveRecordForWrite(kb, "clasm/DR-0001", recordFlags{})
	if err != nil {
		t.Fatalf("resolveRecordForWrite: %v", err)
	}
	return kb, root, rec, []byte(readFixture(t, root, "clasm", "0001"))
}

func TestRecordEditRefusal_OnlyAProposedRecordIsEditable(t *testing.T) {
	if err := recordEditRefusal("proposed"); err != nil {
		t.Errorf("proposed: %v", err)
	}
	for _, status := range []string{"accepted", "superseded", "rejected", "cancelled"} {
		err := recordEditRefusal(status)
		if err == nil {
			t.Errorf("%s was allowed", status)
			continue
		}
		if !strings.Contains(err.Error(), status) {
			t.Errorf("%s: the reason should name the status: %v", status, err)
		}
	}
	for _, status := range []string{"accepted", "superseded"} {
		if err := recordEditRefusal(status); err == nil || !strings.Contains(err.Error(), "supersede") {
			t.Errorf("%s: the reason should say to supersede instead: %v", status, err)
		}
	}
}

func TestValidateEditedRecord_AKeptIdentityPasses(t *testing.T) {
	_, _, rec, raw := editFixture(t)
	after := strings.Replace(string(raw), "Fixture record 0001.", "Fixture record 0001, amended.", 1)
	if after == string(raw) {
		t.Fatal("the fixture changed shape: no body line to edit")
	}
	if err := validateEditedRecord(raw, []byte(after), rec.Path); err != nil {
		t.Errorf("a body edit was refused: %v", err)
	}
	// Title and tags are the author's to change; only identity and status are held.
	titled := strings.Replace(string(raw), `title: "The proposed one"`, `title: "A new title"`, 1)
	if err := validateEditedRecord(raw, []byte(titled), rec.Path); err != nil {
		t.Errorf("a title edit was refused: %v", err)
	}
}

func TestValidateEditedRecord_RefusesAChangedIdentityOrStatus(t *testing.T) {
	_, _, rec, raw := editFixture(t)
	for _, c := range []struct{ field, from, to string }{
		{"id", `id: "0001"`, `id: "0009"`},
		{"status", "status: proposed", "status: accepted"},
		{"kind", "kind: decision", "kind: refinement"},
		{"project", "project: clasm", "project: other"},
	} {
		after := strings.Replace(string(raw), c.from, c.to, 1)
		if after == string(raw) {
			t.Fatalf("%s: %q not found in the fixture", c.field, c.from)
		}
		err := validateEditedRecord(raw, []byte(after), rec.Path)
		if err == nil || !strings.Contains(err.Error(), c.field) {
			t.Errorf("%s changed: error = %v, want it to name %q", c.field, err, c.field)
		}
	}
}

func TestValidateEditedRecord_RefusesWhatDoesNotParse(t *testing.T) {
	_, _, rec, raw := editFixture(t)
	for name, after := range map[string]string{
		"no frontmatter":   "just text\n",
		"broken YAML":      strings.Replace(string(raw), "status: proposed", "status: [proposed", 1),
		"unclosed fence":   strings.Replace(string(raw), "\n---\n", "\n", 1),
		"emptied the file": "",
	} {
		if err := validateEditedRecord(raw, []byte(after), rec.Path); err == nil {
			t.Errorf("%s: was accepted", name)
		}
	}
}

func TestLineDiff_NothingToShowWhenEqual(t *testing.T) {
	if got := lineDiff("a\nb\n", "a\nb\n"); len(got) != 0 {
		t.Errorf("equal texts gave %q", got)
	}
}

func TestLineDiff_ShowsChangedLinesWithContext(t *testing.T) {
	before := "one\ntwo\nthree\nfour\nfive\nsix\nseven\neight\nnine\nten\n"
	after := "one\ntwo\nthree\nfour\nFIVE\nsix\nseven\neight\nnine\nten\nextra\n"
	joined := strings.Join(lineDiff(before, after), "\n")
	for _, want := range []string{"@@", "-five", "+FIVE", " four", " six", "+extra"} {
		if !strings.Contains(joined, want) {
			t.Errorf("the diff lacks %q:\n%s", want, joined)
		}
	}
	// Far from any change, a line is not shown.
	if strings.Contains(joined, " one") {
		t.Errorf("a line far from the change was shown:\n%s", joined)
	}
}

func TestLineDiff_AWholeNewFileAndAnEmptiedOne(t *testing.T) {
	if joined := strings.Join(lineDiff("", "a\nb\n"), "\n"); !strings.Contains(joined, "+a") || !strings.Contains(joined, "+b") {
		t.Errorf("added:\n%s", joined)
	}
	if joined := strings.Join(lineDiff("a\nb\n", ""), "\n"); !strings.Contains(joined, "-a") || !strings.Contains(joined, "-b") {
		t.Errorf("removed:\n%s", joined)
	}
}

func TestApplyRecordEdit_ReplacesTheFileAndTheDatabase(t *testing.T) {
	kb, root, rec, raw := editFixture(t)
	draft := []byte(strings.Replace(string(raw), "Fixture record 0001.", "Fixture record 0001, amended.", 1))
	edited, err := applyRecordEdit(kb, rec, root, sumBytes(raw), draft)
	if err != nil || edited != "" {
		t.Fatalf("applyRecordEdit = %q, %v", edited, err)
	}
	if got := readFixture(t, root, "clasm", "0001"); got != string(draft) {
		t.Errorf("the file was not replaced:\n%s", got)
	}
	again, err := resolveRecordForWrite(kb, "clasm/DR-0001", recordFlags{})
	if err != nil || !strings.Contains(again.Body, "amended") {
		t.Errorf("the database still has the old body: %+v, %v", again, err)
	}
	entries, _ := os.ReadDir(filepath.Join(root, "agents", "clasm", "decisions"))
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".") || strings.HasSuffix(e.Name(), ".tmp") {
			t.Errorf("a temporary file was left behind: %s", e.Name())
		}
	}
}

func TestApplyRecordEdit_AChangeMadeMeanwhileIsNotOverwritten(t *testing.T) {
	kb, root, rec, raw := editFixture(t)
	draft := []byte(strings.Replace(string(raw), "Fixture record 0001.", "Fixture record 0001, my edit.", 1))
	// A model amends the real file while the editor is open.
	meanwhile := []byte(strings.Replace(string(raw), "Fixture record 0001.", "Fixture record 0001, a model's edit.", 1))
	path := filepath.Join(root, "agents", "clasm", "decisions", "0001-fixture.md")
	if err := os.WriteFile(path, meanwhile, 0o644); err != nil {
		t.Fatal(err)
	}
	edited, err := applyRecordEdit(kb, rec, root, sumBytes(raw), draft)
	if !errors.Is(err, errEditConflict) {
		t.Fatalf("err = %v, want errEditConflict", err)
	}
	if got, _ := os.ReadFile(path); string(got) != string(meanwhile) {
		t.Errorf("the real file was overwritten:\n%s", got)
	}
	if want := path[:len(path)-len(".md")] + ".edited"; edited != want {
		t.Errorf("edited path = %q, want %q", edited, want)
	}
	if got, _ := os.ReadFile(edited); string(got) != string(draft) {
		t.Errorf("the person's version was not kept:\n%s", got)
	}
	again, _ := resolveRecordForWrite(kb, "clasm/DR-0001", recordFlags{})
	if strings.Contains(again.Body, "my edit") || strings.Contains(again.Body, "a model's edit") {
		t.Errorf("the database changed on a conflict: %q", again.Body)
	}
}

func TestEditedFileIsNotARecordFile(t *testing.T) {
	// A conflict leaves NAME.edited beside the record; ingest must never read it.
	if isRecordFileName("0001-fixture.edited") {
		t.Error("a .edited file would be ingested as a record")
	}
}
