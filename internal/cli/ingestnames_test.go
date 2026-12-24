package cli

import (
	"bytes"
	"io"
	"path/filepath"
	"strings"
	"testing"

	knowledge "github.com/rsdoiel/knowledge"
)

// ingestWorkspace is a workspace with one workspace record, one record in each of
// two projects, and a source directory of the same name as a project, which is
// the layout that made `kb ingest knowledge` ambiguous. The test runs from root.
func ingestWorkspace(t *testing.T) (*knowledge.KnowledgeBase, string) {
	t.Helper()
	root := t.TempDir()
	testRecord{ID: "0001"}.write(t, filepath.Join(root, "agents", "decisions"))
	testRecord{ID: "0001", Project: "alpha"}.write(t, filepath.Join(root, "agents", "projects", "alpha", "decisions"))
	testRecord{ID: "0001", Project: "beta"}.write(t, filepath.Join(root, "agents", "projects", "beta", "decisions"))
	testRecord{ID: "0009", Project: "alpha"}.write(t, filepath.Join(root, "alpha", "decisions"))
	kb, err := knowledge.Open(filepath.Join(root, "agents", "knowledge.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { kb.Close() })
	t.Chdir(root)
	return kb, root
}

func ingestCode(t *testing.T, kb *knowledge.KnowledgeBase, arg string) (int, string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code := dispatch(verbs, kb, nil, false, []string{"ingest", arg, "--dry-run"}, &out, io.Writer(&errOut))
	return code, out.String() + errOut.String()
}

func TestIngest_AProjectNameOrWorkspaceNamesItsAgentsDirectory(t *testing.T) {
	kb, root := ingestWorkspace(t)
	for arg, added := range map[string]string{"alpha": "1 added", "beta": "1 added", "workspace": "3 added"} {
		code, got := ingestCode(t, kb, arg)
		if code != 0 || !strings.Contains(got, added) {
			t.Errorf("ingest %s: exit %d, want %q in:\n%s", arg, code, added, got)
		}
	}
	// The names work from anywhere in the workspace.
	t.Chdir(filepath.Join(root, "alpha"))
	if code, got := ingestCode(t, kb, "beta"); code != 0 || !strings.Contains(got, "1 added") {
		t.Errorf("ingest beta from a subdirectory: exit %d:\n%s", code, got)
	}
}
