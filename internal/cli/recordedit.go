package cli

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	knowledge "github.com/rsdoiel/knowledge"
)

// Editing a record from the TUI. The editor runs on a draft copy; the draft is
// checked, shown as a diff, and only then put in the real file, if the real file is
// still what it was when the editor started. The screens are in tui_edit.go; this
// file holds the parts that need no terminal.

// errEditConflict says the record's file changed while it was being edited, so the
// draft was not applied.
var errEditConflict = errors.New("the file changed while it was being edited")

/** recordEditRefusal says whether a record with this status may be edited from the
 * interface. Only a proposed record may: accepted and superseded records are
 * changed by superseding them, and rejected and cancelled ones are final.
 *
 * Parameters:
 *   status (string) — the record's status
 *
 * Returns:
 *   error — nil for "proposed"; otherwise the reason, naming the status
 *
 * Example:
 *   if err := recordEditRefusal("accepted"); err != nil { fmt.Println(err) }
 */
func recordEditRefusal(status string) error {
	switch status {
	case "proposed":
		return nil
	case "accepted", "superseded":
		return fmt.Errorf("it is %s, so it is not edited; supersede it with a new record instead", status)
	default:
		return fmt.Errorf("it is %s, which is final, so it is not edited", status)
	}
}

/** validateEditedRecord checks a draft of a record's file against the file as it
 * was. The draft must still parse, and the fields that say which record it is and
 * where it stands (id, uuid, project, kind and status) must be unchanged. A status
 * is changed with `kb record set-status`, at a terminal, never by editing it.
 *
 * Parameters:
 *   before ([]byte) — the file as it was
 *   after ([]byte) — the draft
 *   path (string) — the file's path, for messages
 *
 * Returns:
 *   error — nil when the draft may be applied; otherwise what is wrong, naming
 *     the field
 *
 * Example:
 *   if err := validateEditedRecord(raw, draft, rec.Path); err != nil { ... }
 */
func validateEditedRecord(before, after []byte, path string) error {
	was, err := knowledge.ParseRecord(before, path)
	if err != nil {
		return fmt.Errorf("the original does not parse: %w", err)
	}
	now, err := knowledge.ParseRecord(after, path)
	if err != nil {
		return fmt.Errorf("the draft does not parse as a record: %s", trimParseError(err, path))
	}
	for _, f := range []struct{ name, was, now string }{
		{"id", was.Record.RecordID, now.Record.RecordID},
		{"uuid", was.Record.UUID, now.Record.UUID},
		{"project", was.ProjectName, now.ProjectName},
		{"kind", was.Record.Kind, now.Record.Kind},
		{"status", was.Record.Status, now.Record.Status},
	} {
		if f.was != f.now {
			return fmt.Errorf("%s was %q and is now %q; it cannot be changed here", f.name, f.was, f.now)
		}
	}
	return nil
}

// trimParseError drops the path the library puts at the front of its messages.
func trimParseError(err error, path string) string {
	s := err.Error()
	s = strings.TrimPrefix(s, "knowledge: ")
	s = strings.TrimPrefix(s, path+": ")
	return s
}

/** sumBytes returns the SHA-256 of b as hex: the checksum taken before the editor
 * starts and compared before the draft is applied.
 *
 * Parameters:
 *   b ([]byte) — the bytes
 *
 * Returns:
 *   string — the hex digest
 *
 * Example:
 *   sum := sumBytes(raw)
 */
func sumBytes(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

/** applyRecordEdit puts a checked draft in a record's file. When the file still has
 * the checksum it had before the editor started, the draft replaces it (written to
 * a temporary file beside it and renamed, so a crash leaves one whole file) and the
 * directory is ingested again, as `kb ingest` of it would. When the file changed
 * meanwhile, nothing is overwritten: the draft is written beside it as NAME.edited,
 * which ingest never reads, and the error wraps errEditConflict.
 *
 * Parameters:
 *   kb (*knowledge.KnowledgeBase) — the open database
 *   rec (*knowledge.Record) — the stored record being edited
 *   root (string) — the workspace root the record's path is relative to
 *   wantSum (string) — sumBytes of the file as it was when the editor started
 *   draft ([]byte) — the validated draft
 *
 * Returns:
 *   edited (string) — the NAME.edited path on a conflict, else ""
 *   err (error) — nil when applied; errEditConflict (wrapped) on a conflict;
 *     otherwise the failure
 *
 * Example:
 *   edited, err := applyRecordEdit(kb, rec, root, sumBytes(raw), draft)
 */
func applyRecordEdit(kb *knowledge.KnowledgeBase, rec *knowledge.Record, root, wantSum string, draft []byte) (edited string, err error) {
	path, err := resolveWithinRoot(root, rec.Path)
	if err != nil {
		return "", err
	}
	edited, err = replaceFileGuarded(path, wantSum, draft)
	if err != nil {
		return edited, err
	}
	if err := cmdIngest(kb, nil, false, []string{filepath.Dir(path), "--root", root}, io.Discard); err != nil {
		return "", fmt.Errorf("the file was written but ingesting it failed: %w", err)
	}
	return "", nil
}

/** replaceFileGuarded puts a draft in a file if the file still has the checksum it
 * had when the editor started: the draft is written to a temporary file beside it
 * and renamed, so a crash leaves one whole file. When the file changed meanwhile
 * nothing is overwritten: the draft is written beside it as NAME.edited and the
 * error wraps errEditConflict. It writes nothing to the database.
 *
 * Parameters:
 *   path (string) — the file to replace
 *   wantSum (string) — sumBytes of the file as it was when the editor started
 *   draft ([]byte) — the validated draft
 *
 * Returns:
 *   edited (string) — the NAME.edited path on a conflict, else ""
 *   err (error) — nil when replaced; errEditConflict (wrapped) on a conflict
 *
 * Example:
 *   edited, err := replaceFileGuarded(path, sumBytes(raw), draft)
 */
func replaceFileGuarded(path, wantSum string, draft []byte) (edited string, err error) {
	current, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("reading %s: %w", path, err)
	}
	if sumBytes(current) != wantSum {
		edited, werr := saveEdited(path, draft)
		if werr != nil {
			return "", fmt.Errorf("%w, and your version could not be saved: %v", errEditConflict, werr)
		}
		return edited, fmt.Errorf("%w; your version is saved as %s and the file is as it was", errEditConflict, edited)
	}
	mode := os.FileMode(0o644)
	if fi, err := os.Stat(path); err == nil {
		mode = fi.Mode().Perm()
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".kb-edit-*.tmp")
	if err != nil {
		return "", fmt.Errorf("writing beside %s: %w", path, err)
	}
	tmpName := tmp.Name()
	_, werr := tmp.Write(draft)
	if cerr := tmp.Close(); werr == nil {
		werr = cerr
	}
	if werr == nil {
		werr = os.Chmod(tmpName, mode)
	}
	if werr == nil {
		werr = os.Rename(tmpName, path)
	}
	if werr != nil {
		os.Remove(tmpName)
		return "", fmt.Errorf("writing %s: %w", path, werr)
	}
	return "", nil
}

// saveEdited writes a draft beside a file as NAME.edited, or NAME-2.edited and so
// on, without overwriting one that is there. A file that already holds exactly the
// draft is reused. NAME.edited has no .md, so ingest never reads it.
func saveEdited(path string, draft []byte) (string, error) {
	stem := strings.TrimSuffix(path, filepath.Ext(path))
	for n := 1; ; n++ {
		name := stem + ".edited"
		if n > 1 {
			name = fmt.Sprintf("%s-%d.edited", stem, n)
		}
		f, err := os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if errors.Is(err, fs.ErrExist) {
			if have, rerr := os.ReadFile(name); rerr == nil && bytes.Equal(have, draft) {
				return name, nil
			}
			continue
		}
		if err != nil {
			return "", err
		}
		_, werr := f.Write(draft)
		if cerr := f.Close(); werr == nil {
			werr = cerr
		}
		if werr != nil {
			os.Remove(name)
			return "", werr
		}
		return name, nil
	}
}

// diffContext is how many unchanged lines are shown around a change.
const diffContext = 3

// diffCellLimit bounds the line-diff table; a larger pair of files is shown as one
// block removed and one added instead of being compared.
const diffCellLimit = 4_000_000

type diffOp struct {
	kind byte // ' ', '-' or '+'
	text string
}

// splitLines splits text into lines, without the empty last element a trailing
// newline would give.
func splitLines(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(strings.TrimSuffix(s, "\n"), "\n")
}

// diffOps compares two line lists with a longest-common-subsequence table.
func diffOps(a, b []string) []diffOp {
	n, m := len(a), len(b)
	var ops []diffOp
	if n*m > diffCellLimit {
		for _, l := range a {
			ops = append(ops, diffOp{'-', l})
		}
		for _, l := range b {
			ops = append(ops, diffOp{'+', l})
		}
		return ops
	}
	// lcs[i][j] is the length of the common subsequence of a[i:] and b[j:].
	lcs := make([][]int32, n+1)
	for i := range lcs {
		lcs[i] = make([]int32, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			switch {
			case a[i] == b[j]:
				lcs[i][j] = lcs[i+1][j+1] + 1
			case lcs[i+1][j] >= lcs[i][j+1]:
				lcs[i][j] = lcs[i+1][j]
			default:
				lcs[i][j] = lcs[i][j+1]
			}
		}
	}
	i, j := 0, 0
	for i < n && j < m {
		switch {
		case a[i] == b[j]:
			ops = append(ops, diffOp{' ', a[i]})
			i++
			j++
		case lcs[i+1][j] >= lcs[i][j+1]:
			ops = append(ops, diffOp{'-', a[i]})
			i++
		default:
			ops = append(ops, diffOp{'+', b[j]})
			j++
		}
	}
	for ; i < n; i++ {
		ops = append(ops, diffOp{'-', a[i]})
	}
	for ; j < m; j++ {
		ops = append(ops, diffOp{'+', b[j]})
	}
	return ops
}

/** lineDiff compares two texts line by line and returns a unified diff: hunks
 * headed `@@ -a,b +c,d @@`, each line prefixed with a space (unchanged), `-`
 * (removed) or `+` (added), with three unchanged lines around every change. It
 * needs no external program and no dependency.
 *
 * Parameters:
 *   before (string) — the text as it was
 *   after (string) — the text as it is
 *
 * Returns:
 *   []string — the diff's lines; empty when the texts are equal
 *
 * Example:
 *   for _, l := range lineDiff("a\nb\n", "a\nB\n") { fmt.Println(l) }
 */
func lineDiff(before, after string) []string {
	ops := diffOps(splitLines(before), splitLines(after))
	// aNo[i] and bNo[i] are the 1-based line numbers an op starts at in each text.
	aNo, bNo := make([]int, len(ops)+1), make([]int, len(ops)+1)
	a, b := 1, 1
	for i, op := range ops {
		aNo[i], bNo[i] = a, b
		if op.kind != '+' {
			a++
		}
		if op.kind != '-' {
			b++
		}
	}
	aNo[len(ops)], bNo[len(ops)] = a, b

	// Mark every op within diffContext of a change.
	keep := make([]bool, len(ops))
	changed := false
	for i, op := range ops {
		if op.kind == ' ' {
			continue
		}
		changed = true
		for k := i - diffContext; k <= i+diffContext; k++ {
			if k >= 0 && k < len(ops) {
				keep[k] = true
			}
		}
	}
	if !changed {
		return nil
	}
	var out []string
	for i := 0; i < len(ops); {
		if !keep[i] {
			i++
			continue
		}
		start := i
		for i < len(ops) && keep[i] {
			i++
		}
		na, nb := 0, 0
		for _, op := range ops[start:i] {
			if op.kind != '+' {
				na++
			}
			if op.kind != '-' {
				nb++
			}
		}
		out = append(out, fmt.Sprintf("@@ -%d,%d +%d,%d @@", aNo[start], na, bNo[start], nb))
		for _, op := range ops[start:i] {
			out = append(out, string(op.kind)+op.text)
		}
	}
	return out
}
