// Copyright (C) 2017-2026 R. S. Doiel
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

package knowledge

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// These tests run release.bash (workspace DR-0013) in a scratch repository
// with a bare origin and a stand-in for the gh command. The stand-in serves
// the release JSON it finds in $FAKE_GH_VIEW (exit 1 when there is none) and
// appends every call to $FAKE_GH_LOG, so nothing reaches GitHub.

const fakeGh = `#!/bin/sh
echo "$*" >> "$FAKE_GH_LOG"
case "$1 $2" in
"release view")
	if [ -f "$FAKE_GH_VIEW" ]; then cat "$FAKE_GH_VIEW"; exit 0; fi
	exit 1 ;;
esac
exit 0
`

type releaseRepo struct {
	dir, log, view, head string
	t                    *testing.T
}

func sha(b []byte) string {
	h := sha256.Sum256(b)
	return "sha256:" + hex.EncodeToString(h[:])
}

// newReleaseRepo makes a pushed repository holding release.bash, the Makefile
// (for check-committed), a codemeta.json for v9.9.9 and a dist/ with two zips.
func newReleaseRepo(t *testing.T) *releaseRepo {
	t.Helper()
	for _, tool := range []string{"git", "make", "jq", "bash", "sha256sum"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s not available", tool)
		}
	}
	root := t.TempDir()
	r := &releaseRepo{dir: filepath.Join(root, "x"), log: filepath.Join(root, "gh.log"), view: filepath.Join(root, "view.json"), t: t}
	origin := filepath.Join(root, "origin.git")
	bin := filepath.Join(root, "bin")
	for _, d := range []string{bin, filepath.Join(r.dir, "dist")} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	r.git(root, "init", "-q", "--bare", origin)
	r.git(root, "init", "-q", "-b", "main", r.dir)
	r.git(r.dir, "remote", "add", "origin", origin)
	for _, f := range []string{"release.bash", "Makefile"} {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		r.write(f, string(b), 0o755)
	}
	r.write("codemeta.json", `{"version": "9.9.9", "releaseNotes": "Notes."}`, 0o644)
	r.write(".gitignore", "dist/\n", 0o644)
	r.git(r.dir, "add", "-A")
	r.git(r.dir, "commit", "-q", "-m", "one")
	r.git(r.dir, "push", "-q", "origin", "main")
	r.head = strings.TrimSpace(r.git(r.dir, "rev-parse", "HEAD"))
	for name, body := range map[string]string{"x-v9.9.9-Linux.zip": "linux", "x-v9.9.9-macOS.zip": "macos"} {
		r.write(filepath.Join("dist", name), body, 0o644)
	}
	if err := os.WriteFile(filepath.Join(bin, "gh"), []byte(fakeGh), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("FAKE_GH_LOG", r.log)
	t.Setenv("FAKE_GH_VIEW", r.view)
	return r
}

func (r *releaseRepo) write(name, body string, mode os.FileMode) {
	r.t.Helper()
	if err := os.WriteFile(filepath.Join(r.dir, name), []byte(body), mode); err != nil {
		r.t.Fatal(err)
	}
}

func (r *releaseRepo) git(dir string, args ...string) string {
	r.t.Helper()
	c := exec.Command("git", args...)
	c.Dir = dir
	c.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.org", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.org")
	out, err := c.CombinedOutput()
	if err != nil {
		r.t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return string(out)
}

// asset is one entry of the stand-in's `gh release view` answer.
type asset struct{ name, body, state string }

// draft writes the stand-in's release JSON: a release for v9.9.9 that is a
// draft or not, aimed at target, holding assets whose digest is the digest of body.
func (r *releaseRepo) draft(isDraft bool, target string, assets ...asset) {
	var list []string
	for _, a := range assets {
		state := a.state
		if state == "" {
			state = "uploaded"
		}
		list = append(list, fmt.Sprintf(`{"name":%q,"size":%d,"state":%q,"digest":%q}`, a.name, len(a.body), state, sha([]byte(a.body))))
	}
	j := fmt.Sprintf(`{"isDraft":%t,"tagName":"v9.9.9","targetCommitish":%q,"assets":[%s]}`, isDraft, target, strings.Join(list, ","))
	if err := os.WriteFile(r.view, []byte(j), 0o644); err != nil {
		r.t.Fatal(err)
	}
}

// release runs release.bash with answer on its input and returns the combined
// output, the exit code and the lines of the gh log.
func (r *releaseRepo) release(answer string, args ...string) (string, int, []string) {
	r.t.Helper()
	os.Remove(r.log)
	c := exec.Command("bash", append([]string{"release.bash"}, args...)...)
	c.Dir = r.dir
	c.Stdin = strings.NewReader(answer)
	out, err := c.CombinedOutput()
	code := 0
	if err != nil {
		ee, ok := err.(*exec.ExitError)
		if !ok {
			r.t.Fatal(err)
		}
		code = ee.ExitCode()
	}
	var calls []string
	if b, err := os.ReadFile(r.log); err == nil {
		calls = strings.Split(strings.TrimSpace(string(b)), "\n")
	}
	return string(out), code, calls
}

// uploads picks the `release upload` calls out of the gh log.
func uploads(calls []string) (names []string, clobbered map[string]bool) {
	clobbered = map[string]bool{}
	for _, c := range calls {
		if !strings.HasPrefix(c, "release upload ") {
			continue
		}
		f := strings.Fields(c)
		name := filepath.Base(f[3])
		names = append(names, name)
		if strings.Contains(c, "--clobber") {
			clobbered[name] = true
		}
	}
	return names, clobbered
}

func created(calls []string) bool {
	for _, c := range calls {
		if strings.HasPrefix(c, "release create ") {
			return true
		}
	}
	return false
}

/** TestReleaseNewDraft is the unchanged path: no release exists, so the draft is
 * created at HEAD and the checksums file and both zips are uploaded.
 */
func TestReleaseNewDraft(t *testing.T) {
	r := newReleaseRepo(t)
	out, code, calls := r.release("y\n")
	names, _ := uploads(calls)
	if code != 0 || !created(calls) || len(names) != 3 {
		t.Fatalf("exit %d, created %v, uploads %v\n%s", code, created(calls), names, out)
	}
	if !strings.Contains(strings.Join(calls, "\n"), "--target "+r.head) {
		t.Errorf("the draft is not created at HEAD %s:\n%s", r.head, strings.Join(calls, "\n"))
	}
	if _, err := os.Stat(filepath.Join(r.dir, "release_notes.tmp")); err == nil {
		t.Error("release_notes.tmp was left behind")
	}
}

/** TestReleaseResumesInterruptedDraft is the fdx v1.0.5 failure: a draft for HEAD
 * holds all but one of the files. The run uploads only the missing one and does
 * not create a second release.
 */
func TestReleaseResumesInterruptedDraft(t *testing.T) {
	r := newReleaseRepo(t)
	// release.bash writes the checksums file; a dry run leaves it in dist/ so the draft can hold a copy.
	if _, code, _ := r.release("", "--dry-run"); code != 0 {
		t.Fatal("dry run failed")
	}
	sumBody, err := os.ReadFile(filepath.Join(r.dir, "dist", "x-v9.9.9-checksums.txt"))
	if err != nil {
		t.Fatal(err)
	}
	r.draft(true, r.head,
		asset{"x-v9.9.9-checksums.txt", string(sumBody), ""},
		asset{"x-v9.9.9-Linux.zip", "linux", ""})
	out, code, calls := r.release("y\n")
	names, clobbered := uploads(calls)
	if code != 0 || created(calls) || len(names) != 1 || names[0] != "x-v9.9.9-macOS.zip" || len(clobbered) != 0 {
		t.Fatalf("exit %d, created %v, uploads %v, clobbered %v\n%s", code, created(calls), names, clobbered, out)
	}
	if !strings.Contains(out, "Skipped (already uploaded): dist/x-v9.9.9-Linux.zip") || !strings.Contains(out, "Resume:") {
		t.Errorf("the output does not say it is resuming and what it skipped:\n%s", out)
	}
}

/** TestReleaseReplacesWrongAssets: an asset that is on the draft but not the file
 * in dist/ (a partial upload, or a zip rebuilt since) is uploaded again with
 * --clobber, even when its size is the same; a correct one is left alone.
 */
func TestReleaseReplacesWrongAssets(t *testing.T) {
	r := newReleaseRepo(t)
	if _, code, _ := r.release("", "--dry-run"); code != 0 {
		t.Fatal("dry run failed")
	}
	sumBody, _ := os.ReadFile(filepath.Join(r.dir, "dist", "x-v9.9.9-checksums.txt"))
	r.draft(true, r.head,
		asset{"x-v9.9.9-checksums.txt", string(sumBody), ""},
		asset{"x-v9.9.9-Linux.zip", "LINUX", ""},        // same size, different bytes
		asset{"x-v9.9.9-macOS.zip", "macos", "starter"}) // the right bytes but never finished
	out, code, calls := r.release("y\n")
	names, clobbered := uploads(calls)
	if code != 0 || len(names) != 2 || !clobbered["x-v9.9.9-Linux.zip"] || !clobbered["x-v9.9.9-macOS.zip"] || clobbered["x-v9.9.9-checksums.txt"] {
		t.Fatalf("exit %d, uploads %v, clobbered %v\n%s", code, names, clobbered, out)
	}
}

/** TestReleaseRefusesWhatItMustNotResume: a published release, a draft for
 * another commit and a draft whose target is a branch name stop the script with
 * one line and no upload.
 */
func TestReleaseRefusesWhatItMustNotResume(t *testing.T) {
	r := newReleaseRepo(t)
	for name, c := range map[string]struct {
		draft  bool
		target string
		want   string
	}{
		"published":        {false, r.head, "not a draft"},
		"other commit":     {true, strings.Repeat("a", 40), "targets"},
		"branch as target": {true, "main", "targets"},
	} {
		r.draft(c.draft, c.target)
		out, code, calls := r.release("y\n")
		names, _ := uploads(calls)
		if code == 0 || created(calls) || len(names) != 0 || !strings.Contains(out, c.want) {
			t.Errorf("%s: exit %d, uploads %v, output:\n%s", name, code, names, out)
		}
	}
}

/** TestReleaseDryRun reports skip, upload and replace for a draft and changes
 * nothing: no create and no upload.
 */
func TestReleaseDryRun(t *testing.T) {
	r := newReleaseRepo(t)
	r.draft(true, r.head, asset{"x-v9.9.9-Linux.zip", "linux", ""}, asset{"x-v9.9.9-macOS.zip", "MACOS", ""})
	out, code, calls := r.release("", "--dry-run")
	names, _ := uploads(calls)
	if code != 0 || created(calls) || len(names) != 0 {
		t.Fatalf("exit %d, created %v, uploads %v\n%s", code, created(calls), names, out)
	}
	for _, want := range []string{"skip", "upload", "replace"} {
		if !strings.Contains(out, want) {
			t.Errorf("the dry run does not name a %q:\n%s", want, out)
		}
	}
}

/** TestReleaseNeedsCommittedTree: an uncommitted change stops a resume as it
 * stops a new release.
 */
func TestReleaseNeedsCommittedTree(t *testing.T) {
	r := newReleaseRepo(t)
	r.write("codemeta.json", `{"version": "9.9.9", "releaseNotes": "Changed."}`, 0o644)
	r.draft(true, r.head)
	_, code, calls := r.release("y\n")
	if names, _ := uploads(calls); code == 0 || len(names) != 0 {
		t.Errorf("exit %d, uploads %v; want a refusal", code, names)
	}
}

/** TestReleaseNestedModule covers what only a repository with a semantic/ module
 * has: the dry run names the nested step after the upload plan, and a published
 * release stops the script with a pointer to --nested, because a run that was
 * interrupted after the draft was finalized still has the nested tag to make.
 */
func TestReleaseNestedModule(t *testing.T) {
	r := newReleaseRepo(t)
	if err := os.MkdirAll(filepath.Join(r.dir, "semantic"), 0o755); err != nil {
		t.Fatal(err)
	}
	r.write("go.mod", "module example.org/x\n\ngo 1.27\n", 0o644)
	r.write(filepath.Join("semantic", "go.mod"), "module example.org/x/semantic\n\ngo 1.27\n", 0o644)
	r.git(r.dir, "add", "-A")
	r.git(r.dir, "commit", "-q", "-m", "nested")
	r.git(r.dir, "push", "-q", "origin", "main")
	r.head = strings.TrimSpace(r.git(r.dir, "rev-parse", "HEAD"))

	out, code, calls := r.release("", "--dry-run")
	if code != 0 || created(calls) || !strings.Contains(out, "semantic/v9.9.9") {
		t.Errorf("dry run: exit %d, output:\n%s", code, out)
	}

	r.draft(false, r.head)
	out, code, calls = r.release("y\n")
	if names, _ := uploads(calls); code == 0 || len(names) != 0 || !strings.Contains(out, "--nested") {
		t.Errorf("published release: exit %d, uploads %v, output:\n%s", code, names, out)
	}
}

// edited picks the `release edit` calls out of the gh log.
func edited(calls []string) []string {
	var out []string
	for _, c := range calls {
		if strings.HasPrefix(c, "release edit ") {
			out = append(out, c)
		}
	}
	return out
}

/** TestReleasePublishesDraftWithGh checks the step that used to be manual: after
 * the upload the script offers to publish the draft itself, with
 * `gh release edit TAG --draft=false`, and does so only on a y.
 */
func TestReleasePublishesDraftWithGh(t *testing.T) {
	r := newReleaseRepo(t)
	_, code, calls := r.release("y\ny\n")
	if got := edited(calls); code != 0 || len(got) != 1 || !strings.Contains(got[0], "v9.9.9") || !strings.Contains(got[0], "--draft=false") {
		t.Errorf("answered y: exit %d, release edit calls %v", code, got)
	}
	out, code, calls := r.release("y\nn\n")
	if got := edited(calls); code != 0 || len(got) != 0 || !strings.Contains(out, "finalize") {
		t.Errorf("answered n: exit %d, release edit calls %v, output:\n%s", code, got, out)
	}
}

// ─── the nested module: retry and restart ────────────────────────────────────

// fakeGo stands in for go in the nested release. `go get` fails FAKE_GO_FAILS times
// (as the Go proxy does until it has a new tag) and then, like the real one, writes
// the requirement into go.mod and go.sum. `go env GOVERSION` answers; every other
// call (mod tidy, vet, build, list, install) succeeds. Each call is logged.
const fakeGo = `#!/bin/sh
echo "$* [GOPRIVATE=$GOPRIVATE]" >> "$FAKE_GO_LOG"
case "$1" in
env) echo go1.27.0 ;;
get)
	case "$GOPRIVATE" in
	*github.com/rsdoiel/knowledge*)
		# Fetched from the git tag directly: it works unless the test says git fails too.
		if [ "${FAKE_GO_PRIVATE_FAILS:-0}" = 1 ]; then echo "git: could not read the tag" >&2; exit 1; fi ;;
	*)
		n=$(cat "$FAKE_GO_COUNT" 2>/dev/null || echo 0); n=$((n + 1)); echo $n > "$FAKE_GO_COUNT"
		if [ "$n" -le "${FAKE_GO_FAILS:-0}" ]; then
			echo "verifying module: 404 Not Found" >&2
			exit 1
		fi ;;
	esac
	ver="${2##*@}"
	sed -i "s#\(github.com/rsdoiel/knowledge \)v[0-9.]*#\1$ver#" go.mod
	grep -q "knowledge $ver " go.sum 2>/dev/null || echo "github.com/rsdoiel/knowledge $ver h1:fake=" >> go.sum
	;;
esac
exit 0
`

// nestedRepo is a pushed repository with a root module, a nested semantic module
// still requiring the previous version, and the root tag v9.9.9 on origin: the
// state after the root release is published.
type nestedRepo struct {
	*releaseRepo
	goLog, goCount string
}

func newNestedRepo(t *testing.T) *nestedRepo {
	t.Helper()
	r := newReleaseRepo(t)
	if err := os.MkdirAll(filepath.Join(r.dir, "semantic"), 0o755); err != nil {
		t.Fatal(err)
	}
	r.write("go.mod", "module github.com/rsdoiel/knowledge\n\ngo 1.27\n", 0o644)
	r.write("codemeta.json", `{"version": "9.9.9", "releaseNotes": "Notes.", "softwareRequirements": ["Go >= 1.27"]}`, 0o644)
	r.write(filepath.Join("semantic", "go.mod"), "module github.com/rsdoiel/knowledge/semantic\n\ngo 1.27\n\nrequire (\n\tgithub.com/rsdoiel/knowledge v9.9.8\n)\n", 0o644)
	r.git(r.dir, "add", "-A")
	r.git(r.dir, "commit", "-q", "-m", "nested")
	r.git(r.dir, "push", "-q", "origin", "main")
	r.git(r.dir, "tag", "v9.9.9")
	r.git(r.dir, "push", "-q", "origin", "v9.9.9")
	n := &nestedRepo{releaseRepo: r, goLog: filepath.Join(filepath.Dir(r.dir), "go.log"), goCount: filepath.Join(filepath.Dir(r.dir), "go.count")}
	bin := filepath.Join(filepath.Dir(r.dir), "bin")
	if err := os.WriteFile(filepath.Join(bin, "go"), []byte(fakeGo), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FAKE_GO_LOG", n.goLog)
	t.Setenv("FAKE_GO_COUNT", n.goCount)
	t.Setenv("PROXY_SECONDS", "0")
	return n
}

// goGets counts the go get calls that went through the proxy and the checksum
// database; gitGets those that were told to fetch the root module from git.
func (n *nestedRepo) goGets() int  { return n.countGets(false) }
func (n *nestedRepo) gitGets() int { return n.countGets(true) }

func (n *nestedRepo) countGets(fromGit bool) int {
	b, _ := os.ReadFile(n.goLog)
	c := 0
	for _, l := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(l, "get ") && strings.HasSuffix(l, "github.com/rsdoiel/knowledge]") == fromGit {
			c++
		}
	}
	return c
}

func (n *nestedRepo) originHas(ref string) string {
	out := n.git(n.dir, "ls-remote", "origin", ref)
	f := strings.Fields(out)
	if len(f) == 0 {
		return ""
	}
	return f[0]
}

func (n *nestedRepo) requires() string {
	b, _ := os.ReadFile(filepath.Join(n.dir, "semantic", "go.mod"))
	for _, l := range strings.Split(string(b), "\n") {
		if strings.Contains(l, "github.com/rsdoiel/knowledge ") {
			return strings.Fields(l)[len(strings.Fields(l))-1]
		}
	}
	return ""
}

func (n *nestedRepo) head() string { return strings.TrimSpace(n.git(n.dir, "rev-parse", "HEAD")) }

/** TestReleaseNested_RetriesGoGetUntilTheProxyHasTheTag: the Go proxy learns a new
 * tag a little after it is pushed, so `go get` fails for a while. The script retries
 * that command itself, then commits, pushes and tags, with nothing for the person to
 * do in between.
 */
func TestReleaseNested_RetriesGoGetUntilTheProxyHasTheTag(t *testing.T) {
	n := newNestedRepo(t)
	t.Setenv("FAKE_GO_FAILS", "2")
	t.Setenv("PROXY_TRIES", "5")
	out, code, _ := n.release("y\n", "--nested")
	if code != 0 {
		t.Fatalf("exit %d:\n%s", code, out)
	}
	if got := n.goGets(); got != 3 {
		t.Errorf("go get ran %d times, want 3 (two failures, then success)", got)
	}
	if n.requires() != "v9.9.9" {
		t.Errorf("semantic/go.mod requires %q, want v9.9.9", n.requires())
	}
	if got := n.originHas("refs/heads/main"); got != n.head() {
		t.Errorf("origin main is %s, HEAD is %s: the go.mod commit was not pushed", got, n.head())
	}
	if n.originHas("refs/tags/semantic/v9.9.9") != n.head() {
		t.Errorf("semantic/v9.9.9 is not on origin at HEAD:\n%s", out)
	}
	if !strings.Contains(n.git(n.dir, "log", "-1", "--format=%s"), "semantic: require github.com/rsdoiel/knowledge v9.9.9") {
		t.Error("the commit message is not the require commit")
	}
}

/** TestReleaseNested_GivesUpAfterTheTriesAndLeavesNothingToUndo: if the proxy never
 * has the tag the script stops with the error go printed and says how to resume,
 * having changed nothing: the tree is clean, nothing is committed or tagged.
 */
func TestReleaseNested_GivesUpAfterTheTriesAndLeavesNothingToUndo(t *testing.T) {
	// Both ways fail here: the proxy and checksum database, and the git tag.
	n := newNestedRepo(t)
	t.Setenv("FAKE_GO_FAILS", "99")
	t.Setenv("FAKE_GO_PRIVATE_FAILS", "1")
	t.Setenv("PROXY_TRIES", "3")
	before := n.head()
	out, code, _ := n.release("y\n", "--nested")
	if code == 0 {
		t.Fatalf("exit 0 though go get never worked:\n%s", out)
	}
	for _, want := range []string{"404 Not Found", "could not read the tag", "--nested"} {
		if !strings.Contains(out, want) {
			t.Errorf("the output lacks %q:\n%s", want, out)
		}
	}
	if got := n.goGets(); got != 3 {
		t.Errorf("go get ran %d times, want 3", got)
	}
	if n.head() != before || n.requires() != "v9.9.8" {
		t.Errorf("something changed: HEAD %s -> %s, requires %s", before, n.head(), n.requires())
	}
	if st := n.git(n.dir, "status", "--porcelain", "--untracked-files=no"); st != "" {
		t.Errorf("the tree is not clean after giving up:\n%s", st)
	}
	if n.originHas("refs/tags/semantic/v9.9.9") != "" {
		t.Error("the nested tag was pushed")
	}
}

/** TestReleaseNested_FallsBackToTheGitTagForOnlyThatModule: when the proxy and the
 * checksum database still do not have the tag after the tries, the script computes
 * the root module's checksum from its git tag, as `go get` does with GOPRIVATE set
 * for that one module path, and says so. Every other module is still verified, so
 * GOPRIVATE names the root module and nothing else. The checksum database records
 * the same hash when it catches up.
 */
func TestReleaseNested_FallsBackToTheGitTagForOnlyThatModule(t *testing.T) {
	n := newNestedRepo(t)
	t.Setenv("FAKE_GO_FAILS", "99")
	t.Setenv("PROXY_TRIES", "3")
	t.Setenv("GOPRIVATE", "example.org/mine")
	out, code, _ := n.release("y\n", "--nested")
	if code != 0 {
		t.Fatalf("exit %d:\n%s", code, out)
	}
	if n.goGets() != 3 || n.gitGets() != 1 {
		t.Errorf("go get through the proxy %d times and from git %d times, want 3 and 1", n.goGets(), n.gitGets())
	}
	b, _ := os.ReadFile(n.goLog)
	if !strings.Contains(string(b), "[GOPRIVATE=example.org/mine,github.com/rsdoiel/knowledge]") {
		t.Errorf("GOPRIVATE should keep the person's setting and add only the root module:\n%s", b)
	}
	for _, want := range []string{"checksum database", "git tag", "only"} {
		if !strings.Contains(out, want) {
			t.Errorf("the notice lacks %q:\n%s", want, out)
		}
	}
	if n.requires() != "v9.9.9" || n.originHas("refs/tags/semantic/v9.9.9") != n.head() {
		t.Errorf("the release did not finish: requires %s:\n%s", n.requires(), out)
	}
}

func TestReleaseNested_TheVerifiedPathIsUsedWhenItWorksAndTheGitTagIsNot(t *testing.T) {
	n := newNestedRepo(t)
	t.Setenv("FAKE_GO_FAILS", "1")
	t.Setenv("PROXY_TRIES", "5")
	out, code, _ := n.release("y\n", "--nested")
	if code != 0 || n.gitGets() != 0 || strings.Contains(out, "git tag") {
		t.Errorf("exit %d, git gets %d: the checked path worked, so the git tag should not be used:\n%s", code, n.gitGets(), out)
	}
}

/** TestReleaseNested_RestartsAtEveryPoint: the script can be run again after any
 * interruption. Each case starts from what an earlier run would have left.
 */
func TestReleaseNested_RestartsAtEveryPoint(t *testing.T) {
	commitRequire := func(n *nestedRepo) {
		n.write(filepath.Join("semantic", "go.mod"), "module github.com/rsdoiel/knowledge/semantic\n\ngo 1.27\n\nrequire (\n\tgithub.com/rsdoiel/knowledge v9.9.9\n)\n", 0o644)
		n.write(filepath.Join("semantic", "go.sum"), "github.com/rsdoiel/knowledge v9.9.9 h1:fake=\n", 0o644)
		n.git(n.dir, "add", "-A")
		n.git(n.dir, "commit", "-q", "-m", "semantic: require github.com/rsdoiel/knowledge v9.9.9")
	}
	for name, c := range map[string]struct {
		setup func(*nestedRepo)
	}{
		"the require commit was made but not pushed": {commitRequire},
		"the require commit is pushed, nothing tagged": {func(n *nestedRepo) {
			commitRequire(n)
			n.git(n.dir, "push", "-q", "origin", "main")
		}},
		"the tag was made here but not pushed": {func(n *nestedRepo) {
			commitRequire(n)
			n.git(n.dir, "push", "-q", "origin", "main")
			n.git(n.dir, "tag", "semantic/v9.9.9")
		}},
	} {
		t.Run(name, func(t *testing.T) {
			n := newNestedRepo(t)
			c.setup(n)
			out, code, _ := n.release("y\n", "--nested")
			if code != 0 {
				t.Fatalf("exit %d:\n%s", code, out)
			}
			if got := n.originHas("refs/heads/main"); got != n.head() {
				t.Errorf("origin main is %s, HEAD %s: the commit was left unpushed", got, n.head())
			}
			if n.originHas("refs/tags/semantic/v9.9.9") != n.head() {
				t.Errorf("semantic/v9.9.9 is not on origin at HEAD:\n%s", out)
			}
		})
	}
}

func TestReleaseNested_AlreadyDoneIsAFinishedRunNotAnError(t *testing.T) {
	n := newNestedRepo(t)
	if out, code, _ := n.release("y\n", "--nested"); code != 0 {
		t.Fatalf("first run: exit %d:\n%s", code, out)
	}
	head, tag := n.head(), n.originHas("refs/tags/semantic/v9.9.9")
	n.goGets()
	os.Remove(n.goLog)
	out, code, _ := n.release("y\n", "--nested")
	if code != 0 || !strings.Contains(out, "already") {
		t.Errorf("second run: exit %d, output:\n%s", code, out)
	}
	if n.head() != head || n.originHas("refs/tags/semantic/v9.9.9") != tag {
		t.Error("the second run changed something")
	}
	if got := n.goGets(); got != 0 {
		t.Errorf("a finished release ran go get %d times", got)
	}
}

func TestReleaseNested_ATagWhoseGoModIsWrongIsReportedNotTrusted(t *testing.T) {
	n := newNestedRepo(t)
	// semantic/v9.9.9 exists on origin but its go.mod still requires v9.9.8.
	n.git(n.dir, "tag", "semantic/v9.9.9")
	n.git(n.dir, "push", "-q", "origin", "semantic/v9.9.9")
	out, code, _ := n.release("y\n", "--nested")
	if code == 0 || !strings.Contains(out, "v9.9.8") {
		t.Errorf("exit %d; a tag whose go.mod is wrong must be reported:\n%s", code, out)
	}
}

func TestReleaseNested_AnswerNLeavesItReadyToResume(t *testing.T) {
	n := newNestedRepo(t)
	out, code, _ := n.release("n\n", "--nested")
	if code != 0 || n.originHas("refs/tags/semantic/v9.9.9") != "" {
		t.Fatalf("exit %d, tag pushed %v:\n%s", code, n.originHas("refs/tags/semantic/v9.9.9") != "", out)
	}
	if out2, code, _ := n.release("y\n", "--nested"); code != 0 || n.originHas("refs/tags/semantic/v9.9.9") != n.head() {
		t.Errorf("the resumed run: exit %d:\n%s", code, out2)
	}
}
