package knowledge

import (
	"path/filepath"
	"slices"
	"testing"
)

// Projects are browsed by name, whatever order they were added in and however
// they are capitalised.
func TestProjects_AreInAlphabeticalOrderIgnoringCase(t *testing.T) {
	kb, err := Open(filepath.Join(t.TempDir(), "k.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer kb.Close()
	for _, n := range []string{"harvey", "CMTools", "antenna", "Zed", "clasm"} {
		if _, err := kb.AddProject(n, ""); err != nil {
			t.Fatal(err)
		}
	}
	ps, err := kb.Projects()
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, p := range ps {
		got = append(got, p.Name)
	}
	want := []string{"antenna", "clasm", "CMTools", "harvey", "Zed"}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
