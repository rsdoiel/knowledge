package cli

import (
	"io"
	"os"
	"path/filepath"

	knowledge "github.com/rsdoiel/knowledge"
)

// ingestCmd is kb ingest for the tests that read one directory of records: an
// argument that is a directory goes to ingestRecords, as the interface does, and
// anything else to the command. "workspace" and a project's name are the command's.
func ingestCmd(kb *knowledge.KnowledgeBase, dl *DebugLog, jsonOut bool, args []string, out io.Writer) error {
	path, root, dryRun, err := parseIngestFlags(args)
	if err != nil {
		return cmdIngest(kb, dl, jsonOut, args, out)
	}
	if fi, serr := os.Stat(path); serr != nil || !fi.IsDir() {
		return cmdIngest(kb, dl, jsonOut, args, out)
	}
	if root == "" {
		root = defaultIngestRoot(kb.Path())
	}
	if _, nerr := resolveIngestName(root, path); nerr == nil {
		return cmdIngest(kb, dl, jsonOut, args, out)
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	return ingestRecords(kb, jsonOut, root, abs, dryRun, out)
}
