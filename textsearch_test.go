package knowledge

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeTree writes a file under root, creating its directories.
func writeTree(t *testing.T, root, rel, content string) string {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func ingestTextAll(t *testing.T, kb *KnowledgeBase, root string) TextIngestResult {
	t.Helper()
	res, err := kb.IngestText(root, filepath.Join(root, "agents"), false)
	if err != nil {
		t.Fatalf("IngestText: %v", err)
	}
	return res
}

func searchText(t *testing.T, kb *KnowledgeBase, term string, scope SearchScope) []KBSearchResult {
	t.Helper()
	scope.Kinds = []string{"text"}
	r, err := kb.SearchScoped(term, scope)
	if err != nil {
		t.Fatalf("SearchScoped %q: %v", term, err)
	}
	return r.Results
}

func hitPaths(rs []KBSearchResult) string {
	var s []string
	for _, r := range rs {
		s = append(s, r.Label+"#"+r.Section)
	}
	return strings.Join(s, " ")
}

const handOff = `---
title: "Hand-off: the zebra enclosure"
---

Opening words about giraffes.

## Current State

The pipeline was drenching the sandbox.

**Decision.** We keep the walrus adapter.

` + "```" + `
# not a heading
` + "```" + `

**Not** a label, only emphasis about pelicans.

### Next

Ship it.
`

func TestSplitTextSections(t *testing.T) {
	var got []string
	for _, s := range splitTextSections(handOff) {
		got = append(got, s.Heading)
	}
	want := "Hand-off: the zebra enclosure|Current State|Decision|Next"
	if strings.Join(got, "|") != want {
		t.Errorf("headings = %q, want %q", strings.Join(got, "|"), want)
	}
}

func TestSplitTextSections_LabelForms(t *testing.T) {
	var got []string
	for _, s := range splitTextSections("**Context**. a\n\n**Rationale:** b\n\n**Consequences.**\n\nc\n") {
		got = append(got, s.Heading+"="+s.Body)
	}
	want := "Context=a|Rationale=b|Consequences=c"
	if strings.Join(got, "|") != want {
		t.Errorf("sections = %q, want %q", strings.Join(got, "|"), want)
	}
}

// Every Markdown file under agents/ is found, ingested as a document or not, and
// a hit names the file and the section and says it is unreviewed.
func TestTextSearch_FindsAFileThatWasNeverIngested(t *testing.T) {
	kb, root := openTestKB(t), t.TempDir()
	writeTree(t, root, "agents/projects/alpha/hand-off/one.md", handOff)
	writeTree(t, root, "agents/tmp/scratch.md", "walrus\n")
	writeTree(t, root, "agents/.hidden/x.md", "walrus\n")
	writeTree(t, root, "agents/projects/alpha/.draft.md", "walrus\n")
	writeTree(t, root, "outside.md", "walrus\n")
	if err := os.Symlink(filepath.Join(root, "outside.md"), filepath.Join(root, "agents", "link.md")); err != nil {
		t.Fatal(err)
	}
	if r := ingestTextAll(t, kb, root); r.Added != 1 {
		t.Fatalf("ingest = %+v, want 1 added", r)
	}
	rs := searchText(t, kb, "walrus", SearchScope{})
	if got := hitPaths(rs); got != "agents/projects/alpha/hand-off/one.md#Decision" {
		t.Fatalf("hits = %q", got)
	}
	h := rs[0]
	if h.SourceType != "text" || h.Trust != "excerpt" || !strings.Contains(h.UnreviewedExcerpt, "walrus") {
		t.Errorf("hit = %+v", h)
	}
	// The fields an older consumer reads stay empty.
	if h.Snippet != "" || h.Passage != "" {
		t.Errorf("unreviewed text in Snippet %q or Passage %q", h.Snippet, h.Passage)
	}
	if h.Material == nil || h.Material.Path != h.Label || h.Material.Checksum == "" {
		t.Errorf("material = %+v", h.Material)
	}
}

// The table is stemmed, and a plain question matches any of its content words.
func TestTextSearch_PlainQuestionAndStemming(t *testing.T) {
	kb, root := openTestKB(t), t.TempDir()
	writeTree(t, root, "agents/a.md", "# A\n\nThe pipeline was drenching the sandbox.\n")
	writeTree(t, root, "agents/b.md", "# B\n\nWalrus adapters.\n")
	writeTree(t, root, "agents/c.md", "# C\n\nWhy did we do the thing that we did?\n")
	ingestTextAll(t, kb, root)

	rs := searchText(t, kb, "why did we drench a walrus?", SearchScope{})
	got := hitPaths(rs)
	if len(rs) != 2 || !strings.Contains(got, "a.md") || !strings.Contains(got, "b.md") {
		t.Errorf("plain question hits = %q, want a.md and b.md only", got)
	}
}

// A query written in FTS5 syntax is run as written; one that does not parse is
// read as plain words.
func TestTextSearch_FTSSyntax(t *testing.T) {
	kb, root := openTestKB(t), t.TempDir()
	writeTree(t, root, "agents/a.md", "walrus sandbox\n")
	writeTree(t, root, "agents/b.md", "walrus adapter\n")
	ingestTextAll(t, kb, root)

	for term, want := range map[string]int{
		"walrus AND sandbox": 1,
		"walrus NOT sandbox": 1,
		`"walrus adapter"`:   1,
		"sand*":              1,
		"walrus sandbox":     2, // plain: any word
		`walrus "adapter`:    2, // bad syntax: plain words
		"the and of":         0,
		"?!":                 0,
	} {
		if n := len(searchText(t, kb, term, SearchScope{})); n != want {
			t.Errorf("%q: %d hits, want %d", term, n, want)
		}
	}
}

func TestTextIngest_SkipsUpdatesRemoves(t *testing.T) {
	kb, root := openTestKB(t), t.TempDir()
	a := writeTree(t, root, "agents/projects/alpha/a.md", "walrus\n")
	writeTree(t, root, "agents/projects/beta/b.md", "walrus\n")
	if r := ingestTextAll(t, kb, root); r.Added != 2 {
		t.Fatalf("first = %+v", r)
	}
	if r := ingestTextAll(t, kb, root); r.Skipped != 2 || r.Added+r.Updated+r.Removed != 0 {
		t.Fatalf("unchanged = %+v", r)
	}
	writeTree(t, root, "agents/projects/alpha/a.md", "pelican\n")

	dry, err := kb.IngestText(root, filepath.Join(root, "agents"), true)
	if err != nil || dry.Updated != 1 {
		t.Fatalf("dry run = %+v, %v", dry, err)
	}
	if n := len(searchText(t, kb, "pelican", SearchScope{})); n != 0 {
		t.Errorf("a dry run wrote %d rows", n)
	}

	if r := ingestTextAll(t, kb, root); r.Updated != 1 || r.Skipped != 1 {
		t.Fatalf("changed = %+v", r)
	}
	if n := len(searchText(t, kb, "walrus", SearchScope{})); n != 1 {
		t.Errorf("walrus: %d hits after the change, want 1", n)
	}

	// An ingest of one directory removes nothing outside it.
	if err := os.Remove(a); err != nil {
		t.Fatal(err)
	}
	r, err := kb.IngestText(root, filepath.Join(root, "agents", "projects", "beta"), false)
	if err != nil || r.Removed != 0 {
		t.Fatalf("beta = %+v, %v", r, err)
	}
	if r := ingestTextAll(t, kb, root); r.Removed != 1 {
		t.Fatalf("delete = %+v", r)
	}
	if n := len(searchText(t, kb, "pelican", SearchScope{})); n != 0 {
		t.Errorf("a deleted file is still found")
	}
}

// Only the text scope reads the table.
func TestTextSearch_OnlyOnRequestAndScoped(t *testing.T) {
	kb, root := openTestKB(t), t.TempDir()
	if _, err := kb.AddProject("alpha", ""); err != nil {
		t.Fatal(err)
	}
	writeTree(t, root, "agents/projects/alpha/a.md", "walrus\n")
	writeTree(t, root, "agents/w.md", "walrus\n")
	ingestTextAll(t, kb, root)

	if rs, err := kb.Search("walrus"); err != nil || len(rs) != 0 {
		t.Errorf("Search = %v, %v; want nothing", rs, err)
	}
	if r, err := kb.SearchScoped("walrus", SearchScope{}); err != nil || r.Total != 0 {
		t.Errorf("unscoped SearchScoped = %+v, %v; want nothing", r, err)
	}
	if got := hitPaths(searchText(t, kb, "walrus", SearchScope{Project: "alpha"})); got != "agents/projects/alpha/a.md#" {
		t.Errorf("project scope = %q", got)
	}
	if got := hitPaths(searchText(t, kb, "walrus", SearchScope{Workspace: true})); got != "agents/w.md#" {
		t.Errorf("workspace scope = %q", got)
	}
	r, err := kb.SearchScoped("walrus", SearchScope{Kinds: []string{"text"}, Limit: 1})
	if err != nil || r.Total != 2 || len(r.Results) != 1 || r.Counts["text"] != 2 {
		t.Errorf("limit = %+v, %v", r, err)
	}
	_, err = kb.SearchScoped("walrus", SearchScope{Kinds: []string{"text", "records"}})
	if !errors.Is(err, ErrInvalid) {
		t.Errorf("text with another kind: %v, want ErrInvalid", err)
	}
}

// A file that is not text is reported and does not stop the rest.
func TestTextIngest_NotUTF8IsReported(t *testing.T) {
	kb, root := openTestKB(t), t.TempDir()
	writeTree(t, root, "agents/bad.md", "\xff\xfe\x00walrus")
	writeTree(t, root, "agents/good.md", "walrus\n")
	r := ingestTextAll(t, kb, root)
	if r.Added != 1 || r.Failed != 1 || len(r.Warnings) != 1 {
		t.Errorf("ingest = %+v", r)
	}
}

const fountainHandOff = `Title: Harvey Handoff
Author: R. S. Doiel

INT. THE HARBOR - DAY

HARVEY (V.O.)
The walrus adapter was drenching.

[[read: secretnote.go -- ok]]

INT. THE PIER

RSDOIEL
Ship it.
`

// Legacy Fountain files are read too, one section per scene, without notes.
func TestTextSearch_Fountain(t *testing.T) {
	kb, root := openTestKB(t), t.TempDir()
	writeTree(t, root, "agents/projects/alpha/hand-off/one.spmd", fountainHandOff)
	writeTree(t, root, "agents/projects/alpha/hand-off/two.fountain", "INT. ELSEWHERE\n\nA pelican.\n")
	if r := ingestTextAll(t, kb, root); r.Added != 2 || r.Failed != 0 {
		t.Fatalf("ingest = %+v", r)
	}
	if got := hitPaths(searchText(t, kb, "walrus", SearchScope{})); got != "agents/projects/alpha/hand-off/one.spmd#INT. THE HARBOR - DAY" {
		t.Errorf("walrus: %q", got)
	}
	if n := len(searchText(t, kb, "pelican", SearchScope{})); n != 1 {
		t.Errorf("pelican: %d hits", n)
	}
	if n := len(searchText(t, kb, "secretnote", SearchScope{})); n != 0 {
		t.Errorf("a Fountain note was indexed")
	}
	rs := searchText(t, kb, "harvey handoff", SearchScope{})
	if len(rs) == 0 {
		t.Errorf("the title page's title is not found")
	}
}

// agents/tmp is the model's scratch space; a project's own tmp is not.
func TestTextIngest_LeavesOutScratch(t *testing.T) {
	kb, root := openTestKB(t), t.TempDir()
	writeTree(t, root, "agents/tmp/x.md", "walrus\n")
	writeTree(t, root, "agents/projects/alpha/tmp/y.md", "walrus\n")
	if r := ingestTextAll(t, kb, root); r.Added != 1 {
		t.Errorf("ingest = %+v, want only the project's file", r)
	}
}
