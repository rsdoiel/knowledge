package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// knowledge DR-0103: semantic search is gone. Its options and verbs are ordinary
// unknown ones (exit 2), no help names them, and init ignores nothing for it.

func runRemoved(args ...string) (string, string, int) {
	var o, e bytes.Buffer
	code := mainRun(args, &o, &e)
	return o.String(), e.String(), code
}

func TestSemanticRemoved_OptionsAndVerbsAreUnknown(t *testing.T) {
	noTerminal(t)
	t.Chdir(t.TempDir())
	if _, e, code := runRemoved("init", "."); code != 0 {
		t.Fatalf("init: %d %s", code, e)
	}
	_, unknown, _ := runRemoved("frobnicate")
	for _, verb := range []string{"embed", "model"} {
		_, e, code := runRemoved(verb)
		if want := strings.ReplaceAll(unknown, "frobnicate", verb); code != 2 || e != want {
			t.Errorf("kb %s: exit %d, stderr %q; want 2 and %q", verb, code, e, want)
		}
	}
	for _, args := range [][]string{
		{"search", "-semantic", "x"},
		{"search", "-hybrid", "x"},
		{"search", "-min-score", "0.5", "x"},
		{"search", "workspace/", "-semantic"},
	} {
		_, e, code := runRemoved(args...)
		if code != 2 || strings.Contains(e, "build") {
			t.Errorf("kb %v: exit %d, stderr %q; want an ordinary usage error", args, code, e)
		}
	}
}

func TestSemanticRemoved_HelpDoesNotNameIt(t *testing.T) {
	for _, args := range [][]string{{"help"}, {"help", "search"}, {"help", "init"}, {"help", "topics"}, {"verbs"}} {
		o, _, _ := runRemoved(args...)
		for _, word := range []string{"semantic", "-hybrid", "embed", "vectors.db", "kb-model", "KB_MODEL_DIR"} {
			if strings.Contains(o, word) {
				t.Errorf("kb %v mentions %q", args, word)
			}
		}
	}
}

func TestSemanticRemoved_InitIgnoresNothingForIt(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, e, code := runRemoved("init", dir); code != 0 {
		t.Fatalf("init: %d %s", code, e)
	}
	if b, err := os.ReadFile(filepath.Join(dir, ".gitignore")); err == nil {
		t.Errorf("init wrote .gitignore:\n%s", b)
	}
}
