package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// noteCounts is what an ingest did with note files, which are documents and are
// counted apart from records.
type noteCounts struct {
	Added   int `json:"added"`
	Updated int `json:"updated"`
	Skipped int `json:"skipped"`
	Failed  int `json:"failed"`
}

// noteProjects names the projects whose notes an ingest of arg reads: every
// project for "workspace", otherwise the one named.
func noteProjects(root, arg string) []string {
	projects := filepath.Join(root, "agents", "projects")
	if arg == "workspace" {
		entries, err := os.ReadDir(projects)
		if err != nil {
			return nil
		}
		var names []string
		for _, e := range entries {
			if isDirectory(filepath.Join(projects, e.Name(), "notes")) {
				names = append(names, e.Name())
			}
		}
		return names
	}
	if arg != "." && arg != ".." && !strings.ContainsAny(arg, `/\`) && isDirectory(filepath.Join(projects, arg)) {
		return []string{arg}
	}
	return nil
}

// isDirectory reports whether path is a directory that can be seen.
func isDirectory(path string) bool {
	fi, err := os.Stat(path)
	return err == nil && fi.IsDir()
}

// ingestNotes ingests one project's note files and reports the notes whose files
// are gone. A project that exists only on disk is created when there is a note to
// file under it, never by a dry run.
func (ing *ingester) ingestNotes(project string) {
	fail := func(what string, err error) {
		ing.summary.Notes.Failed++
		ing.summary.Errors = append(ing.summary.Errors, fmt.Sprintf("%s: %v", what, err))
		ing.noteFailure(fmt.Errorf("%s: %w", what, err))
	}
	p, err := ing.kb.ProjectByName(project)
	if err != nil {
		fail(project, err)
		return
	}
	var id int64
	if p != nil {
		id = p.ID
	}
	for _, rel := range noteFiles(ing.root, project) {
		if id == 0 && !ing.dryRun {
			if id, err = ing.kb.AddProject(project, ""); err != nil {
				fail(project, err)
				return
			}
		}
		res, err := ingestDocumentFile(ing.kb, id, ing.root, rel, ing.dryRun)
		if err != nil {
			fail(rel, asContent(err))
			continue
		}
		switch res.Action {
		case "added":
			ing.summary.Notes.Added++
		case "updated":
			ing.summary.Notes.Updated++
		default:
			ing.summary.Notes.Skipped++
		}
		for _, w := range append(append(res.SourceWarnings, res.TagWarnings...), res.StoryWarnings...) {
			ing.summary.Warnings = append(ing.summary.Warnings, rel+": "+w)
		}
		if res.Warning != "" {
			ing.summary.Warnings = append(ing.summary.Warnings, rel+": "+res.Warning)
		}
	}
	if id == 0 {
		return
	}
	docs, err := ing.kb.Documents(id)
	if err != nil {
		fail(project, err)
		return
	}
	prefix := filepath.Join("agents", "projects", project, "notes") + string(filepath.Separator)
	for _, d := range docs {
		if !strings.HasPrefix(d.Path, prefix) {
			continue
		}
		if _, err := os.Stat(filepath.Join(ing.root, d.Path)); err == nil {
			continue
		}
		ing.summary.Missing = append(ing.summary.Missing, fmt.Sprintf(
			"note %s is in the database but has no file at that path; "+
				"if it was deleted, `kb document delete %d` removes the row", d.Path, d.ID))
	}
}

// ingestText fills the text search index for what a name covers. A file that
// cannot be read as text is a warning: the rest of the tree was indexed, and the
// index is a convenience over the files.
func (ing *ingester) ingestText(dir string) {
	res, err := ing.kb.IngestText(ing.root, dir, ing.dryRun)
	ing.summary.Text = res
	ing.summary.Warnings = append(ing.summary.Warnings, res.Warnings...)
	if err != nil {
		ing.summary.Errors = append(ing.summary.Errors, err.Error())
		ing.noteFailure(err)
	}
}
