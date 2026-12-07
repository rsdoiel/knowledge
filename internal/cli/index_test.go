package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// runIndex calls cmdIndex and returns its stdout.
func runIndex(t *testing.T, args ...string) string {
	t.Helper()
	kb, _ := openWorkspaceKB(t)
	var out bytes.Buffer
	if err := cmdIndex(kb, nil, false, args, &out); err != nil {
		t.Fatalf("cmdIndex %v: %v", args, err)
	}
	return out.String()
}

// The byte-identical comparison against the live index.md files lived here.
// It was the phase's acceptance test while ~/WorkLab/decisions_index.ts still
// existed: two independent implementations agreeing on every byte. WorkLab
// DR-0003 retired that tool and it has since been deleted, which left this
// comparing kb's output against files kb itself had generated -- a check on
// whether the corpora had been re-indexed lately, not on kb, failing whenever
// a record was authored in either workspace. TestCmdIndex_MatchesGoldenFixture
// below tests the rendering against a checked-in corpus instead.

// firstDiff returns a short description of where two strings first differ.
func firstDiff(got, want string) string {
	g := strings.Split(got, "\n")
	w := strings.Split(want, "\n")
	for i := 0; i < len(g) && i < len(w); i++ {
		if g[i] != w[i] {
			return "line " + itoa(i+1) + ":\n got: " + g[i] + "\nwant: " + w[i]
		}
	}
	if len(g) != len(w) {
		return "line counts differ: got " + itoa(len(g)) + ", want " + itoa(len(w))
	}
	return "(identical)"
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	return string(b)
}

// corpusDirsCLI returns the live decision directories, skipping when absent.
func corpusDirsCLI(t *testing.T) []string {
	t.Helper()
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skipf("no home directory: %v", err)
	}
	candidates := []string{
		filepath.Join(home, "WorkLab", "clasm", "decisions"),
		filepath.Join(home, "WorkLab", "CMTools", "decisions"),
		filepath.Join(home, "WorkLab", "cold", "decisions"),
		filepath.Join(home, "WorkLab", "agents", "decisions"),
		filepath.Join(home, "Laboratory", "knowledge", "decisions"),
	}
	var out []string
	for _, d := range candidates {
		if fi, err := os.Stat(d); err == nil && fi.IsDir() {
			out = append(out, d)
		}
	}
	if len(out) == 0 {
		t.Skip("no decision-record corpora on this machine")
	}
	return out
}

// The title must start at $7 under awk's default field splitting, on every
// row, including the many whose trigger is empty.
func TestCmdIndex_TitleIsAlwaysField7(t *testing.T) {
	for _, dir := range corpusDirsCLI(t) {
		name := filepath.Base(filepath.Dir(dir))
		for _, line := range strings.Split(runIndex(t, dir, "--stdout"), "\n") {
			if !strings.HasPrefix(line, "DR-") {
				continue
			}
			if len(strings.Fields(line)) < 7 {
				t.Errorf("%s: row has fewer than 7 fields: %q", name, line)
			}
		}
	}
}

func TestCmdIndex_FlagAndPlaceholderColumns(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	dir := filepath.Join(root, "agents", "clasm", "decisions")
	// A wholly superseded record: status says so and the flag fires too.
	testRecord{ID: "0148", Project: "clasm", Status: "superseded",
		SupersededBy: []string{"0149"}, Date: "2026-07-29", Title: "Wholly superseded"}.write(t, dir)
	// A partially superseded record: still accepted, flag is its only signal.
	testRecord{ID: "0160", Project: "clasm", Status: "accepted",
		SupersededBy: []string{"0159"}, Date: "2026-08-18", Title: "Partially superseded"}.write(t, dir)
	// An untouched record with an empty trigger.
	testRecord{ID: "0154", Project: "clasm", Status: "accepted",
		Date: "2026-08-12", Title: "Untouched"}.write(t, dir)

	var out bytes.Buffer
	if err := cmdIndex(kb, nil, false, []string{dir, "--stdout"}, &out); err != nil {
		t.Fatalf("cmdIndex: %v", err)
	}
	rows := map[string]string{}
	for _, line := range strings.Split(out.String(), "\n") {
		if strings.HasPrefix(line, "DR-") {
			rows[strings.Fields(line)[0]] = line
		}
	}

	if f := strings.Fields(rows["DR-0160"]); f[2] != "accepted" || f[5] != "sup" {
		t.Errorf("DR-0160 = %q; want status accepted with the sup flag", rows["DR-0160"])
	}
	if f := strings.Fields(rows["DR-0148"]); f[2] != "superseded" || f[5] != "sup" {
		t.Errorf("DR-0148 = %q; want superseded AND sup", rows["DR-0148"])
	}
	if f := strings.Fields(rows["DR-0154"]); f[4] != "-" || f[5] != "-" {
		t.Errorf("DR-0154 = %q; want - placeholders for empty trigger and flag", rows["DR-0154"])
	}
}

// Newest first, by date then id, both descending — never by id alone.
func TestCmdIndex_SortsNewestFirst(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	dir := filepath.Join(root, "agents", "clasm", "decisions")
	testRecord{ID: "0160", Project: "clasm", Date: "2026-08-18"}.write(t, dir)
	testRecord{ID: "0159", Project: "clasm", Date: "2026-08-19"}.write(t, dir)
	testRecord{ID: "0158", Project: "clasm", Date: "2026-08-19"}.write(t, dir)

	var out bytes.Buffer
	if err := cmdIndex(kb, nil, false, []string{dir, "--stdout"}, &out); err != nil {
		t.Fatalf("cmdIndex: %v", err)
	}
	var ids []string
	for _, line := range strings.Split(out.String(), "\n") {
		if strings.HasPrefix(line, "DR-") {
			ids = append(ids, strings.Fields(line)[0])
		}
	}
	want := []string{"DR-0159", "DR-0158", "DR-0160"}
	if strings.Join(ids, ",") != strings.Join(want, ",") {
		t.Errorf("order = %v, want %v", ids, want)
	}
}

func TestCmdIndex_WritesIndexAndNothingElse(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	dir := filepath.Join(root, "agents", "clasm", "decisions")
	testRecord{ID: "0001", Project: "clasm"}.write(t, dir)

	var out bytes.Buffer
	if err := cmdIndex(kb, nil, false, []string{dir}, &out); err != nil {
		t.Fatalf("cmdIndex: %v", err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	if len(names) != 2 {
		t.Errorf("directory holds %v, want only the record and index.md", names)
	}
	// Workspace DR-0006 removed README.md from the format; it must not reappear.
	for _, n := range names {
		if n == "README.md" {
			t.Error("kb index created a README.md, which the format no longer has")
		}
	}
}

func TestCmdIndex_IsIdempotent(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	dir := filepath.Join(root, "agents", "clasm", "decisions")
	testRecord{ID: "0001", Project: "clasm"}.write(t, dir)
	testRecord{ID: "0002", Project: "clasm", SupersededBy: []string{"0001"}}.write(t, dir)

	var out bytes.Buffer
	if err := cmdIndex(kb, nil, false, []string{dir}, &out); err != nil {
		t.Fatalf("first: %v", err)
	}
	first, _ := os.ReadFile(filepath.Join(dir, "index.md"))
	out.Reset()
	if err := cmdIndex(kb, nil, false, []string{dir}, &out); err != nil {
		t.Fatalf("second: %v", err)
	}
	second, _ := os.ReadFile(filepath.Join(dir, "index.md"))
	if !bytes.Equal(first, second) {
		t.Error("running twice produced a different file")
	}
}

// The attribution line names no tool, so two implementations can produce the
// same bytes without either asserting something false about itself.
func TestCmdIndex_AttributionNamesNoTool(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	dir := filepath.Join(root, "agents", "clasm", "decisions")
	testRecord{ID: "0001", Project: "clasm"}.write(t, dir)

	var out bytes.Buffer
	if err := cmdIndex(kb, nil, false, []string{dir, "--stdout"}, &out); err != nil {
		t.Fatalf("cmdIndex: %v", err)
	}
	got := out.String()
	if !strings.Contains(got, "Generated file. Do not hand-edit.") {
		t.Errorf("output is missing the tool-neutral attribution:\n%s", got)
	}
	for _, tool := range []string{"kb index", "decisions_index"} {
		if strings.Contains(got, tool) {
			t.Errorf("attribution names a tool (%q):\n%s", tool, got)
		}
	}
}

func TestCmdIndex_RequiresAPath(t *testing.T) {
	kb, _ := openWorkspaceKB(t)
	var out bytes.Buffer
	if err := cmdIndex(kb, nil, false, nil, &out); err == nil {
		t.Error("expected an error when PATH is missing")
	}
}

// TODO.md "a mechanism for knowing when index.md needs regenerating": kb
// index --check is the smallest thing that would have caught index.md
// silently drifting from the records it summarises.

func TestCmdIndex_CheckPassesWhenUpToDate(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	dir := filepath.Join(root, "agents", "clasm", "decisions")
	testRecord{ID: "0001", Project: "clasm"}.write(t, dir)

	if err := cmdIndex(kb, nil, false, []string{dir}, &bytes.Buffer{}); err != nil {
		t.Fatalf("generating index: %v", err)
	}

	var out bytes.Buffer
	if err := cmdIndex(kb, nil, false, []string{dir, "--check"}, &out); err != nil {
		t.Errorf("--check on an up-to-date index returned an error: %v", err)
	}
}

func TestCmdIndex_CheckFailsWhenStale(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	dir := filepath.Join(root, "agents", "clasm", "decisions")
	testRecord{ID: "0001", Project: "clasm"}.write(t, dir)
	if err := cmdIndex(kb, nil, false, []string{dir}, &bytes.Buffer{}); err != nil {
		t.Fatalf("generating index: %v", err)
	}

	// A field the index renders changes (status), without regenerating.
	testRecord{ID: "0001", Project: "clasm", Status: "superseded",
		SupersededBy: []string{"0002"}}.write(t, dir)

	var out bytes.Buffer
	err := cmdIndex(kb, nil, false, []string{dir, "--check"}, &out)
	if err == nil {
		t.Fatal("--check on a stale index returned nil, want an error naming the drift")
	}
	if !strings.Contains(err.Error(), "stale") {
		t.Errorf("error = %q, want it to say the index is stale", err.Error())
	}
}

func TestCmdIndex_CheckFailsWhenMissing(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	dir := filepath.Join(root, "agents", "clasm", "decisions")
	testRecord{ID: "0001", Project: "clasm"}.write(t, dir)

	var out bytes.Buffer
	err := cmdIndex(kb, nil, false, []string{dir, "--check"}, &out)
	if err == nil {
		t.Fatal("--check with no index.md on disk returned nil, want an error")
	}
	if !strings.Contains(err.Error(), "does not exist") {
		t.Errorf("error = %q, want it to say the index does not exist", err.Error())
	}
}

func TestCmdIndex_CheckNeverWrites(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	dir := filepath.Join(root, "agents", "clasm", "decisions")
	testRecord{ID: "0001", Project: "clasm"}.write(t, dir)

	var out bytes.Buffer
	_ = cmdIndex(kb, nil, false, []string{dir, "--check"}, &out)

	if _, err := os.Stat(filepath.Join(dir, "index.md")); err == nil {
		t.Error("--check must never write index.md, but it exists on disk")
	} else if !os.IsNotExist(err) {
		t.Fatalf("Stat: %v", err)
	}
}

func TestCmdIndex_CheckConflictsWithStdout(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	dir := filepath.Join(root, "agents", "clasm", "decisions")
	testRecord{ID: "0001", Project: "clasm"}.write(t, dir)

	var out bytes.Buffer
	if err := cmdIndex(kb, nil, false, []string{dir, "--check", "--stdout"}, &out); err == nil {
		t.Error("expected a usage error combining --check and --stdout")
	}
}

// TODO.md "a mechanism for knowing when index.md needs regenerating":
// kb index --all is the multi-corpus half -- --check and the
// set-status/supersede auto-regen only ever covered one corpus per
// invocation. --all discovers every directory that already has an
// index.md (the corpora that opted in) and refreshes or checks each one,
// never creating one where a corpus hasn't opted in -- same rule
// regenerateIndexIfPresent already follows.

func TestCmdIndex_AllRewritesEveryIndexedCorpus(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	clasmDir := filepath.Join(root, "agents", "clasm", "decisions")
	coldDir := filepath.Join(root, "agents", "cold", "decisions")
	testRecord{ID: "0001", Project: "clasm"}.write(t, clasmDir)
	testRecord{ID: "0001", Project: "cold"}.write(t, coldDir)
	if err := cmdIndex(kb, nil, false, []string{clasmDir}, &bytes.Buffer{}); err != nil {
		t.Fatalf("seeding clasm index: %v", err)
	}
	if err := cmdIndex(kb, nil, false, []string{coldDir}, &bytes.Buffer{}); err != nil {
		t.Fatalf("seeding cold index: %v", err)
	}

	// A field the index renders changes in clasm, without regenerating.
	testRecord{ID: "0001", Project: "clasm", Status: "superseded",
		SupersededBy: []string{"0002"}}.write(t, clasmDir)

	var out bytes.Buffer
	if err := cmdIndex(kb, nil, false, []string{root, "--all"}, &out); err != nil {
		t.Fatalf("index --all: %v", err)
	}

	got, err := os.ReadFile(filepath.Join(clasmDir, "index.md"))
	if err != nil {
		t.Fatalf("ReadFile clasm index.md: %v", err)
	}
	if !strings.Contains(string(got), "superseded") {
		t.Errorf("clasm index.md = %q, want it refreshed to show the new status", got)
	}
}

func TestCmdIndex_AllSkipsCorporaWithoutIndex(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	indexedDir := filepath.Join(root, "agents", "clasm", "decisions")
	unindexedDir := filepath.Join(root, "agents", "cold", "decisions")
	testRecord{ID: "0001", Project: "clasm"}.write(t, indexedDir)
	testRecord{ID: "0001", Project: "cold"}.write(t, unindexedDir)
	if err := cmdIndex(kb, nil, false, []string{indexedDir}, &bytes.Buffer{}); err != nil {
		t.Fatalf("seeding clasm index: %v", err)
	}

	var out bytes.Buffer
	if err := cmdIndex(kb, nil, false, []string{root, "--all"}, &out); err != nil {
		t.Fatalf("index --all: %v", err)
	}

	if _, err := os.Stat(filepath.Join(unindexedDir, "index.md")); !os.IsNotExist(err) {
		t.Error("--all must not create index.md in a corpus that never opted in")
	}
}

// Found running --all live against a real, larger tree: an index.md can
// exist for a reason that has nothing to do with kb (a docs site, a blog
// front page) in a directory --all has no business touching. Matching on
// the filename alone reported several such files as "stale" corpora under
// --check, and would have overwritten them outright in write mode.
func TestCmdIndex_AllSkipsUnrelatedIndexFileWithNoRecords(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	unrelatedDir := filepath.Join(root, "docs")
	if err := os.MkdirAll(unrelatedDir, 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	unrelatedContent := "# Some Other Project\n\nNot a decision-record corpus.\n"
	if err := os.WriteFile(filepath.Join(unrelatedDir, "index.md"), []byte(unrelatedContent), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	var out bytes.Buffer
	if err := cmdIndex(kb, nil, false, []string{root, "--all"}, &out); err != nil {
		t.Fatalf("index --all: %v", err)
	}
	if strings.Contains(out.String(), unrelatedDir) {
		t.Errorf("output = %q, want the unrelated index.md's directory never mentioned", out.String())
	}

	got, err := os.ReadFile(filepath.Join(unrelatedDir, "index.md"))
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if string(got) != unrelatedContent {
		t.Error("--all overwrote an unrelated index.md that was never a decision-record corpus")
	}
}

// Same finding, exercised through --check: an unrelated index.md must not
// be reported as stale, or a pre-commit hook using --all --check would fail
// on every repo that happens to have a docs/blog index.md anywhere in it.
func TestCmdIndex_AllCheckSkipsUnrelatedIndexFile(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	unrelatedDir := filepath.Join(root, "docs")
	if err := os.MkdirAll(unrelatedDir, 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.WriteFile(filepath.Join(unrelatedDir, "index.md"), []byte("# Some Other Project\n"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	var out bytes.Buffer
	if err := cmdIndex(kb, nil, false, []string{root, "--all", "--check"}, &out); err != nil {
		t.Errorf("index --all --check on a workspace with only an unrelated index.md returned an error: %v", err)
	}
}

func TestCmdIndex_AllCheckFailsWhenAnyCorpusIsStale(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	upToDateDir := filepath.Join(root, "agents", "clasm", "decisions")
	staleDir := filepath.Join(root, "agents", "cold", "decisions")
	testRecord{ID: "0001", Project: "clasm"}.write(t, upToDateDir)
	testRecord{ID: "0001", Project: "cold"}.write(t, staleDir)
	if err := cmdIndex(kb, nil, false, []string{upToDateDir}, &bytes.Buffer{}); err != nil {
		t.Fatalf("seeding clasm index: %v", err)
	}
	if err := cmdIndex(kb, nil, false, []string{staleDir}, &bytes.Buffer{}); err != nil {
		t.Fatalf("seeding cold index: %v", err)
	}
	testRecord{ID: "0001", Project: "cold", Status: "superseded",
		SupersededBy: []string{"0002"}}.write(t, staleDir)

	var out bytes.Buffer
	err := cmdIndex(kb, nil, false, []string{root, "--all", "--check"}, &out)
	if err == nil {
		t.Fatal("expected an error when any discovered corpus is stale")
	}
	if !strings.Contains(out.String(), "up to date") {
		t.Errorf("output = %q, want the up-to-date corpus reported too, not just the stale one", out.String())
	}
	if !strings.Contains(err.Error(), staleDir) && !strings.Contains(out.String(), "stale") {
		t.Errorf("neither output %q nor error %q names the stale corpus", out.String(), err.Error())
	}
}

func TestCmdIndex_AllCheckPassesWhenEveryIndexedCorpusIsCurrent(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	dir := filepath.Join(root, "agents", "clasm", "decisions")
	testRecord{ID: "0001", Project: "clasm"}.write(t, dir)
	if err := cmdIndex(kb, nil, false, []string{dir}, &bytes.Buffer{}); err != nil {
		t.Fatalf("seeding index: %v", err)
	}

	var out bytes.Buffer
	if err := cmdIndex(kb, nil, false, []string{root, "--all", "--check"}, &out); err != nil {
		t.Errorf("--all --check on an all-current workspace returned an error: %v", err)
	}
}

func TestCmdIndex_AllRequiresRootPath(t *testing.T) {
	kb, _ := openWorkspaceKB(t)
	var out bytes.Buffer
	if err := cmdIndex(kb, nil, false, []string{"--all"}, &out); err == nil {
		t.Error("expected a usage error for --all with no ROOT")
	}
}

func TestCmdIndex_AllConflictsWithStdout(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	var out bytes.Buffer
	if err := cmdIndex(kb, nil, false, []string{root, "--all", "--stdout"}, &out); err == nil {
		t.Error("expected a usage error combining --all and --stdout")
	}
}

// Nested corpora each get their own index.md and their own entry -- --all
// keys off "directory contains an index.md" directly, so it never risks
// folding a nested corpus into its parent's, unlike a plain recursive walk.
func TestCmdIndex_AllHandlesNestedCorporaIndependently(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	outerDir := filepath.Join(root, "agents", "decisions")
	innerDir := filepath.Join(root, "agents", "decisions", "caltechauthors")
	testRecord{ID: "0001", Project: ""}.write(t, outerDir)
	testRecord{ID: "0001", Project: "caltechauthors"}.write(t, innerDir)
	if err := cmdIndex(kb, nil, false, []string{outerDir}, &bytes.Buffer{}); err != nil {
		t.Fatalf("seeding outer index: %v", err)
	}
	if err := cmdIndex(kb, nil, false, []string{innerDir}, &bytes.Buffer{}); err != nil {
		t.Fatalf("seeding inner index: %v", err)
	}

	var out bytes.Buffer
	if err := cmdIndex(kb, nil, false, []string{root, "--all", "--check"}, &out); err != nil {
		t.Errorf("--all --check on two current, nested corpora returned an error: %v", err)
	}
	// outerDir is a path-prefix of innerDir, so counting occurrences of the
	// bare string would double-count the outer line's substring inside the
	// inner line; count only lines that start with it instead.
	outerCount := 0
	for _, line := range strings.Split(out.String(), "\n") {
		if strings.HasPrefix(line, outerDir+":") {
			outerCount++
		}
	}
	if outerCount != 1 {
		t.Errorf("outer corpus reported on %d lines, want exactly 1 (not folded with the inner one)", outerCount)
	}
}

// A git worktree keeps a full second copy of the tree under
// .claude/worktrees/<name>/, corpus and generated index.md included, so it
// satisfies both of discoverIndexedCorpora's signals and is reported as a
// corpus in its own right. That is wrong twice over: under --check it
// reports a duplicate of a corpus already listed, and in write mode it
// would edit a throwaway worktree instead of the real tree.
//
// Found 2026-09-18 running `kb index ~/WorkLab --all --check` live, which
// reported .claude/worktrees/competent-hertz-8b7537/agents/decisions
// alongside the real agents/decisions. Same class of bug as DR-0030's:
// a walk that does not prune hidden directories.
func TestCmdIndex_AllSkipsHiddenDirectories(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	realDir := filepath.Join(root, "agents", "decisions")
	testRecord{ID: "0001", Project: ""}.write(t, realDir)
	if err := cmdIndex(kb, nil, false, []string{realDir}, &bytes.Buffer{}); err != nil {
		t.Fatalf("seeding the real index: %v", err)
	}

	// A worktree's copy: same shape, same generated index.md, under a
	// dot-directory.
	hiddenDir := filepath.Join(root, ".claude", "worktrees", "wt-1", "agents", "decisions")
	testRecord{ID: "0001", Project: ""}.write(t, hiddenDir)
	if err := cmdIndex(kb, nil, false, []string{hiddenDir}, &bytes.Buffer{}); err != nil {
		t.Fatalf("seeding the worktree copy's index: %v", err)
	}

	dirs, err := discoverIndexedCorpora(root)
	if err != nil {
		t.Fatalf("discoverIndexedCorpora: %v", err)
	}
	for _, d := range dirs {
		if strings.Contains(d, string(filepath.Separator)+".") {
			t.Errorf("discovered a corpus under a hidden directory: %s", d)
		}
	}
	if len(dirs) != 1 || dirs[0] != realDir {
		t.Errorf("discovered %v, want exactly [%s]", dirs, realDir)
	}
}

// Pruning hidden directories must not prune a corpus reached through a root
// the caller named explicitly, even when that root is itself hidden --
// otherwise `kb index ~/WorkLab/.claude/worktrees/wt-1 --all` would silently
// find nothing. Only directories *descended into* are pruned.
func TestCmdIndex_AllHonoursAnExplicitlyHiddenRoot(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	hiddenRoot := filepath.Join(root, ".claude", "worktrees", "wt-1")
	corpus := filepath.Join(hiddenRoot, "agents", "decisions")
	testRecord{ID: "0001", Project: ""}.write(t, corpus)
	if err := cmdIndex(kb, nil, false, []string{corpus}, &bytes.Buffer{}); err != nil {
		t.Fatalf("seeding: %v", err)
	}

	dirs, err := discoverIndexedCorpora(hiddenRoot)
	if err != nil {
		t.Fatalf("discoverIndexedCorpora: %v", err)
	}
	if len(dirs) != 1 || dirs[0] != corpus {
		t.Errorf("discovered %v from an explicitly hidden root, want [%s]", dirs, corpus)
	}
}

func TestCmdIndex_MalformedRecordIsAnError(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	dir := filepath.Join(root, "agents", "clasm", "decisions")
	testRecord{ID: "0001", Project: "clasm"}.write(t, dir)
	writeRaw(t, dir, "0002-broken.md", "no frontmatter\n")

	var out bytes.Buffer
	if err := cmdIndex(kb, nil, false, []string{dir, "--stdout"}, &out); err == nil {
		t.Error("a malformed record must not be silently skipped from the index")
	}
}

// ─── search surfacing ────────────────────────────────────────────────────────

func TestCmdSearch_ReportsRecordsAsRecords(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	dir := filepath.Join(root, "agents", "clasm", "decisions")
	testRecord{ID: "0160", Project: "clasm",
		Title: "Associate the IAM instance profile",
		Body:  "\n**Context.** A distinctive phrase: zzyzxmarker.\n"}.write(t, dir)
	runIngest(t, kb, dir)

	results, err := kb.Search("zzyzxmarker")
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(results) == 0 {
		t.Fatal("no results for a record body")
	}
	found := false
	for _, r := range results {
		if r.SourceType == "record" {
			found = true
			if r.Label != "DR-0160" {
				t.Errorf("Label = %q, want DR-0160", r.Label)
			}
		}
	}
	if !found {
		t.Errorf("results = %+v, want one labelled source_type record", results)
	}
}

func TestCmdSearch_StillReportsOtherSourceTypes(t *testing.T) {
	kb, _ := openWorkspaceKB(t)
	pid, err := kb.AddProject("clasm", "distinctive qqxmarker project")
	if err != nil {
		t.Fatalf("AddProject: %v", err)
	}
	if _, err := kb.AddObservation(pid, "note", "another qqxmarker observation"); err != nil {
		t.Fatalf("AddObservation: %v", err)
	}
	results, err := kb.Search("qqxmarker")
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	seen := map[string]bool{}
	for _, r := range results {
		seen[r.SourceType] = true
	}
	if !seen["project"] || !seen["observation"] {
		t.Errorf("source types seen = %v, want project and observation still reported", seen)
	}
}

// ─── invariants ported from decisions_index_test.ts ──────────────────────────

// The longest value in each vocabulary must fit its column without being
// truncated, or the index would misreport a record's status or trigger.
func TestCmdIndex_DoesNotTruncateLongestVocabularyValues(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	dir := filepath.Join(root, "agents", "clasm", "decisions")
	testRecord{ID: "0001", Project: "clasm", Status: "superseded",
		Kind: "refinement", Trigger: "release-review"}.write(t, dir)

	var out bytes.Buffer
	if err := cmdIndex(kb, nil, false, []string{dir, "--stdout"}, &out); err != nil {
		t.Fatalf("cmdIndex: %v", err)
	}
	f := strings.Fields(strings.Split(out.String(), "```\n")[1])
	for i, want := range map[int]string{2: "superseded", 3: "refinement", 4: "release-review"} {
		if f[i] != want {
			t.Errorf("field %d = %q, want %q — the column truncated it", i, f[i], want)
		}
	}
}

// Records are NNNN-slug.md. The generated index.md is in the same directory on
// every run after the first, and must never be read back in as a record.
func TestCmdIndex_IgnoresNonRecordFiles(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	dir := filepath.Join(root, "agents", "clasm", "decisions")
	testRecord{ID: "0001", Project: "clasm"}.write(t, dir)
	writeRaw(t, dir, "README.md", "# Prose, not a record\n")
	writeRaw(t, dir, "notes.md", "Also not a record\n")

	var out bytes.Buffer
	if err := cmdIndex(kb, nil, false, []string{dir}, &out); err != nil {
		t.Fatalf("cmdIndex: %v", err)
	}
	// Second run, with index.md now present alongside them.
	out.Reset()
	if err := cmdIndex(kb, nil, false, []string{dir, "--stdout"}, &out); err != nil {
		t.Fatalf("second cmdIndex: %v", err)
	}
	rows := 0
	for _, line := range strings.Split(out.String(), "\n") {
		if strings.HasPrefix(line, "DR-") {
			rows++
		}
	}
	if rows != 1 {
		t.Errorf("index has %d rows, want 1 — a non-record file was read as a record", rows)
	}
}

// relates_to is not an index column, so a qualified cross-tier reference must
// pass through without disturbing anything.
func TestCmdIndex_QualifiedRelatesToDoesNotDisturbTheIndex(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	dir := filepath.Join(root, "agents", "decisions")
	testRecord{ID: "0001", Project: "", RelatesTo: []string{"clasm:0160"}}.write(t, dir)

	var out bytes.Buffer
	if err := cmdIndex(kb, nil, false, []string{dir, "--stdout"}, &out); err != nil {
		t.Fatalf("cmdIndex: %v", err)
	}
	if strings.Contains(out.String(), "clasm:0160") {
		t.Errorf("a relates_to entry leaked into the index:\n%s", out.String())
	}
	if f := strings.Fields(strings.Split(out.String(), "```\n")[1]); len(f) < 7 || f[0] != "DR-0001" {
		t.Errorf("row = %q, want a well-formed DR-0001 row", out.String())
	}
}

func TestCmdIndex_AbsentSupersededByIsEmptyNotFlagged(t *testing.T) {
	kb, root := openWorkspaceKB(t)
	dir := filepath.Join(root, "agents", "clasm", "decisions")
	// Written without a superseded_by line at all.
	writeRaw(t, dir, "0001-no-superseded-by.md", `---
id: "0001"
title: "No superseded_by key"
date: "2026-08-25"
status: accepted
kind: decision
trigger: design
project: clasm
phase: ""
supersedes: []
relates_to: []
initiative: ""
session: ""
decisions: []
tags: []
uuid: "44444444-4444-7444-8444-444444444444"
origin_host: "test"
---

**Context.** Absent key.
`)
	var out bytes.Buffer
	if err := cmdIndex(kb, nil, false, []string{dir, "--stdout"}, &out); err != nil {
		t.Fatalf("cmdIndex: %v", err)
	}
	if f := strings.Fields(strings.Split(out.String(), "```\n")[1]); f[5] != "-" {
		t.Errorf("flag column = %q, want the placeholder when superseded_by is absent", f[5])
	}
}

// A directory that holds its own records is its own corpus with its own
// index. ~/WorkLab/agents/decisions gained a nested caltechauthors/ corpus on
// 2026-08-27, and the recursive walk folded its DR-0001..0005 into the
// workspace tier's index alongside the workspace tier's own DR-0001..0006.
// ingest still recurses, which is right for ingest: it is filling one
// database, not writing one file per directory.
func TestCmdIndex_DoesNotRecurseIntoNestedCorpus(t *testing.T) {
	dir := t.TempDir()
	testRecord{ID: "0001", Project: "outer", Title: "outer one"}.write(t, dir)
	testRecord{ID: "0002", Project: "outer", Title: "outer two"}.write(t, dir)

	nested := filepath.Join(dir, "inner")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	testRecord{ID: "0001", Project: "inner", Title: "nested one"}.write(t, nested)

	got := runIndex(t, dir, "--stdout")
	if !strings.Contains(got, "outer one") || !strings.Contains(got, "outer two") {
		t.Errorf("index dropped a record from the directory it was given:\n%s", got)
	}
	if strings.Contains(got, "nested one") {
		t.Errorf("index reached into a nested corpus; it indexes the directory it is given:\n%s", got)
	}
}

// Replaces the byte-identical comparison against ~/WorkLab/decisions_index.ts,
// which was retired by WorkLab DR-0003 and deleted. Comparing kb's output to
// live index.md files it had itself generated tested this workspace's index
// hygiene rather than kb, and failed whenever a record was authored anywhere
// in either workspace. This corpus is checked in, so it fails only when the
// rendering changes.
func TestCmdIndex_MatchesGoldenFixture(t *testing.T) {
	golden, err := os.ReadFile(filepath.Join("testdata", "index-corpus", "index.golden"))
	if err != nil {
		t.Fatalf("read golden: %v", err)
	}
	got := runIndex(t, filepath.Join("testdata", "index-corpus"), "--stdout")
	if got != string(golden) {
		t.Errorf("kb index output differs from the golden index.\n%s", firstDiff(got, string(golden)))
	}
}
