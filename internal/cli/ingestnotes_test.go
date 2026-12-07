package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func projectNote(t *testing.T, root, project, name, body string) string {
	t.Helper()
	path := filepath.Join(root, "agents", "projects", project, "notes", name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// A project's name and "workspace" read notes as well as records, as the
// interface does; a directory reads records only.
func TestIngest_ANameReadsTheProjectsNotes(t *testing.T) {
	kb, root := ingestWorkspace(t)
	projectNote(t, root, "alpha", "one.md", "# One\n\nText.\n")
	projectNote(t, root, "gamma", "two.md", "# Two\n\nText.\n") // notes only, not yet a project

	if s := runIngest(t, kb, "agents/projects/alpha"); s.Notes.Added != 0 {
		t.Errorf("a directory read notes: %+v", s.Notes)
	}
	if s := runIngest(t, kb, "alpha", "--dry-run"); s.Notes.Added != 1 {
		t.Errorf("dry run: %+v, want 1 note", s.Notes)
	}
	if s := runIngest(t, kb, "workspace", "--dry-run"); s.Notes.Added != 2 {
		t.Errorf("workspace dry run: %+v, want 2 notes", s.Notes)
	}
	if p, _ := kb.ProjectByName("gamma"); p != nil {
		t.Error("a dry run created a project")
	}
	if s := runIngest(t, kb, "workspace"); s.Notes.Added != 2 {
		t.Errorf("workspace: %+v, want 2 notes added", s.Notes)
	}
	again := runIngest(t, kb, "workspace")
	if again.Notes.Added != 0 || again.Notes.Skipped != 2 {
		t.Errorf("again: %+v, want 2 skipped", again.Notes)
	}
}

// A note whose file is gone is reported and kept; one that cannot be read is a
// failure that does not stop the rest.
func TestIngest_NotesReportMissingAndFailures(t *testing.T) {
	kb, root := ingestWorkspace(t)
	gone := projectNote(t, root, "alpha", "gone.md", "# Gone\n\nText.\n")
	runIngest(t, kb, "alpha")
	os.Remove(gone)
	s := runIngest(t, kb, "alpha")
	if !strings.Contains(strings.Join(s.Missing, "\n"), "gone.md") {
		t.Errorf("missing = %v", s.Missing)
	}
	projectNote(t, root, "alpha", "good.md", "# Good\n\nText.\n")
	bad := projectNote(t, root, "alpha", "bad.md", "# Bad\n")
	if err := os.Chmod(bad, 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(bad, 0o644) })
	if os.Getuid() == 0 {
		t.Skip("running as root: permissions are not enforced")
	}
	var out bytes.Buffer
	err := cmdIngest(kb, nil, false, []string{"alpha"}, &out)
	if exitCodeFor(err) != classNoPermission {
		t.Errorf("err %v, want no_permission", err)
	}
	if !strings.Contains(out.String(), "notes: 1 added, 0 updated, 0 skipped, 1 failed") {
		t.Errorf("out:\n%s", out.String())
	}
}
