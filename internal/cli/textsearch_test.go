package cli

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

// kb ingest NAME|workspace fills the text table.
func TestIngest_FillsTheTextTable(t *testing.T) {
	kb, root := ingestWorkspace(t)
	projectNote(t, root, "alpha", "one.md", "# One\n\nA walrus.\n")

	if s := runIngest(t, kb, "workspace", "--dry-run"); s.Text.Added == 0 {
		t.Errorf("dry run: %+v", s.Text)
	}
	var out bytes.Buffer
	if err := cmdSearch(kb, nil, false, []string{"/text", "walrus"}, &out); err == nil {
		t.Fatalf("a dry run made text searchable: %s", out.String())
	}
	if s := runIngest(t, kb, "alpha"); s.Text.Added == 0 {
		t.Errorf("alpha: %+v", s.Text)
	}
}

func TestSearch_TextScope(t *testing.T) {
	kb, root := ingestWorkspace(t)
	projectNote(t, root, "alpha", "one.md", "# One\n\n## Habitat\n\nA walrus on the ice.\n")
	runIngest(t, kb, "workspace")

	var out bytes.Buffer
	if err := cmdSearch(kb, nil, false, []string{"alpha/text", "where", "is", "the", "walrus?"}, &out); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	for _, want := range []string{"agents/projects/alpha/notes/one.md", "Habitat", "[unreviewed excerpt]", "walrus"} {
		if !strings.Contains(got, want) {
			t.Errorf("output lacks %q:\n%s", want, got)
		}
	}

	out.Reset()
	if err := cmdSearch(kb, nil, true, []string{"/text", "walrus"}, &out); err != nil {
		t.Fatal(err)
	}
	var res struct {
		Results []struct {
			Label, Section, Snippet, Passage, Trust string
			Excerpt                                 string `json:"unreviewed_excerpt"`
		} `json:"results"`
	}
	if err := json.Unmarshal(out.Bytes(), &res); err != nil {
		t.Fatalf("%v\n%s", err, out.String())
	}
	if len(res.Results) != 1 || res.Results[0].Trust != "excerpt" || res.Results[0].Excerpt == "" ||
		res.Results[0].Snippet != "" || res.Results[0].Passage != "" || res.Results[0].Section != "Habitat" {
		t.Errorf("results = %+v", res.Results)
	}

	err := cmdSearch(kb, nil, false, []string{"/text", "pelican"}, &out)
	if exitCodeFor(err).Code != 1 {
		t.Errorf("no match: exit %d (%v), want 1", exitCodeFor(err).Code, err)
	}
}

// Before anything is indexed, an empty result says what fills the index.
func TestSearch_TextScopeEmptyIndexSaysHow(t *testing.T) {
	kb, _ := ingestWorkspace(t)
	var out bytes.Buffer
	err := cmdSearch(kb, nil, false, []string{"/text", "walrus"}, &out)
	if err == nil || !strings.Contains(err.Error(), "kb ingest workspace") {
		t.Errorf("err = %v, want it to name kb ingest workspace", err)
	}
}

// A text hit in the interface shows its section and labelled excerpt, and Enter
// reads the file without offering to edit it.
func TestTUI_TextHitShowsExcerptAndOpensTheFile(t *testing.T) {
	m, root, kb := layoutModel(t)
	t.Setenv("PAGER", "")
	projectNote(t, root, "clasm", "one.md", "# One\n\n## Habitat\n\nA walrus on the ice.\n")
	runIngest(t, kb, "workspace")

	m = openLeaf(t, m, "Search", "Text…")
	m, _ = press(t, m, typed("walrus")...)
	m, _ = press(t, m, keyEnter)
	it, ok := m.searchList.SelectedItem().(searchResultItem)
	if !ok {
		t.Fatalf("no result\n%s", m.View().Content)
	}
	for _, want := range []string{"Habitat", "[unreviewed excerpt]", "walrus"} {
		if !strings.Contains(it.Description(), want) {
			t.Errorf("description lacks %q: %q", want, it.Description())
		}
	}
	m, _ = press(t, m, keyEnter)
	if m.state != viewText || !strings.Contains(string(m.reviewRaw), "walrus") {
		t.Fatalf("Enter did not read the file: %s %q\n%s", viewStateNames[m.state], m.notice, m.View().Content)
	}
	if m.reviewNote != nil {
		t.Error("a text hit offers to edit the file as a note")
	}
}

// kb ingest takes "workspace" or a project's name, and nothing else.
func TestIngest_TakesOnlyWorkspaceOrAProject(t *testing.T) {
	kb, root := ingestWorkspace(t)
	projectNote(t, root, "alpha", "one.md", "# One\n\nText.\n")
	t.Chdir(root)
	for arg, code := range map[string]int{
		"agents":                66,
		"agents/projects/alpha": 2,
		"./alpha":               2,
		".":                     2,
		"nosuch":                66,
		"tmp":                   66,
	} {
		var out bytes.Buffer
		err := cmdIngest(kb, nil, false, []string{arg, "--root", root}, &out)
		if err == nil || exitCodeFor(err).Code != code {
			t.Errorf("%q: %v, want exit %d", arg, err, code)
		}
	}
}

// ingest workspace leaves agents/tmp out, records included.
func TestIngest_WorkspaceLeavesOutScratch(t *testing.T) {
	kb, root := ingestWorkspace(t)
	runIngest(t, kb, "workspace")
	before := runIngest(t, kb, "workspace")
	testRecord{ID: "0042", Project: "alpha", Title: "Scratch", Status: "proposed", Trigger: "design"}.write(t, filepath.Join(root, "agents", "tmp", "eval"))
	after := runIngest(t, kb, "workspace")
	if after.Added != 0 || after.Skipped != before.Skipped || after.Text.Added != 0 {
		t.Errorf("after = %+v, before = %+v", after, before)
	}
}
