#!/bin/bash
# generated with CMTools 0.0.1 7534e43

#
# Release script for knowledge on GitHub using gh cli.
#
# Usage: release.bash [--dry-run] [--nested]
#   --dry-run  do everything up to the prompt (notes, checksums), say what
#              would be created, uploaded and tagged, and change nothing.
#   --nested   only the nested module: require the published root version in
#              semantic/go.mod (go get, retried while the Go proxy catches up),
#              check, and tag semantic/vX.Y.Z. A normal run does this itself after
#              the draft is published; --nested resumes an interrupted run, and
#              can be run again after any interruption.
#
# The release is made from the commit HEAD (workspace DR-0012). The script commits
# and pushes nothing for the root release: it stops unless the tree is committed and
# HEAD is pushed (make check-committed), and creates the draft with --target HEAD.
#
# An interrupted run is resumed by running the script again (workspace DR-0013).
# If the draft for the tag exists, targets HEAD and is still a draft, nothing is
# created again: each file in dist/ is skipped when the draft already holds it
# (same SHA-256), uploaded when missing, and uploaded again with --clobber when
# the draft holds a different or unfinished copy. A published release, or a draft
# for another commit, stops the script. Over SSH, run it under tmux or nohup so a
# dropped connection does not interrupt the upload.
#
# The nested module (semantic/) carries the same version as the root. The root tag
# is made by GitHub when the draft is published, so the nested tag has to wait for
# it. After the upload the script asks once whether to publish the draft with
# gh release edit --draft=false; on y it carries straight on to the nested tag, on
# anything else you publish the draft yourself and the script waits for that. It
# pushes nothing between creating the draft and the draft being published.
DRY_RUN=0
NESTED_ONLY=0
for ARG in "$@"; do
    case "${ARG}" in
        -n|--dry-run) DRY_RUN=1 ;;
        --nested) NESTED_ONLY=1 ;;
        -h|--help) sed -n '2,6p;/^# Usage/,/^REPO_ID/p' "$0" | grep '^#'; exit 0 ;;
        *) echo "usage: release.bash [--dry-run] [--nested]" >&2; exit 2 ;;
    esac
done

# The notes file is removed however the script ends, even if the terminal is lost.
trap 'rm -f release_notes.tmp' EXIT

REPO_ID="${PWD##*/}"
GROUP_ID="$(git config --get remote.origin.url | sed -E 's#.*github\.com[:/]([^/]+)/.*#\1#')"
REPO_URL="https://github.com/${GROUP_ID}/${REPO_ID}"
echo "REPO_URL -> ${REPO_URL}"

#
# Generate a new draft release using jq and gh
#
RELEASE_TAG="v$(jq -r .version codemeta.json)"
if ! printf '%s' "${RELEASE_TAG}" | grep -qE '^v[0-9a-zA-Z._-]+$'; then
    echo "error: version contains unexpected characters: ${RELEASE_TAG}"
    exit 1
fi

#
# The nested module, semantic/, is tagged semantic/${RELEASE_TAG} once the root tag
# is public: its go.mod must require a root version the Go proxy can serve.
#
NESTED_TAG="semantic/${RELEASE_TAG}"
HAS_NESTED=0
[ -f semantic/go.mod ] && HAS_NESTED=1
ROOT_MODULE="$(sed -n 's/^module //p' go.mod | head -1)"
NESTED_MODULE="$(sed -n 's/^module //p' semantic/go.mod 2>/dev/null | head -1)"

# on_origin TAG: succeeds when TAG exists on origin.
on_origin() {
    git ls-remote --exit-code --tags origin "refs/tags/$1" >/dev/null 2>&1
}

# wait_for_publish: waits until the draft for ${RELEASE_TAG} is published, which is
# when GitHub makes the tag. Ctrl-C leaves everything as it is.
wait_for_publish() {
    echo "Waiting for you to finalize the draft: ${REPO_URL}/releases"
    echo "(Ctrl-C stops here; ./release.bash --nested carries on afterwards.)"
    while :; do
        DRAFT="$(gh release view "${RELEASE_TAG}" --json isDraft -q .isDraft 2>/dev/null)"
        if [ "${DRAFT}" = "false" ] && on_origin "${RELEASE_TAG}"; then
            break
        fi
        sleep "${POLL_SECONDS:-15}"
    done
    echo "${RELEASE_TAG} is published."
}

# wait_for_proxy MODULE VERSION: waits until the Go proxy serves MODULE@VERSION. It is
# only a courtesy after the nested tag is pushed: the answer that matters before
# that is the one go get gives, which require_root_version retries.
wait_for_proxy() {
    echo "Waiting for the Go proxy to serve $1@$2"
    TRIES="${PROXY_TRIES:-60}"
    while [ "${TRIES}" -gt 0 ]; do
        if (cd semantic && GOWORK=off go list -m "$1@$2" >/dev/null 2>&1); then
            echo "  served."
            return 0
        fi
        TRIES=$((TRIES - 1))
        sleep "${PROXY_SECONDS:-15}"
    done
    echo "warning: the Go proxy does not serve $1@$2 yet. Nothing is wrong here: it is only slow."
    echo "         ./release.bash --nested checks again."
    return 1
}

# print_nested_plan: says what the nested release does, for --dry-run.
print_nested_plan() {
    echo "dry run: after you finalize the draft it would run go get ${ROOT_MODULE}@${RELEASE_TAG} in semantic/,"
    echo "         trying again while the Go proxy catches up and, if it does not, computing the checksum"
    echo "         from the git tag for that module only, then go mod tidy with GOWORK=off,"
    echo "         commit and push that, run make check-go-version and make check-semantic-tag,"
    echo "         then ask before tagging ${NESTED_TAG} and pushing that one tag."
    echo "         Run again after any interruption: each step is skipped when it is already done."
}

# require_root_version: makes semantic/go.mod require ${ROOT_MODULE}@${RELEASE_TAG} the way
# anyone would, with go get and go mod tidy from the nested module, outside the workspace.
#
# The Go proxy and the checksum database learn a new tag a little after it is pushed, and
# go get fails until they do, so go get itself is tried again a few times (PROXY_TRIES, 8
# by default, PROXY_SECONDS apart). It is the one command that gives the answer that matters.
#
# When they still have not got it, the checksum of the root module is computed from its git
# tag instead: GOPRIVATE set to the root module's path, and to nothing else, tells go to
# fetch that one module from its repository and not ask the checksum database about it. The
# tag is the author's own, just published from this repository, and the checksum database
# records the same hash when it catches up. Every other module is still verified. The
# person is told this happened. When that fails too the two files go back to what they were,
# so the script can simply be run again.
require_root_version() {
    TRIES="${PROXY_TRIES:-8}"
    N=0
    while :; do
        N=$((N + 1))
        if OUT="$( (cd semantic && GOWORK=off go get "${ROOT_MODULE}@${RELEASE_TAG}" && GOWORK=off go mod tidy) 2>&1 )"; then
            return 0
        fi
        if [ "${N}" -ge "${TRIES}" ]; then
            break
        fi
        echo "  go get ${ROOT_MODULE}@${RELEASE_TAG} did not work yet (try ${N} of ${TRIES}): $(echo "${OUT}" | tail -1 | cut -c1-120)"
        sleep "${PROXY_SECONDS:-15}"
    done
    echo "${OUT}"
    echo "The Go proxy and the checksum database still do not have ${ROOT_MODULE}@${RELEASE_TAG} after ${N} tries."
    echo "Computing its checksum from the git tag instead, for that module only (GOPRIVATE=${ROOT_MODULE});"
    echo "every other module is still checked by the checksum database, which will record the same hash."
    if OUT="$( (cd semantic && GOWORK=off GOPRIVATE="${GOPRIVATE:+${GOPRIVATE},}${ROOT_MODULE}" go get "${ROOT_MODULE}@${RELEASE_TAG}" &&
        GOWORK=off GOPRIVATE="${GOPRIVATE:+${GOPRIVATE},}${ROOT_MODULE}" go mod tidy) 2>&1 )"; then
        return 0
    fi
    echo "${OUT}"
    git checkout -- semantic/go.mod semantic/go.sum 2>/dev/null
    echo "error: go get ${ROOT_MODULE}@${RELEASE_TAG} does not work through the proxy or from the git tag."
    echo "       Nothing was changed here: run ./release.bash --nested again later."
    return 1
}

# nested_tag_is_right: succeeds when ${NESTED_TAG} (fetched if need be) holds a
# semantic/go.mod that requires the root release, which is all a tag has to get right.
nested_tag_is_right() {
    git rev-parse -q --verify "refs/tags/${NESTED_TAG}" >/dev/null 2>&1 ||
        git fetch -q origin "refs/tags/${NESTED_TAG}:refs/tags/${NESTED_TAG}" 2>/dev/null
    REQUIRED="$(git show "${NESTED_TAG}:semantic/go.mod" 2>/dev/null |
        sed -n "s#^[[:space:]]*${ROOT_MODULE} \(v[^ ]*\)\$#\1#p" | head -1)"
    if [ "${REQUIRED}" != "${RELEASE_TAG}" ]; then
        echo "error: ${NESTED_TAG} is on origin, but its semantic/go.mod requires ${ROOT_MODULE} '${REQUIRED}', not ${RELEASE_TAG}."
        echo "       A tag the Go proxy has seen cannot be moved. Release the next version instead."
        return 1
    fi
}

# release_nested: require the published root version in semantic/go.mod, check it
# from a clean clone, then tag ${NESTED_TAG} and push that one tag. It can be run
# again after any interruption: a step that is already done is not done twice, and a
# commit or a tag that was made but not pushed is pushed.
release_nested() {
    on_origin "${RELEASE_TAG}" || {
        echo "error: ${RELEASE_TAG} is not on origin: finalize the draft first"
        return 1
    }
    if [ "${DRY_RUN}" = "1" ]; then
        print_nested_plan
        return 0
    fi
    if on_origin "${NESTED_TAG}"; then
        nested_tag_is_right || return 1
        echo "${NESTED_TAG} is already on origin; nothing is left to tag."
        wait_for_proxy "${NESTED_MODULE}" "${RELEASE_TAG}"
        echo "Installable: go install ${NESTED_MODULE}/cmd/kb@${RELEASE_TAG}"
        return 0
    fi
    if [ -n "$(git status --porcelain --untracked-files=no)" ]; then
        echo "error: tracked files have changes; commit or discard them first"
        return 1
    fi
    BRANCH="$(git rev-parse --abbrev-ref HEAD)"
    git pull --ff-only origin "${BRANCH}" || return 1
    require_root_version || return 1
    if [ -n "$(git status --porcelain --untracked-files=no)" ]; then
        git add semantic/go.mod semantic/go.sum || return 1
        git commit -m "semantic: require ${ROOT_MODULE} ${RELEASE_TAG}" || return 1
    fi
    # A commit from an earlier run that was never pushed is pushed now.
    if [ "$(git rev-list --count "origin/${BRANCH}..HEAD" 2>/dev/null)" != "0" ]; then
        git push origin "${BRANCH}" || return 1
    fi
    make check-go-version || return 1
    make check-semantic-tag || return 1
    # shellcheck disable=SC2162
    read -r -p "Tag ${NESTED_TAG} and push it? (y/N) " YES_NO
    if [ "${YES_NO}" != "y" ]; then
        echo "Not tagged. ./release.bash --nested does this later."
        return 0
    fi
    if git rev-parse -q --verify "refs/tags/${NESTED_TAG}" >/dev/null; then
        if [ "$(git rev-list -n1 "${NESTED_TAG}")" != "$(git rev-parse HEAD)" ]; then
            echo "error: ${NESTED_TAG} exists here at another commit than HEAD; delete it (git tag -d ${NESTED_TAG}) and run again"
            return 1
        fi
    else
        git tag "${NESTED_TAG}" || return 1
    fi
    git push origin "${NESTED_TAG}" || return 1
    wait_for_proxy "${NESTED_MODULE}" "${RELEASE_TAG}"
    echo "Installable: go install ${NESTED_MODULE}/cmd/kb@${RELEASE_TAG}"
}

if [ "${NESTED_ONLY}" = "1" ]; then
    if [ "${HAS_NESTED}" != "1" ]; then
        echo "error: there is no semantic/ module here"
        exit 1
    fi
    release_nested
    exit $?
fi

echo "tag: ${RELEASE_TAG}, notes:"
jq -r .releaseNotes codemeta.json >release_notes.tmp
cat release_notes.tmp

#
# Generate checksums for distribution zip files
#
CHECKSUM_FILE="${REPO_ID}-${RELEASE_TAG}-checksums.txt"
if command -v sha256sum >/dev/null 2>&1; then
    sha256sum dist/*.zip | sed 's|dist/||' > "dist/${CHECKSUM_FILE}"
else
    shasum -a 256 dist/*.zip | sed 's|dist/||' > "dist/${CHECKSUM_FILE}"
fi
echo "Checksums written to dist/${CHECKSUM_FILE}"

# The release is built from one known commit. Stop unless it is committed and
# pushed.
if ! make -s check-committed; then
    exit 1
fi
RELEASE_COMMIT="$(git rev-parse HEAD)"

# digest prints the SHA-256 of a file.
digest() {
    if command -v sha256sum >/dev/null 2>&1; then
        sha256sum "$1" | cut -d' ' -f1
    else
        shasum -a 256 "$1" | cut -d' ' -f1
    fi
}

# A release that already exists is resumed only if it is a draft for this commit
# (DR-0013); anything else stops the run, so a second release is never created
# and a published one is never touched.
RESUME=0
VIEW=""
if VIEW="$(gh release view "${RELEASE_TAG}" --json isDraft,targetCommitish,assets 2>/dev/null)"; then
    if [ "$(printf '%s' "${VIEW}" | jq -r .isDraft)" != "true" ]; then
        echo "error: ${RELEASE_TAG} is not a draft on GitHub; it is published and is not touched"
        if [ "${HAS_NESTED}" = "1" ]; then
            echo "       (if ${NESTED_TAG} is not tagged yet, run ./release.bash --nested)"
        fi
        exit 1
    fi
    DRAFT_TARGET="$(printf '%s' "${VIEW}" | jq -r .targetCommitish)"
    if [ "${DRAFT_TARGET}" != "${RELEASE_COMMIT}" ]; then
        echo "error: the draft for ${RELEASE_TAG} targets ${DRAFT_TARGET}, not HEAD ${RELEASE_COMMIT}; delete the draft first"
        exit 1
    fi
    RESUME=1
fi

# plan_for FILE prints what to do with one file: upload, replace or skip.
plan_for() {
    if [ "${RESUME}" != "1" ]; then
        echo upload
        return
    fi
    printf '%s' "${VIEW}" | jq -r --arg n "$(basename "$1")" --arg d "sha256:$(digest "$1")" --argjson s "$(wc -c <"$1" | tr -d ' ')" '
        ([.assets[]? | select(.name == $n)] | .[0]) as $a
        | if $a == null then "upload"
          elif $a.state != "uploaded" then "replace"
          elif ($a.digest // "") != "" then (if $a.digest == $d then "skip" else "replace" end)
          elif $a.size == $s then "skip"
          else "replace" end'
}

# The checksums file first, then the zips.
PLAN=()
TODO_COUNT=0
FILE_COUNT=0
for FILE in "dist/${CHECKSUM_FILE}" dist/*.zip; do
    ACTION="$(plan_for "${FILE}")"
    PLAN+=("${ACTION} ${FILE}")
    FILE_COUNT=$((FILE_COUNT + 1))
    [ "${ACTION}" = "skip" ] || TODO_COUNT=$((TODO_COUNT + 1))
done

if [ "${RESUME}" = "1" ]; then
    echo "Resume: the draft ${RELEASE_TAG} exists and targets ${RELEASE_COMMIT}; ${TODO_COUNT} of ${FILE_COUNT} files to upload"
else
    echo "New release: draft ${RELEASE_TAG} at ${RELEASE_COMMIT}; ${FILE_COUNT} files to upload"
fi
for LINE in "${PLAN[@]}"; do
    echo "  ${LINE%% *}: ${LINE#* }"
done

# finish says what comes after the upload: finalize the draft and, with a nested
# module, wait for it to be published and tag the nested module.
finish() {
    rm -f release_notes.tmp
    if [ "${HAS_NESTED}" = "1" ]; then
        publish_draft || {
            echo
            echo "Now finalize the draft; this script then tags the nested module (${NESTED_TAG})."
            echo
            echo "	${REPO_URL}/releases"
            echo
        }
        wait_for_publish || return 1
        release_nested
        return $?
    fi
    publish_draft && return 0
    cat <<EOT

Now goto repo release and finalize draft.

	${REPO_URL}/releases

EOT
}

# publish_draft: after the upload, offers to publish the draft with gh. Publishing
# is what makes GitHub create the tag, and it cannot be taken back, so it is asked
# once and only a y does it. Fails (nothing published) on any other answer.
publish_draft() {
    # shellcheck disable=SC2162
    read -r -p "Publish ${RELEASE_TAG} now with gh? Publishing creates the tag (y/N) " YES_NO
    if [ "${YES_NO}" != "y" ]; then
        return 1
    fi
    gh release edit "${RELEASE_TAG}" --draft=false || return 1
    echo "${RELEASE_TAG} published."
}

if [ "${DRY_RUN}" = "1" ]; then
    if [ "${HAS_NESTED}" = "1" ]; then
        print_nested_plan
    fi
    echo "dry run: nothing changed"
    exit 0
fi
if [ "${RESUME}" = "1" ] && [ "${TODO_COUNT}" = "0" ]; then
    echo "Nothing to upload: the draft holds every file."
    finish
    exit $?
fi
if [ "${RESUME}" = "1" ]; then
    PROMPT="Resume the draft release on GitHub with gh? (y/N) "
else
    PROMPT="Create the draft release on GitHub with gh? (y/N) "
fi
# shellcheck disable=SC2162
read -r -p "${PROMPT}" YES_NO
if [ "${YES_NO}" = "y" ]; then
    if [ "${RESUME}" != "1" ]; then
        echo "Pushing release ${RELEASE_TAG} to GitHub"
        gh release create "${RELEASE_TAG}" \
            --draft \
            --target "${RELEASE_COMMIT}" \
            -F release_notes.tmp \
            --generate-notes || exit 1
    fi
    echo "Uploading distribution files and checksums"
    for LINE in "${PLAN[@]}"; do
        ACTION="${LINE%% *}"
        FILE="${LINE#* }"
        case "${ACTION}" in
            skip)
                echo "  Skipped (already uploaded): ${FILE}"
                continue
                ;;
            replace) CLOBBER="--clobber" ;;
            *) CLOBBER="" ;;
        esac
        echo "  Starting upload: ${FILE}"
        # shellcheck disable=SC2086
        if ! gh release upload "${RELEASE_TAG}" "${FILE}" ${CLOBBER}; then
            echo "error: upload of ${FILE} failed; run release.bash again to resume"
            exit 1
        fi
        echo "  Completed upload: ${FILE}"
    done
    finish
    exit $?
fi
