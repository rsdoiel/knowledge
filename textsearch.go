package knowledge

import (
	"database/sql"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// The text search scope: every Markdown
// and Fountain file under agents/ but agents/tmp, one row per section, in its own FTS5 table so that no
// other search, and no other hit's ranking, changes. Both tables are derived
// from the files: they are not exported or merged, and the next ingest builds
// them.

// textSchema is the section index and the list of files it was built from.
// porter stems the words; unicode61 splits them.
const textSchema = `
CREATE TABLE IF NOT EXISTS text_files (
    path     TEXT PRIMARY KEY,
    checksum TEXT NOT NULL,
    read_at  DATETIME DEFAULT CURRENT_TIMESTAMP
);
CREATE VIRTUAL TABLE IF NOT EXISTS kb_text_fts USING fts5(
    heading,
    body,
    path UNINDEXED,
    tokenize = 'porter unicode61'
);
`

// textKind is the search kind, and the source type, of a section hit. It is not
// one of the kinds a search covers when none is named.
const textKind = "text"

// textExcerptRunes is the longest excerpt a text hit carries.
const textExcerptRunes = 300

/** TextIngestResult counts what IngestText did, by file.
 *
 * Fields:
 *   Added, Updated, Skipped, Removed (int) — files indexed for the first time,
 *     indexed again after a change, unchanged, and dropped because they are gone.
 *   Failed   (int)      — files that could not be read as text.
 *   Warnings ([]string) — why each failed file was left out.
 *
 * Example:
 *   fmt.Println(res.Added, "files indexed")
 */
type TextIngestResult struct {
	Added    int      `json:"added"`
	Updated  int      `json:"updated"`
	Skipped  int      `json:"skipped"`
	Removed  int      `json:"removed"`
	Failed   int      `json:"failed"`
	Warnings []string `json:"warnings,omitempty"`
}

/** IngestText indexes the Markdown (.md, .markdown) and Fountain (.spmd,
 * .fountain) files under dir for the text search scope. Dot files, dot
 * directories, symbolic links and root/agents/tmp, a scratch area, are not read. A
 * file whose checksum has not changed is skipped, and the rows of a file under
 * dir that is no longer there are removed. A file that cannot be read as UTF-8
 * text is reported and does not stop the rest.
 *
 * Parameters:
 *   root (string) — the workspace root; paths are stored relative to it.
 *   dir  (string) — the directory to read, under root.
 *   dryRun (bool) — count what would change and write nothing.
 *
 * Returns:
 *   TextIngestResult — the counts.
 *   error — when FTS5 is missing, dir is not under root, or the database or the
 *     walk fails.
 *
 * Example:
 *   res, err := kb.IngestText(root, filepath.Join(root, "agents"), false)
 */
func (kb *KnowledgeBase) IngestText(root, dir string, dryRun bool) (TextIngestResult, error) {
	var res TextIngestResult
	if !kb.ftsAvailable {
		return res, fmt.Errorf("knowledge: text index: full-text search is not available")
	}
	prefix, ok := relativeUnder(root, dir)
	if !ok {
		return res, invalidf("knowledge: text index: %s is not under %s", dir, root)
	}
	prefix = filepath.ToSlash(prefix)
	known, err := kb.textChecksums(prefix)
	if err != nil {
		return res, err
	}

	seen := map[string]bool{}
	scratch := filepath.Join(root, "agents", "tmp")
	err = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if p != dir && strings.HasPrefix(d.Name(), ".") {
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if d.IsDir() && p == scratch {
			return fs.SkipDir
		}
		// WalkDir does not follow links, so a link is neither regular nor a
		// directory and stops here.
		format := detectFormat(p)
		if !d.Type().IsRegular() || (format != "markdown" && format != "fountain") {
			return nil
		}
		rel, ok := relativeUnder(root, p)
		if !ok {
			return nil
		}
		rel = filepath.ToSlash(rel)
		data, err := os.ReadFile(p)
		if err == nil && !utf8.Valid(data) {
			err = fmt.Errorf("not UTF-8 text")
		}
		var sections []textSection
		switch {
		case err != nil:
		case format == "fountain":
			sections, err = splitFountainSections(data)
		default:
			sections = splitTextSections(string(data))
		}
		if err != nil {
			// Its old rows go: they are no longer what the file says.
			res.Failed++
			res.Warnings = append(res.Warnings, fmt.Sprintf("%s: %v", rel, err))
			return nil
		}
		seen[rel] = true
		sum := checksum(data)
		old, had := known[rel]
		switch {
		case had && old == sum:
			res.Skipped++
			return nil
		case had:
			res.Updated++
		default:
			res.Added++
		}
		if dryRun {
			return nil
		}
		return kb.writeTextFile(rel, sum, sections)
	})
	if err != nil {
		return res, fmt.Errorf("knowledge: text index %s: %w", dir, err)
	}

	for path := range known {
		if seen[path] {
			continue
		}
		res.Removed++
		if !dryRun {
			if err := kb.writeTextFile(path, "", nil); err != nil {
				return res, err
			}
		}
	}
	return res, nil
}

// textChecksums returns the indexed files under prefix and their checksums.
func (kb *KnowledgeBase) textChecksums(prefix string) (map[string]string, error) {
	rows, err := kb.db.Query(`SELECT path, checksum FROM text_files`)
	if err != nil {
		return nil, fmt.Errorf("knowledge: text index: %w", err)
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var path, sum string
		if err := rows.Scan(&path, &sum); err != nil {
			return nil, fmt.Errorf("knowledge: text index: %w", err)
		}
		if prefix == "." || strings.HasPrefix(path, prefix+"/") {
			out[path] = sum
		}
	}
	return out, rows.Err()
}

// writeTextFile replaces one file's rows. An empty checksum removes the file.
func (kb *KnowledgeBase) writeTextFile(path, sum string, sections []textSection) error {
	tx, err := kb.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	exec := func(q string, args ...any) {
		if err == nil {
			_, err = tx.Exec(q, args...)
		}
	}
	exec(`DELETE FROM kb_text_fts WHERE path = ?`, path)
	exec(`DELETE FROM text_files WHERE path = ?`, path)
	if sum != "" {
		exec(`INSERT INTO text_files (path, checksum) VALUES (?, ?)`, path, sum)
		for _, s := range sections {
			exec(`INSERT INTO kb_text_fts (heading, body, path) VALUES (?, ?, ?)`, s.Heading, s.Body, path)
		}
	}
	if err != nil {
		return fmt.Errorf("knowledge: text index %s: %w", path, err)
	}
	return tx.Commit()
}

// textSection is one indexed part of a file.
type textSection struct{ Heading, Body string }

var (
	textHeading = regexp.MustCompile(`^ {0,3}#{1,6}[ \t]+(.*?)(?:[ \t]+#+)?[ \t]*$`)
	textFence   = regexp.MustCompile("^ {0,3}(```|~~~)")
	// textLabel is a bold label opening a paragraph: **Decision.**, **Why:** or
	// **Context**. -- the closing punctuation tells it from mere emphasis.
	textLabel = regexp.MustCompile(`^\*\*([^*]+?)(?:[.:]\*\*|\*\*[.:])(?:[ \t]+|$)`)
)

// splitTextSections cuts a Markdown file at its headings and at bold paragraph
// labels, ignoring both inside fenced code. The text before the first of them is
// a section headed by the front matter's title, which holds the description too.
// A section with neither heading nor body is left out.
func splitTextSections(content string) []textSection {
	content = strings.ReplaceAll(content, "\r\n", "\n")
	title, description, body := textFrontMatter(content)

	var out []textSection
	heading := title
	var lines []string
	if description != "" {
		lines = append(lines, description, "")
	}
	flush := func() {
		text := strings.TrimSpace(strings.Join(lines, "\n"))
		if heading != "" || text != "" {
			out = append(out, textSection{Heading: heading, Body: text})
		}
		lines = nil
	}
	fence, paragraphStart := "", true
	for _, line := range strings.Split(body, "\n") {
		if m := textFence.FindStringSubmatch(line); m != nil {
			switch fence {
			case "":
				fence = m[1]
			case m[1]:
				fence = ""
			}
		}
		if fence == "" {
			if m := textHeading.FindStringSubmatch(line); m != nil {
				flush()
				heading, paragraphStart = m[1], true
				continue
			}
			if m := textLabel.FindStringSubmatch(line); m != nil && paragraphStart {
				flush()
				heading = m[1]
				line = line[len(m[0]):]
			}
		}
		lines = append(lines, line)
		paragraphStart = strings.TrimSpace(line) == ""
	}
	flush()
	return out
}

// splitFountainSections cuts a Fountain file at its scene headings, with the
// same parser document ingest uses, so notes and boneyards are left out. The
// title page's title heads the text before the first scene.
func splitFountainSections(data []byte) ([]textSection, error) {
	sections, titlePage, err := segmentFountain(data)
	if err != nil {
		return nil, err
	}
	title := titlePage["Title"]
	var out []textSection
	if title != "" && (len(sections) == 0 || sections[0].Heading != "") {
		out = append(out, textSection{Heading: title})
	}
	for _, s := range sections {
		heading := s.Heading
		if heading == "" {
			heading = title
		}
		if heading != "" || s.Body != "" {
			out = append(out, textSection{Heading: heading, Body: s.Body})
		}
	}
	return out, nil
}

// textFrontMatter splits off a leading YAML block and returns its title and
// description lines. Only those two single-line values are wanted, so it does
// not parse the YAML.
func textFrontMatter(content string) (title, description, body string) {
	if !strings.HasPrefix(content, "---\n") {
		return "", "", content
	}
	end := strings.Index(content[4:], "\n---")
	if end < 0 {
		return "", "", content
	}
	for _, line := range strings.Split(content[4:4+end], "\n") {
		if v, ok := strings.CutPrefix(line, "title:"); ok {
			title = strings.Trim(strings.TrimSpace(v), `"'`)
		}
		if v, ok := strings.CutPrefix(line, "description:"); ok {
			description = strings.Trim(strings.TrimSpace(v), `"'`)
		}
	}
	rest := content[4+end+4:]
	if i := strings.Index(rest, "\n"); i >= 0 {
		rest = rest[i+1:]
	} else {
		rest = ""
	}
	return title, description, rest
}

// ftsSyntax marks a query as written in FTS5 syntax: a phrase, an operator, a
// prefix or a column filter.
var ftsSyntax = regexp.MustCompile(`"|\b(AND|OR|NOT)\b|\bNEAR\(|[\pL\pN]\*|\b(heading|body):`)

// questionWords are the words a question is asked with and that say nothing about
// its subject, beside suggestStopwords (which leaves out words under three
// letters, as CandidateTerms drops those itself).
var questionWords = map[string]bool{}

func init() {
	for _, w := range strings.Fields(`a an am as at be by do he if in is it me my no
		of on or so to up us we i can get got let make made use used one's`) {
		questionWords[w] = true
	}
}

// plainTextQuery matches any of a question's content words. A question made of
// nothing but function words, or of no words, gives "".
func plainTextQuery(term string) string {
	words := strings.FieldsFunc(term, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsNumber(r) })
	seen := map[string]bool{}
	var quoted []string
	for _, w := range words {
		l := strings.ToLower(w)
		if seen[l] || suggestStopwords[l] || questionWords[l] {
			continue
		}
		seen[l] = true
		quoted = append(quoted, `"`+w+`"`)
	}
	return strings.Join(quoted, " OR ")
}

// searchText is SearchScoped for the text kind.
func (kb *KnowledgeBase) searchText(term string, scope SearchScope) (*ScopedSearchResult, error) {
	f, err := kb.scopeFilter(SearchScope{Project: scope.Project, Workspace: scope.Workspace,
		Kinds: []string{"records"}, Limit: scope.Limit})
	if err != nil {
		return nil, err
	}
	// A file's scope is its place: agents/projects/NAME/ is the project's, and
	// everything else under the root is the workspace tier's.
	var where string
	var args []any
	switch {
	case scope.Project != "":
		p := "agents/projects/" + scope.Project + "/"
		where = ` AND substr(kb_text_fts.path, 1, length(?)) = ?`
		args = []any{p, p}
	case scope.Workspace:
		where = ` AND kb_text_fts.path NOT LIKE 'agents/projects/%'`
	}

	var out *ScopedSearchResult
	if ftsSyntax.MatchString(term) {
		out, err = kb.runText(term, where, args, f.limit)
	}
	if out == nil {
		q := plainTextQuery(term)
		if q == "" {
			return &ScopedSearchResult{Counts: map[string]int{}}, nil
		}
		out, err = kb.runText(q, where, args, f.limit)
	}
	if err != nil {
		return nil, fmt.Errorf("knowledge: search %q: %w", term, err)
	}
	return out, nil
}

// runText runs one FTS5 query over the sections. It returns a nil result with
// the error when the query does not run.
func (kb *KnowledgeBase) runText(query, where string, args []any, limit int) (*ScopedSearchResult, error) {
	out := &ScopedSearchResult{Counts: map[string]int{}}
	all := append([]any{query}, args...)
	err := kb.db.QueryRow(`SELECT COUNT(*) FROM kb_text_fts WHERE kb_text_fts MATCH ?`+where, all...).Scan(&out.Total)
	if err != nil {
		return nil, err
	}
	if out.Total == 0 {
		return out, nil
	}
	out.Counts[textKind] = out.Total

	rows, err := kb.db.Query(`
		SELECT kb_text_fts.path, kb_text_fts.heading, kb_text_fts.rowid,
		       snippet(kb_text_fts, 1, '', '', '…', 32),
		       t.checksum, t.read_at
		FROM   kb_text_fts
		JOIN   text_files t ON t.path = kb_text_fts.path
		WHERE  kb_text_fts MATCH ?`+where+`
		ORDER  BY bm25(kb_text_fts), kb_text_fts.path, kb_text_fts.rowid
		LIMIT  ?`, append(all, limit)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var path, heading, excerpt, sum string
		var id int64
		var read sql.NullString
		if err := rows.Scan(&path, &heading, &id, &excerpt, &sum, &read); err != nil {
			return nil, err
		}
		excerpt = strings.Join(strings.Fields(excerpt), " ")
		if r := []rune(excerpt); len(r) > textExcerptRunes {
			excerpt = string(r[:textExcerptRunes]) + "…"
		}
		out.Results = append(out.Results, KBSearchResult{
			Kind: textKind, Label: path, SourceType: textKind, SourceID: id, Section: heading,
			Trust: "excerpt", UnreviewedExcerpt: excerpt,
			HitProvenance: HitProvenance{Sources: []SourceRef{}, Material: &MaterialRef{
				Path: path, Checksum: sum, Format: detectFormat(path), IngestedAt: parseTimestamp(read.String),
			}},
		})
	}
	return out, rows.Err()
}

/** TextIndexEmpty reports whether nothing has been indexed for the text scope, so
 * an empty result can say what fills it.
 *
 * Returns:
 *   bool  — true when no file is indexed.
 *   error — on database failure.
 *
 * Example:
 *   if empty, _ := kb.TextIndexEmpty(); empty { fmt.Println("run kb ingest workspace") }
 */
func (kb *KnowledgeBase) TextIndexEmpty() (bool, error) {
	var n int
	err := kb.db.QueryRow(`SELECT EXISTS (SELECT 1 FROM text_files)`).Scan(&n)
	return n == 0, err
}
