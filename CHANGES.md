# Changes

Reconstructed for v0.0.1 through v0.0.3 from each tag's `codemeta.json`
release notes; maintained going forward.

## v0.0.35 — 2026-12-24

### Changed

- **Breaking: `kb ingest` takes `workspace` or a project's name, not a directory.** A path is a usage error (exit 2). Use
  `kb ingest NAME` for a project and `kb ingest workspace` for everything, the workspace tier's decisions included.
- **`kb ingest workspace` no longer reads `agents/tmp`**, a scratch area.
- Requires `github.com/rsdoiel/fountain` v1.0.6 and Go 1.27.5; the charm modules of the interface are upgraded.

### Added

- **Text search over the Markdown under `agents/`** (#4): `kb search /text QUESTION` (or `NAME/text`, `workspace/text`)
  searches every Markdown (`.md`, `.markdown`) and Fountain (`.spmd`, `.fountain`) file, ingested or not, one section at a
  time; `agents/tmp` is left out. A plain question matches any of its
  content words, stemmed; FTS5 syntax runs as written. A hit names the file and section and shows an excerpt labelled
  `[unreviewed excerpt]`. No other search includes it. `kb ingest workspace` or `kb ingest NAME` fills the index, which is
  not exported or merged.
- **`kb project NAME` opens that project in the interface** (#8).
- **`Q` quits the interface from any screen.** While text is being typed it is a capital Q. An edit on the diff screen is
  saved as `NAME.edited` first, as with Ctrl-C.
- **The Plans tab lists plans and designs that are not records** (#7): the Markdown files under `design/` and `plans/`, marked
  "not a record". Enter reads one and `e` edits it; nothing is ingested. Record files (`DS-`, `PL-`) waiting for ingest are
  still counted above the list.

### Fixed

- **An edit in the interface is no longer lost** (#6). `n`, `q`, Esc and Ctrl-C on the diff screen, a failed write and a
  failed editor now save your version beside the file as `NAME.edited`. A second one is `NAME-2.edited`; an earlier one is
  not overwritten. The "no changes" message names the wait flag a GUI editor needs.
- **A summary you wrote and did not approve is no longer lost.** Leaving it, quitting, a failed editor and a second edit
  left unchanged now save it beside the document as `NAME.section-ID.edited`.

### Upgrading

- Change any script or note that passes `kb ingest` a directory to a project's name or `workspace`.
- Run `kb ingest workspace` once to fill the text index.

## v0.0.34 — 2026-12-07

### Added

- **`kb ingest` takes a project name or `workspace`** (knowledge DR-0102). `kb ingest NAME` reads `agents/projects/NAME` and
  `kb ingest workspace` the whole `agents/` tree, from anywhere in the workspace; a project name wins over a directory of the
  same name. Both also ingest the markdown files under `notes/` as documents, counted on a `notes:` line (`notes` with `--json`).
  A directory argument reads records only.
- **The interface marks what is not ingested** (#5): `name (+3)` on the project list, `Records (12 +2)` on a project's tabs, and
  a line above the list naming the key. `i` on any of a project's tabs runs `kb ingest NAME`, `I` on the project list runs
  `kb ingest workspace`. The result reports statuses that came from files and concepts created.
- **Tab and Right, Shift+Tab and Left, step through a project's tabs**, wrapping.

### Changed

- **Projects are listed alphabetically, ignoring case**, in `kb project list` and the interface.
- **The top menu's Ingest ingests the workspace at once**, with no plan screen, as `I` does. `ingest` typed on the interface's
  command line still shows a plan first.
- Requires `github.com/rsdoiel/fountain` v1.0.5.

### Removed

- **Semantic search** (the preview), which now continues as the separate `semantic` experiment: `kb search -semantic`,
  `-hybrid` and `-min-score`, `kb embed`, `kb model`, the interface's search-mode toggle, and the nested
  `github.com/rsdoiel/knowledge/semantic` module. Plain `kb search` is unchanged.

### Upgrading

- **`kb ingest` reads only the workspace's `agents/` tree.** A directory outside it is a usage error (exit 2), so records kept
  elsewhere (for example `PROJECT/decisions`) must move under `agents/` before they can be ingested.
- `kb ingest NAME` and `kb ingest workspace` add notes to the document review queue; the first run may add many. Preview with
  `--dry-run`.
- The removed options and verbs are now usage errors (exit 2).
- `kb` no longer uses `agents/knowledge.vectors.db`, `agents/models/` or the models in your user data directory
  (`kb/models`). Delete them by hand if you do not want them. `kb init` no longer adds `.gitignore` lines for them, and its
  `--json` output has no `gitignore_added`.
- Go programs that import `knowledge` lose the exported embedding, chunking and vector functions.
- Releases have one tag again; earlier `semantic/vX.Y.Z` tags remain.

## v0.0.33 — 2026-11-29

### Additional Changes

- **update release.bash** after much debugging got a simplified release.bash working

### Added

- **Edit a record, a plan or a note from the interface.** `e` on a proposed record (the Records screens and tab, the Plans tab, or
  while reading it in the built-in viewer) and on a note (the Notes tab) copies the file to a draft, runs `$VISUAL` or `$EDITOR`
  on the draft with the interface suspended, checks it, and shows a diff; `y` writes it to the file and ingests it again, `e`
  opens the editor on the draft once more, and `n`, `q` or Esc discard it. A record's draft must still parse and keep its id, uuid,
  project, kind and status (a status moves only with `s`, at a terminal); a note's frontmatter, if it has any, must still parse.
  If the file changed while the editor was open nothing is overwritten: the draft is saved beside it as `NAME.edited`, which ingest
  never reads, and the screen says so. Only a proposed record is edited; accepted, superseded, rejected and cancelled ones are
  refused (supersede an accepted record instead). Tests: `recordedit_test.go`, `tui_recordedit_test.go`.
- **Plans and Notes tabs on a project.** A project's tabs are now Observations, Concepts, Records, Plans and Notes (`o`, `c`, `r`,
  `p`, `N`). Plans lists the project's designs and plans, which are records, so Enter, `s`, `e`, `u`, `l` and `d` work as on the Records
  tab. Notes lists its documents under `notes/`; Enter reads one and `e` edits it. Both read the database, so a file on disk that is
  not in it, or has changed since, is counted at the top of the tab and `i` ingests it (the design and plans directories as `kb ingest`
  does, each note as `kb document ingest` does). Opening a tab writes nothing. The tab strip uses tighter separators, then short
  names, so five tabs fit in 80 columns. Tests: `tui_plans_notes_test.go`.
- **`release.bash` publishes the draft with `gh`.** After the upload it asks once whether to publish the draft release
  (`gh release edit --draft=false`), and on `y` goes straight on to require the new version in `semantic/go.mod` and tag the nested
  module. Any other answer leaves the draft alone and waits for you to publish it, as before. Test: `TestReleasePublishesDraftWithGh`.

### Changed

- **`u` (supersede) and `l` (link) choose the other record from a list.** A filterable list of records replaces typing a reference:
  `/` filters by reference or title, Enter chooses, `a` widens a link's list from the record's own tier to every scope, and a full
  reference typed into the filter still reaches a record that is not listed. `u` first asks whether the replaced record becomes
  superseded or keeps its status (`kb record supersede --partial`); a record that already has links is asked by `l` whether to add one
  or remove one (`kb record relates-to --remove`), and remove lists only the links the record's own file holds. The writes are the
  commands' own functions, so the refusals and exit codes are unchanged. Tests: `tui_picker_test.go`.
- **The tab legends read `o c r p N tabs`**, and the Records legends gain `e edit`; on an 80-column terminal the longer legend
  shortens `status`, `supersede` and `delete` to `stat`, `super` and `del`, as the legend already does when it is tight.

## v0.0.32 — 2026-11-20

### Added

- **Designs and plans are records** (knowledge DR-0096). `kb record new --kind design` writes a design brief as `design/DS-NNNN-slug.md`
  and `--kind plan` a plan as `plans/PL-NNNN-slug.md`, each with its own id prefix and its own numbers, status `proposed`, and the same
  gate on acceptance as a decision: only a person at a terminal accepts one (`kb record set-status`). References are `project/DS-0001`
  and `project/PL-0001` beside `project/DR-0096`; `DR-` and bare numbers still mean a decision. `kb ingest` reads `DS-` and `PL-` files
  in a project's `design/` and `plans/` directories and leaves every other file there alone, and `relates_to`, `supersedes`, search,
  export, import and merge work on them as on a decision. They belong to a project, not to the workspace tier. No schema change.
  A design file edited by hand can still say `status: accepted`; `kb` gates `set-status`, not the file (as for a decision record).

### Fixed

- **The release archives held a stray `agents/knowledge.db`.** `make release` copied the whole `agents/` directory into every zip, and `kb`
  leaves an empty database there whenever it runs in the repository. Only `agents/skills/` is copied now, and a new `make check-dist`,
  run by `make release` before it reports ready, fails when any zip holds a file outside the allowed list (the program, the manual
  pages, the project's documents, the skills). `makefile_dist_test.go` covers both. Earlier archives may hold the same empty database;
  they were not checked.
- **Security: `kb record new --project NAME` no longer writes outside the project directory.** NAME was joined into the file's path as
  it was typed, so `--project ../../../x` (or `..`, `a/b`) wrote the record, a design or a plan outside `agents/projects`, and outside the
  workspace for enough `..`. A project name that is a path is now a usage error (exit 2) and nothing is written; the interface refuses the same
  name when it runs `index` or `record fmt` for a scope. The flaw is in v0.0.31 and earlier; it needed a caller who chose the project name
  (an agent, or a script passing untrusted text). `kb project add` still accepts such a name; see the release report.
- **A document is found by `kb search` as soon as it is ingested.** Until now a document was searchable only after one of its
  summaries was reviewed, so a freshly ingested file could not be found even by its exact title. Ingest now writes one search
  entry per document holding its title, its front-matter `description` and its section headings (knowledge DR-0091 item 4,
  corrected by DR-0092). All of it is the author's own text; a drafted summary and a section's body are still never searched. The
  entry is in the `documents` group of `kb search` and its hits carry the document's path and checksum.
- A `description` is now stored on the document row (`documents.description`, added to an existing database on open) and travels
  in `kb export`, `kb import` and `kb merge` (the export field is omitted when empty). A document ingested before this release
  gets its description, and its search entry, from its next `kb ingest`, though its file has not changed; a database made by
  merge or import builds the entries when it is opened.
- **The document entry is embedded.** `kb embed` embeds it and `kb search -semantic` and `-hybrid` find a document by meaning from the moment it is
  ingested (DR-0092's open question, decided 2026-11-20). A document with reviewed summaries lists both the entry and the summaries as hits. Run
  `kb embed` once to index the entries of documents already ingested.
- **`kb record show`, `relates-to` and the other record verbs say when a record's file is on disk but not ingested** (`DR-0013 is on disk
  (agents/decisions/0013-....md) but not ingested; run kb ingest agents/decisions`), instead of the same "no record" as for a record that does not
  exist. The exit code stays 1.

### Changed

- **Building from source needs Go 1.27.4 or later** (was 1.27.3): `go.mod`, `semantic/go.mod`, `go.work`, `codemeta.json`, README and INSTALL agree.
  Go 1.27.4 fixes GO-2026-6859 (an HTTP/1 server crash in `net/http`); `kb` runs no HTTP server, so it was not exposed, but `govulncheck` flags
  the standard library of an older toolchain.
- **The documentation is a Markdown site as well as an HTML one** (BonBon, cmarkbrowser). Every page is also published as `.md`, with
  `/.well-known/toc.opml` (`toc.bash`), `index.md` (a copy of the README), `.nojekyll`, and a `<link rel="alternate" type="text/markdown">`
  in each HTML page; `website.mak` lists the pages in `PAGE_ORDER` and `site_test.go` keeps the list, the links, the table of contents and
  the built files in step. `links-to-html.lua` rewrites only relative links to the site's own pages. A link in the user manual to a file
  that is not in this repository was removed.
- **The manual page sources start with YAML front matter** (`title`, `section`, `header`, `footer`, `date`, `author`), not a pandoc `%`
  title block; `make man` renders the same pages. `kb-version.1.html` is now built.
- Third-party modules refreshed, including `github.com/rsdoiel/fountain` v1.0.4 (the root and `semantic` modules).
- `release.bash` and `release.ps1` follow workspace DR-0012 and resume an interrupted draft release (DR-0013); the
  Makefile has the DR-0012 flow.

## v0.0.31 — 2026-11-09

### Changed

- **An error is also written to standard output under `--json`** (workspace DR-0011). The plain `kb: message` line stays on
  standard error in both modes, as in text mode. In JSON mode the same failure is also the object
  `{"error": "...", "class": "no_input", "code": 66}` on standard output, so standard output is always valid JSON. **A script
  that read the JSON error from standard error must read standard output instead**; standard error is now plain text in every
  mode. A command that printed a result before it failed (`ingest`, `source check-retractions`) leaves the result and then the
  error object on standard output. Warnings and notes are plain text on standard error only. Text mode is unchanged. The usage
  page is no longer printed after an unknown verb under `--json`.

### Added

- **`kb record relates-to REF TARGET [--remove]`** adds (or removes) a `relates_to` link in the citing record's file and in
  the database together, as `supersede` does for a replacement, so a cross-reference no longer needs a hand edit of the
  frontmatter. Only REF's file changes; a target in another tier is written as `project:ID` or `workspace:ID`. Repeating
  it changes nothing, removing a link that is not there is exit 1, relating a record to itself is exit 2.
- **`l` links the selected record to another in the interface** (the Records screen and a project's Records tab), by the
  command's own function: you type which record (the scope is filled in), the field refuses itself and a record that is not
  there, and only the selected record's file and the database are written.
- **A bulk command writes one error object per failed item under `--json`** (workspace DR-0011): `ingest` and `index --all`
  follow the summary with an object for each record or corpus that failed, each with its own class, in place of one object
  for the run. The plain stderr line is still the one count line. The audit found no other verb that wrote an error or a
  warning to standard output under `--json`.
- **`kb version` and `kb license`** are verbs, as well as the `-version` and `-license` options, for the habit of `go version`.
  They print the same text, open no database and work anywhere, and refuse `--db`. Under `--json` they print
  `{"name", "version", "release_hash"}` and `{"license"}`. The manual page is `kb-version(1)`, which `license` shares.
- **`kb search -hybrid` widens its words half when the typed words find little** (DR-0094). A TERM of plain words that finds fewer
  than three rows there is also searched for any of its words of four letters or more; that re-ranks rows found by meaning and adds
  none, and a TERM in FTS5 syntax is never rewritten. With the words half as typed, a sentence-length question matched `-semantic`
  because every word had to match; widened, it ranked better on a drafted and a paraphrased set and about the same on a larger one.
- **The gomlx stack in `semantic/` is at its latest releases** (gomlx v0.28.29, compute v0.1.25, go-xla v0.4.25, compute-onnx
  v0.1.24, onnx-gomlx v0.5.26, go-huggingface v0.4.27; hugot has no release after v0.8.5). The first index of 947 rows on a Pi 5
  takes the same 15 minutes and peaks at 905 MB, against 1,190 MB before.

### Fixed

- **`kb completion SHELL -install` exited 74 when a file stood where the script's directory must go;** it is 73 (cant_create), as
  its manual page says. Tests in `completionexit_test.go`, which also prove the page's 66 (no home directory) and 74 (a startup
  file that cannot be written).
- **The exit-status check now covers every manual page** (`concept`, `record`, `check-db`, `stats`, `story`, `completion`,
  `document`, `verbs`, `version` joined the thirteen written for v0.0.28), with cases added for `check-db` not in sync,
  `story timeline` of an unknown project, and `stats` and `concept show` with no workspace.
- **An unknown verb was reported as a missing workspace.** `kb version` (before it existed) outside a workspace said "no
  agents/knowledge.db here" and exited 66, and with `--db` it created that database. The verb is now checked before the
  workspace: exit 2, and nothing is made. An unknown help topic and `kb UNKNOWN -h` now use the error object under `--json` too.

## v0.0.30 — 2026-11-01

A prerelease: observations can be drafted for a person to review. Decision: DR-0090; plan:
`agents/projects/knowledge/plans/observation-draft-then-promote-plan.md` (K0 to K8). Not run under the race detector.

A model such as harvey can record what it thinks is worth keeping without that reaching a later prompt. A draft is stored
with a status, who drafted it and an optional confidence, and stays out of search and recall until a person promotes it
at a terminal.

### Added

- **`kb observation add --draft --by WHO [--confidence N]`** records a draft (`--json` prints `{"id": N, "status": "drafted"}`).
  `--by` and `--confidence` without `--draft`, a blank or multi-line `--by`, a confidence outside 0 to 1, and `--source-doi`
  with `--draft` are exit 2 and write nothing.
- **`kb observation list --status reviewed|drafted|all`**; the default stays reviewed, which is what harvey's fallback reads.
  JSON rows gain `Status`, `GeneratedBy` and `Confidence`. `observation show` reports the drafter.
- **`kb observation review list [--project P]` and `review promote ID`.** Promote exits 2 unless standard input and output are
  a terminal (DR-0070), checked before the id is looked up; not a draft or no such id is exit 1. A draft is rejected with
  `observation delete`, which needs no terminal.
- **`kb stats` counts drafts** (`observation_drafts`); the `observations` row, the per-project counts and the
  `observation_concepts` and `observation_sources` link counts count reviewed observations only.
- **Library:** `AddObservationDraft`, `PromoteObservation`, `ObservationReviewQueue`, `ObservationsByStatus`; `Observation`
  gains `Status`, `GeneratedBy` and `Confidence`.

### Changed

- **A draft is hidden everywhere an observation is read:** `kb search`, `kb concept recall` and `RecallByText`, retrieval,
  `kb concept show`, `kb summary`, the Markdown view, scoped search (a project's concepts and sources and their spans) and the
  semantic index (which is built from the search index). `observation_sites_test.go` lists every file that reads the
  observations table and fails when a new one appears without a decision.
- **Updating a draft gives a draft** by the same drafter, with no confidence; updating a reviewed observation gives a reviewed
  one. A draft that a newer observation supersedes leaves the review queue and `list --status drafted`.
- **Drafts travel as `observation_draft`** in `kb export`, `import`, `merge` and `check-db`. A reviewed observation exports
  exactly as before. Importing an observation that the database holds as a draft promotes it; a draft never downgrades a
  reviewed row; a merge that meets a draft and the reviewed copy keeps reviewed; a status difference is drift.
- **The database gains `status`, `generated_by` and `confidence`** on `observations` on first open; every existing row is
  `reviewed`.

### Known limits

- **A concept or source that only a draft links still travels** as an ordinary row, and a kb that predates this release
  imports it and finds it in `kb search`. The draft's text and its links do not travel (v0.0.29 skips them, exit 0, checked).
- A draft's concept and source links are counted by `concepts_without_links` and `sources_without_links`, so a concept that only
  a draft links is not reported as an orphan.
- Not run under the race detector (macmini-rd.local was offline); the suite passes without `-race` on a Raspberry Pi 5.

## v0.0.29 — 2026-10-29

Offline semantic search (preview).

Plan: `agents/projects/knowledge/plans/semantic-search-plan.md`; decisions DR-0088 and DR-0089. A separate semantic build of `kb`
(`make semantic`, Go 1.27, pure Go, about 33 MB against 21 MB) finds rows by meaning, offline. The plain `kb` registers no embedder
and behaves as before; `kb search TERM` output is byte-identical (a golden-file test proves it).

### Added

- **`kb search -semantic TERM` and `-hybrid TERM`, with `-min-score N`.** Rows are ranked by their best 400-character passage and
  shown with the score and the passage; `-hybrid` fuses the words ranking with it (a row both found comes first, `via both|words|meaning`
  in the output). `SCOPE/KIND` works as before; only records, observations, concepts and documents are embedded, so `/sources` and
  `/projects` are exit 2. At most 50 rows, grouped by kind with counts over everything above the cutoff; `-json` adds `mode`,
  `min_score`, `score`, `chunk` and `via`. The default cutoff is 0.35, set from the labelled query set. Exits: 1 nothing above the
  cutoff, 2 a build without the feature, 65 an index built by another model, 66 no model or index, 75 an index being built.
- **`kb model install|fetch|list`** puts the embedding model (all-MiniLM-L6-v2, Apache-2.0, about 87 MB, pinned to a Hugging Face
  revision and checked against recorded SHA-256 sums) in the workspace's `agents/models/` or the user's data directory; `fetch` is the only
  code in `kb` that uses the network, and only when run. `install PATH` works offline.
- **`kb embed`** builds and refreshes the index (`-status`, `-rebuild`); interruptible and resumable, one writer at a time. Verbs that
  write rows update the index for them when one exists (at most 25 rows; the interface's own edits and `merge`, `import` and `check-db`
  leave it to `kb embed`).
- **`kb init`** adds `agents/models/` and `agents/knowledge.vectors.db` to `.gitignore` in a git work tree.
- **The interface:** `Tab` in the search prompt cycles words, meaning, both; hidden in the plain build. It calls the same function as
  `kb search`, so the two agree.
- **Library:** `Embedder`, `RegisterEmbedder`, `Chunk`, `Vectors` (the sidecar), `EmbedIndex`, `SemanticSearch`, `FuseRankings`,
  `LexicalRanking`, `HitsFor`, `EmbedStatus`, and `semantic.NewHugot` in the nested module. The root module has no embedding dependency.
- **`internal/evalset`** and `semantic/eval_test.go`: 34 labelled queries and a harness that reports recall at 5 and 10 and mean
  reciprocal rank for lexical, semantic and hybrid, and guards the measured numbers.

### Changed

- **Building from source needs Go 1.27.3 or later** (was 1.26.4): the root `go.mod`, `codemeta.json`, README and INSTALL agree with the
  nested module, whose embedding library requires it. Released binaries are unaffected.

### Measured (Raspberry Pi 5, 4 cores, 16 GB; a copy of this workspace's database, 893 rows, 4,137 passages)

- First index 14 to 17 minutes (about 5 passages a second), up to 875 MB resident; a repeat run 146 ms; a search about 0.5 s. On a Mac Mini (macOS arm64) the first index takes 5 minutes 37 seconds, up to 1.0 GB resident, a search 0.2 s.
- On the 34 labelled queries (written and labelled by the model that wrote the search, and corrected once after the author looked over
  where it disagreed, so indicative): plain search recall@10 0.15, MRR 0.11; `-semantic` 0.88 and 0.82; `-hybrid` about the same as
  `-semantic`. 400-character passages beat 200 and 800 on recall@10 and MRR, re-measured on the corrected labels (800 is 0.03 better at recall@5).
- `-hybrid` does not rank better than `-semantic` on this set; it keeps exact-word matches inside a search by meaning.

### Known limits

- A preview: the labelled set was written by the model that wrote the search (the author reviewed and corrected it), and the figures above come from one corpus.
- The first index is slow on a Pi (about 16 minutes), with the pure-Go matmul fix from gomlx/compute #44 (tagged v0.1.16). The pure-Go
  backend keeps one compiled executable per input shape; the embedder replaces its session every four new shapes to bound memory
  (kb observations 537 and 540; Hugot issue #154).
- The release archives do not yet include the semantic build; build it from source (INSTALL.md).
- Run for real on linux/arm64 (Raspberry Pi 5) and macOS arm64 (Mac Mini). Built for linux/macOS amd64 and Windows amd64/arm64 but not run there.
- The nested module is tagged `semantic/v0.0.29`, the same number as the root: `go install github.com/rsdoiel/knowledge/semantic/cmd/kb@semantic/v0.0.29`.

## v0.0.28 — 2026-10-28

An exit status and manual page release. Plan: `agents/projects/knowledge/plans/release-plan-v0.0.28.md`. It
carries out workspace DR-0003's rule that a tool documents the codes it can return under EXIT STATUS in its
manual, and it goes out ahead of the offline semantic search work (DR-0088, DR-0089).

### Fixed

- **An unreadable database file exited 74 (io) instead of 77 (no_permission).** SQLite reports a file the
  operating system refused as "unable to open database file" and the driver gives no errno, so the error fell
  to io with every other SQLite failure. `knowledge.Open` now tries the file with the OS when SQLite cannot open
  it and joins the permission error, so `errors.Is(err, fs.ErrPermission)` holds for harvey and Foul Papers as
  well, and `kb` exits 77 as it already did for an unreadable import file or a read-only directory. Found while
  documenting the exit codes; tests `TestVerbs_UnreadableDatabaseIsExit77` and
  `TestOpen_UnreadableDatabaseIsAPermissionError`, red first.

### Changed

- **Every manual page has an EXIT STATUS and a SEE ALSO section.** Thirteen pages had no EXIT STATUS (`export`,
  `import`, `index`, `ingest`, `init`, `link`, `merge`, `observation`, `project`, `search`, `source`, `unlink`
  and `topics`) and five had no SEE ALSO (`ingest`, `index`, `init`, `record`, `topics`). Each page lists the
  codes it returns and links `kb(1)` for the table; a verb that handles a file of its own (`export`, `import`,
  `merge`, `index`, `ingest`, `init`) also lists the file classes (65, 66, 73, 74, 77). The sentences that
  carried a code list in prose (`export`, `import`, `merge`) are replaced by the section.
- **`kb(1)` EXIT STATUS** says what 73 is: `merge -out` already existing; `export -out` in a missing directory or
  naming a directory; `init` or `record new` under a path that is a file; `index` where `index.md` cannot be
  created. `export -out` onto an existing file replaces it and `init` on an existing workspace is 0, neither is
  73. 77 names the database and record files; 78 is stated as unused (`kb` reads no configuration file, only the
  `KB_*` variables). `kb-record(1)` lists 73 for `record new`.

### Added (tests)

- `cmd/kb/manpages_exitstatus_test.go`: every page has EXIT STATUS and SEE ALSO; no page names a code outside the
  DR-0003 table; and for the thirteen pages written here, a code a page names is provoked by a verb test and a
  class a test provokes is on the page (75, which needs a second writer, is exempt; 65, 66, 74 and 77 are listed
  only for the file-handling verbs). The older pages (`concept`, `record`, `check-db`, `stats`, `story`,
  `completion`, `document`) are not yet held to the second rule.
- Provoked cases the tables lacked: `unlink` (it had none), `observation delete` and `project delete` while in
  use, `export` 74 and 77, `index` 73 and 77, `ingest` 77, an unreadable database, and 25 usage cases across
  `link`, `unlink`, `project`, `observation`, `source`, `search`, `export`, `import`, `merge`, `ingest`, `index`,
  `init` and `help`. The case tables in `exitcodes_verbs_test.go` are package variables so the page check can read
  them; usage cases run without a terminal, so an incomplete command is the usage error it should be and does not
  open the interface when the suite is run from one.
- The skills are pinned to 0.0.28 (the minimum `kb` they need stays 0.0.19; nothing in them depends on this
  release).

Known: `TestBinary_TUIIngestPlanThenApplyOnATerminal` and `TestBinary_TUIDeleteAProjectByTypingItsName` time out
at 10 seconds on a Raspberry Pi 5, also on a clean `main`; cause not investigated.

## v0.0.27 — 2026-10-25

A bug fix release. Plan: `agents/projects/knowledge/plans/release-plan-v0.0.27.md`. Decision: DR-0087 (accepted),
refining the "left as they are" paragraph of DR-0046.

### Fixed

- **A gist could not be written and checked in the terminal interface.** Documents → Review queue opened the
  editor on the whole document's text for a gist, so the saved summary was the document with the author's words
  somewhere in it, and the review screen showed only its first four lines, hiding the edit. Both editors (the
  external one and the built-in text area) now start empty, or as the draft when `e` writes one again, and show the
  section's text for reference: below a `# ---- source text` line in the file, which is dropped on the way back,
  or under the text area. The review shows the whole summary in a scrollable pane (`Tab` moves `j` and `k` between
  summary and source). The debug log records `tui_summary_editor_done`, `tui_summary_notice`, `tui_summary_draft`
  and `tui_summary_promote`. Found on document 9 of the author's database.
- **`kb document tag` linked a concept a second time** when the first link was hard-wrapped over lines
  (`[[deterministic<newline>output]]`). The check for an existing link now joins the name's words with `\s+`. It
  also applies to `kb document fuzzy-tag`.
- **A source title could hold a newline or an escape character.** `AddSource` now makes a title one line (every
  run of whitespace becomes one space) and refuses a control character, exit 2, as a blank title was. A title
  already stored, and one read by `kb import`, are not rewritten. `source add --json` reports the title as stored.
- **A wikilink or keyword `CleanName` refuses was dropped without a word on document ingest.** The result gains
  `TagWarnings` (`tag_warnings` with `--json`) and the text output a `tag warning:` line; the exit stays 0, and an
  unchanged file is not reported again.
- **Manual pages.** `MAN_PAGES_1` is built from `KB_TOPICS` and not from a glob over the `.1.md` files, so a missing
  source file can no longer drop a page from `make man` and `make install` while the build succeeds; the section 3
  and 7 lists use `$(wildcard)` and print no `ls` errors; a dead rule is gone. `kb(1)` SEE ALSO named 16 of the 21
  pages and names all; `kb-project(1)` pointed at a `kb-format(1)` page that does not exist. Tests:
  `TestMakefile_*` and `TestManPages_KbSeeAlsoListsEveryPage`. `TestManPages_DoNotPointAtTODO` had never checked
  `kb(1)` (its help topic name was wrong) and now does.

- **The skills no longer carry compiled scripts.** Each skill still had `scripts/compiled.bash` and
  `compiled.ps1` (workspace DR-0008 ended compiling skills on 2026-10-23), and `make install-skills` copied them to
  every install. The six files are deleted, and `TestSkills_EachIsCompleteAndPinnedToThisRelease` now fails if a skill
  has a `scripts/` directory.

### Upgrade note

A script that passed a `source add` title with a newline or a tab now gets it on one line; one that passed a control
character now gets exit 2. A program that decodes the `document ingest` JSON strictly must allow `tag_warnings`.

### Checked and not changed

`kb search -- -x` searches for `-x`: DR-0046's note that it did not was out of date (fixed in `b2d33b4`, pinned by
`TestSearch_DoubleDashSearchesADashLeadingTerm`). A help audit found every flag in every help topic accepted by the
code (144 synopsis flags probed) and every verb-table subverb in its synopsis.

## v0.0.26 — 2026-10-20

### Changed

- **The story verbs are faster on long works.** `StoryTimeline` and `WhoKnows` asked "is this reachable?" with a walk of
  the whole order graph for every row; they now look for a direct edge first. At 3000 scenes `story timeline` takes
  2.2 s (was 13.9 s) and `who-knows` 4.4 s (was 16.0 s); the answers are unchanged. `KB_SCALE=300,1000,3000 go test
  -run TestScale_StoryVerbs -v` times them.
- **`unknown-fact` no longer asks the typo question about a figure** (DR-0086, refining DR-0083 item 7). Two facts of
  at least 12 characters whose one edit is a digit (`41 coins`, `42 coins`; a digit added or dropped too) are now
  reported as `fact-number-differs`, asking whether it is the same figure or a continuity slip. Any other one-edit
  pair, a digit swapped for a letter included, stays `unknown-fact`.

## v0.0.25 — 2026-10-19

Plan: `agents/projects/knowledge/plans/release-plan-v0.0.25.md`.

### Added

- **Several scenes in one Markdown file** (DR-0082, extending DR-0075 and DR-0078). A Markdown heading with a
  scene id is a scene and a story event: `## The fire {#12A}`, or `id=12A` in a story comment on the line after
  the heading, `<!-- story: id=12A; story_time=1969-10-29; pov=Anna -->`, or both (the comment wins if they
  differ). The comment takes the same keys as a Fountain boneyard and is left out of the section's text. A
  heading without an id stays an ordinary section. The file's front matter `pov`, `place`, `status` and
  `characters` are defaults for every scene; a scene's comment overrides them field by field, and a list there
  replaces the front matter list. A file with no scene id is still one event from its front matter. Library:
  `ParseStoryComment`; `DocumentSection.SceneID` and `.Story` now fill for Markdown. A worked chapter is
  `testdata/markdown-chapter.md`.
- **`kb story check` reports Markdown scene problems**, all advisory: `scene-comment-no-id`,
  `scene-id-disagreement`, `scene-id-repeated`, `scene-comment-syntax`, `fountain-style-heading` (a heading
  ending `#12A#`, which is text in Markdown, once per file) and `front-matter-ignored` (front matter `event` or
  `story_time` in a file with scene ids).

- **What characters learn and know** (DR-0083, partly superseding DR-0075 item 9). Two story keys, `learns` and `knows`,
  each a list of `"Character: fact"`: `learns` says the character finds the fact out in this scene, `knows` that the
  character already knew it and the scene relies on it. In front matter they are YAML lists; in a Fountain boneyard or
  a Markdown story comment the key repeats once per fact, so a fact may hold a comma. A fact is the same fact whatever
  its case or spacing. A derived table `story_knowledge` holds them with each event; like `story_events` it does not
  travel on export, import, merge or `check-db` and is rebuilt by ingest. In a Markdown file with scene ids the front
  matter `learns` and `knows` are ignored (warned), as `event` and `story_time` are.
  - `kb story who-knows CHARACTER [SCENE] --project P`: what the character learns, in story order, up to and including
    a scene (a scene number or an event label). Facts learned only in scenes whose order against SCENE is not
    established are listed apart, never guessed. `kb story who-learns FACT --project P`: who learns a fact, and where.
    The scene is positional (DR-0075 had `--at`). Library: `WhoKnows`, `WhoLearns`, `KnownFact`, `WhoKnowsResult`,
    `Learner`, `ErrAmbiguousScene`, `ParseKnowledgeItem`, `FactKey`.
  - Three advisory `kb story check` kinds: `knowledge-before-learned` (a knows whose every learning scene is later; a
    knows with no learns is backstory), `unknown-fact` (two facts of at least 12 characters one edit apart) and
    `late-source` (a source cited with the relationship `evidence`, published after the end of an event in the
    document; make one with `kb source link --document ID SOURCE_ID --relationship evidence`).

- **Provenance** (knowledge DR-0080 and DR-0081, with the design in `agents/projects/knowledge/design/provenance-design.md`).
  Documents and decision records can cite sources as observations always could, a hit says what supports it, and
  sources are searchable.
  - **Citations.** New tables `document_sources` and `record_sources`, and `source_version` and `source_hash` on
    `observation_sources` (which version of the work was read, and its content hash then). A document or a record
    lists what it cites in an optional `sources:` front matter key: a bare DOI, an absolute URL, or `source:ID`.
    Ingest links them, re-deriving the links on every ingest, a skipped one included; an entry that is none of the
    three (a pasted `doi:` or `doi.org` prefix included) is a warning, never a failure. A file with the key manages
    the `cited` links it made (`sources: []` clears them); one without it manages none. `kb source link` takes
    `--document DOC_ID` or `--record REF` as well as an observation id, with `--version` and `--hash`; `kb unlink
    source` takes `--document` and `--record`; `kb source list` and `show` say what cites each source; `kb source
    remove` refuses a source any kind still cites. The tables travel on merge, export, import and `check-db`, which
    now report sixteen tables. Library: `LinkDocumentSource`, `LinkRecordSource`, `LinkObservationSourceAt`,
    `DocumentSources`, `RecordSources`, `ObservationSourceLinks`, `SourceCitations`, `UnlinkDocumentSource`,
    `UnlinkRecordSource`, `ParseSourceRefs`, `SyncDocumentSources`, `SyncRecordSources`.
  - **`observations.source_doi` is no longer written.** `AddObservationWithSource` (and `kb observation add
    --source-doi`) finds or makes the source for the DOI, normalising a pasted `doi:` or `doi.org` prefix, and links
    it; a malformed DOI writes nothing. The column is still read and exported, so older exports import.
  - **A hit says what supports it.** `KBSearchResult` and the recall hit embed `HitProvenance`: `Sources` (each
    cited work with its identifier, version, rights, retraction state, relationship, and the version and hash read),
    `Material` (the file a document or record came from) and `Retracted`, filled in a fixed number of queries per
    page. `KBSearchResult` is no longer comparable with `==`. `kb search`, `kb concept recall` and the interface end a
    hit that cites a retracted work with `[retracted source: TITLE]`; `--json` carries `sources`, `material` and
    `retracted`. A retraction is reported and never changes the ranking.
  - **Sources are searchable** (amends DR-0013). `kb_fts` holds a row per source (title, authors, publisher,
    identifier), `sources` is a search kind (`kb search /sources TERM`, `harvey/sources TERM`) scoped to the
    sources a project's observations, documents and records cite, and a source hit lists the projects that cite
    it. `Open` indexes the sources of an older database.

### Changed

- **The interface runs on the Bubble Tea v2 stack** (DR-0084; Bubble Tea 2.1, Bubbles 2.2, Lip Gloss 2.0). The old
  library asked the terminal for its colours before any of `kb` ran and waited up to five seconds for an answer, so on
  a terminal that never replied (some multiplexers, serial consoles, over a slow link) the first screen came five
  seconds late. The first screen now draws at once (0.03 s on a terminal that does not answer); `kb` asks for the
  background colour in the background and switches the lists to the light colours if the terminal says it is light.
  Behaviour is unchanged: every key, screen and legend is as before. `termenv` is no longer a dependency. The terminal
  tests read an emulated screen, because the new renderer redraws only what changed.

- **`kb concept suggest` ranks by damped frequency and groups variants by stem** (DR-0085; partly supersedes DR-0028 and
  DR-0034). The score is `(1 + ln occurrences) x idf`; it was `occurrences x idf`, which put function words first. On the
  workspace database the old top ten was `one`, `database`, `file`, `workspace`, `already`, `harvey`, `scene`, `two`, `change`,
  `every`; the new first ten are `sensor`, `sitemap`, `css`, `prismml-eng`, `chunk`, `scene`, `element`, `pagefind`, `distance`,
  `feed`. Numbers, ordinals and common adverbs (`one`, `first`, `also`, `already`, `every`, `never`) join the stoplist, which the
  frontmatter keyword scorer shares. Variants are grouped only when they are forms of one word: `change` is no longer grouped with
  `chance` and `charge`, nor `context` with `content`. A typo no longer merges into its correct word in `suggest` (the near-existing
  report and `fuzzy-tag` still use edit distance). Scores are about twenty where they were several hundred.

### Fixed

- **The small known problems of v0.0.23 to v0.0.24 (T6).** A record's search passage is the paragraph the match is in, without
  its label and without the title (a short record used to come back whole). `kb document ingest` offers the frontmatter editor
  to a file with a frontmatter block but no title, asking only about the fields it lacks. The interface's "Ingest a document…"
  plan says when the file has no title and points at Documents → Frontmatter…. The viewer's find marks the match inside its
  line in reverse video, and the pattern that strips colour escapes before the find (it matched no real escape) is fixed, so a
  term such as `35` no longer hits every coloured line. The review queue's `/` filters and `S` searches, as on every list.
- **A `#` line inside a fenced code block split a Markdown section.** `segmentMarkdown` now skips backtick and
  tilde fences. This changes the sections of existing documents: on the author's database, 14 of 15 documents
  have a different section count, mostly hand-offs and plans with shell comments in fences. Re-ingesting them
  reports the removed headings once and marks the affected summaries stale.
- **A Markdown heading kept its closing `#` marks and any `{#id}` in its text.** The title, and the heading a
  section is matched on, are now the words alone. `C# basics`, `Why #1` and `The fire #12A#` are unchanged.
- **A merged or imported database could not search a reviewed document summary.** The merge rebuild and the
  import indexed observations, records and concepts but not the summaries a person had promoted, so `kb search`
  found them on the machine that promoted them and nowhere else. Found by the provenance acceptance test. Both now
  index them, and `Open` indexes the ones an older merged database is missing.
- **A scene id repeated in one file (Markdown or Fountain) failed the whole ingest** on the `story_events`
  uniqueness constraint. The first scene is now the event and the rest are reported.

## v0.0.24 — 2026-10-17

The story foundation Foul Papers builds on (knowledge DR-0075, with DR-0078 and DR-0079, all accepted): story
front matter and Fountain scenes become story events, concepts have a kind, wikilinks accept a display alias,
and `kb story timeline` and `kb story check` list and check the events. The plan was
`agents/projects/knowledge/plans/release-plan-v0.0.23-v0.0.24.md`.

### Added

- **Concept kinds** (DR-0078). `character`, `place`, `theme` or `other`, the default and the value of every
  concept made before kinds existed (a lazy `ALTER`, so an old database opens as it was). `kb concept add --kind K`,
  `kb concept list --kind K`, and a new `kb concept set-kind NAME KIND`; `kb concept show` prints the kind when it
  is not `other`. Adding a concept again, or tagging it from prose, never resets its kind. An unknown kind on
  the command line is exit 2 and writes nothing; one in an imported file is exit 65, before anything is written.
  The kind travels through export, import (an older export with no `kind` leaves a local kind alone), merge
  (last-writer-wins, like the description) and check-db. Library: `ConceptKinds`, `ValidConceptKind`,
  `SetConceptKind`, `ConceptsOfKind`, `Concept.Kind`.
- **Wikilinks accept a display alias** (DR-0078). `[[the-long-fire/Anna|Anna]]` links the concept before the
  bar and shows the text after it; a link with no bar is unchanged. Document ingest, record ingest and the
  record fuzzy-tag check read it. Library: `WikilinkTarget`.
- **Story metadata is read from manuscripts** (DR-0075, DR-0078). Front matter keys `event`, `story_time`,
  `place`, `pov`, `status`, `characters`, `foreshadows`, `pays_off`, `precedes`. In a Fountain file, a scene number
  at the end of a heading (`INT. KITCHEN - DAY #12A#`) is the scene's identity, and a one-line or multi-line
  boneyard after the heading carries its metadata: `/* story: story_time=1969-10-29; pov=Anna */`. A key or
  value that is not understood is reported, not dropped. Library: `ParsedDocument.Story`, `.StoryWarnings`, and per
  scene `DocumentSection.SceneID`, `.Story`; `StoryMeta`.
- **Story events** (DR-0075, DR-0079). A numbered Fountain scene, or a non-Fountain file with a narrative key
  (`event`, `story_time`, `pov`, `characters`, `foreshadows`, `pays_off` or `precedes`; `status` and `place` alone
  do not make one), is a row of the new `story_events` table, labelled by its `event:` or its scene number.
  `story_time` is `1969-10-29`, a month, a year, `circa 1890`, `ordinal: 12`, or `after:`/`before:` another label
  with an optional offset in `d`, `w`, `m` or `y` (`after: the-fire +3d`). A second pass over the project resolves
  relative times in any ingest order; a missing, duplicated, undated or cyclic anchor stays `unresolved`, with a
  note, and is never guessed. `kb document ingest` reports how many events a file yields and every story value
  it did not understand. Library: `StoryEvents`, `StoryEvent`, `ParseStoryTime`, `ResolveStoryTime`, `StoryTime`.
- **`kb story timeline --project P [--narrative]`** lists the events in story order: an event follows every
  event provably before it, by intervals that do not overlap, a `before:`/`after:` relation, or a `precedes`
  list. Where the order after the row above is not established the row is marked `~`; `?` is no date and no
  relation, `!` a cycle. `--narrative` lists them in reading order. `--json`. Library: `StoryTimeline`.
- **`kb story check --project P [--strict]`** reports, and changes nothing: `missing-file`, `unnumbered-scene`,
  `duplicate-label`, `unparseable-time`, `unresolved-time`, `unknown-reference`, `contradiction`, `cycle`,
  `two-places` (the same day or ordinal only) and `foreshadow-order` (within one document). Exit 0 whatever it
  finds; 1 with `--strict` when it finds anything. Library: `StoryCheck`, `StoryFinding`.
- **A test of the exported surface from outside the package** (`storyapi_test.go`): ingest a manuscript, give
  characters a kind, list events, check, move to a second database and rebuild there, delete a document.

### Changed

- **fountain 1.0.3 is required.** It types boneyards and carries the scene number; `go.mod` takes the release.
  A Fountain boneyard that is not story metadata is now left out of a scene's body, as the annotation list in
  `segmentFountain` always intended. A one-line boneyard used to stay in as Action text, and the lines of a
  multi-line one as Character, Dialogue and Action. A re-ingested screenplay with boneyards therefore has
  changed section bodies, and a reviewed summary of such a section is marked stale.
- **Story events are derived and do not travel.** `export`, `import`, `merge` and `check-db` leave
  `story_events` out, and their manuals say so. Every `kb document ingest` of a file rewrites its events,
  including a file that is unchanged and so skipped for everything else, which is how a second machine rebuilds
  them: run `kb document ingest` on the same paths after an import or a merge.
- **`kb document ingest`** prints `N story events` and `story warning:` lines when there are any; `--json` has
  `events_written` and `story_warnings`. Deleting a document deletes its events and unresolves anything
  anchored to them.
- `AGENTS.md` lists `story` and `concept set-kind`. The skills are pinned to 0.0.24 and do not yet describe the
  story verbs.

## v0.0.23 — 2026-10-16

Notes get frontmatter at ingest, search hits say where they are, `kb stats` shows a database's shape, and the
knowledge skills and an agent document ship in this repository. Two bugs found on a work machine are fixed
(completion on macOS, and dated notes read as decision records). The decisions are knowledge DR-0076 and
DR-0077, both proposed; the plan is `agents/projects/knowledge/plans/release-plan-v0.0.23-v0.0.24.md`.

### Added

- **`kb document ingest` offers frontmatter for a note that has none** (DR-0076). On a terminal, a file with no
  frontmatter block is offered `title`, `author`, `dateCreated` and `keywords` (the known concepts the text
  mentions) one at a time: Enter accepts the proposal, text replaces it, `-` skips, `q` stops; the file is
  written only after a final confirmation, then ingested as before. `--no-prompt` turns it off, and it is off
  with `--dry-run`, with `--json` and without a terminal. It never creates a concept. A date at the start of a
  file's name (`2026-09-29-worklog.md`) is the first `dateCreated` signal, for `kb document frontmatter` too.
- **`kb stats`** (a read verb, `--json`): rows per table, links per join table, five checks
  (`observations_without_project`, `concepts_without_links`, `sources_without_links`,
  `records_without_project`, `documents_without_project`) and a line per project (a project's concepts are the
  union of those tagged on the project, its observations and its records). Exit 0 whatever it counts.
- **`kb concept show` names the projects a concept spans**, tagged directly or through observations, records
  and document sections (a `spans` section, and `spans` in `--json`).
- **A search hit carries more.** A record hit names its qualified reference and status
  (`harvey/DR-0004 (accepted)`), and a hit shows the passage that matched with the matched words between « and »,
  and for a record the section it is in (`Decision:`, or `title:`). In `kb search TERM` and the scoped form, and
  in `--json` (`ref`, `status`, `passage`, `section`; the unscoped list uses the library's names).
- **`kb completion SHELL -uninstall` and `-check`.** `-uninstall` removes the script if kb wrote it and the
  line kb added; `-check` says whether the script is there and current and the startup file sources it, one
  line per finding with the command that fixes it, and for bash the two commands that show what a running
  shell has. Exit 1 when nothing was found to remove, or a check fails.
- **The knowledge skills and `AGENTS.md` ship here** (DR-0077). `agents/skills/` holds `setup-knowledge-base`,
  `update-knowledge-base` and `review-knowledge-base`, canonical, each pinned to this release in
  `metadata.kb_version`; `AGENTS.md` says what kb is, the rules for using it safely, the verbs and the exit
  codes, and `CLAUDE.md` points at it. The release zips include `agents/`. `make install-skills` copies the
  skills to `~/.claude/skills` (`SKILLS_DIR` changes it), `make check-skills` compares, and `make install`
  does not install them. A test fails when a skill's `kb_version` is not `codemeta.json`'s version.
- **Library** (additive): `Stats`, `StatCount`, `ProjectStats`, `ConceptSpan` and `ConceptDetailResult.Spans`;
  `KBSearchResult` carries `Ref`, `Status`, `Passage` and `Section`.

### Changed

- **`kb completion bash -install` adds a line to the bash startup file** (`~/.bashrc`; on macOS the first of
  `~/.bash_profile`, `~/.bash_login` and `~/.profile` that exists), as well as writing the script, so it works
  where no bash-completion loader reads the directory. The script's header and the manual give
  `eval "$(kb completion bash)"` in place of `source <(...)`.
- **`kb ingest` and `kb index` read a record only from a name like `NNNN-slug.md`**, not from one that begins
  with a date, and an ingest walk skips `design`, `plans`, `feature_requests`, `notes` and `hand-off` below the
  directory it was given (a directory named on the command line is read whatever it is called).
- **`kb document frontmatter` proposes a different `dateCreated` for a file whose name begins with a date.**
  It was git's first commit; it is now the date in the name, source `filename`.

### Fixed

- **`kb completion bash -install` left a new Terminal window on macOS without completion.** `/bin/bash` 3.2
  never reads the bash-completion user directory the script was written to, and nothing else loaded it. The
  startup line is the fix; `-check` is how to debug it. Found on macOS 26 with a work project.
- **`kb ingest agents/projects/NAME` failed on dated notes** with "no frontmatter: file does not start with
  ---" for `notes/2026-09-29-....md`: the year read as a record id. Notes need no frontmatter.
- **The closing `kb: ingest: N error(s)` line repeated the first error** the summary had just listed; it
  keeps the count and the exit class.

### Upgrade notes

- `kb document frontmatter` on a dated file name proposes the name's date, not git's. Scripts that read the
  `dateCreated` proposal's value will see `2026-09-29` and source `filename`.
- On a terminal, `kb document ingest` on a note with no frontmatter now asks questions. Pass `--no-prompt` to
  keep it silent; scripts and `--json` are unaffected.
- The skills in a workspace's `agents/skills/` are not updated by this release: run `make install-skills
  SKILLS_DIR=agents/skills` (or `~/.claude/skills`) to take the new ones.

## v0.0.22 — 2026-10-14

Search is scoped by a path, in the command and in the interface (knowledge DR-0072 to DR-0074,
`design/scoped-search-design.md`), `/` filters every list, and every row of the interface's menus is built
(the design is `design/tui-keys-and-write-flows-design.md`).

### Added

- **`kb search SCOPE/[KIND] TERM`: search scoped by a path** (DR-0073, DR-0074). `kb search harvey/ "exit
  codes"` searches one project, `harvey/records` one kind in it, `workspace/` the workspace tier only, and
  `/records` one kind everywhere. `kb search TERM` is unchanged, and a first word with no slash is still part
  of the term. The kinds are records, observations, concepts, documents (reviewed summaries) and projects
  (everywhere only); a project's concepts are those tagged on the project, on its observations and on its
  records. The scoped form prints its matches grouped by kind with counts, names a record by its qualified
  reference, shows the projects a concept is in, and says `showing 50 of N` when it cut. An unknown scope or
  kind is exit 2 and names the choices; `workspace/observations` and `harvey/projects` are exit 1 with the
  reason. Text that contains a slash goes after `--`. `--json` prints one object. Completion fills in scopes
  and kinds, and `kb-search(1)` documents it.
- **Search in the interface is a menu of scopes and a prompt that takes the command line.** Everywhere…,
  Workspace tier…, one row per kind, and This project (NAME)… when a project is open. A row opens the prompt
  with the scope already typed, and the prompt takes what `kb search` takes, so `harvey/records exit codes`
  works there as in the shell; the results are titled with the command that does the same. `S` opens the
  prompt from any screen with the scope of where you are (a project's tabs search that project, a Browse list
  its kind, the Records screens records). `kb search` on a terminal with no term opens the Search menu, and
  `kb search harvey/records` opens the prompt on that scope; without a terminal both are exit 2, as before.
- **`/` filters the list in front of you, on every list**: the Browse lists, the project list, a project's
  observation, concept and record tabs, the Records screens, the review queue and the search results. The
  list narrows as you type (every word must appear, ignoring case); Enter keeps the filter, Esc clears it, a
  kept filter is named in the title, and one that matches nothing says so and names `S`. A tab's count stays
  the project's own. On a menu `/` does nothing: there is nothing in front of you to find in.
- **Every row of the menus is built.** Check runs `kb check-db`; Concepts, Documents and Sources → Browse are
  lists to choose from, where Enter shows the item through the command's own `show`; Observations → Browse
  opens the project list; Concepts → Recall… and Suggest… ask for their arguments in a form; Sources → Check
  retractions… asks before it runs; and Enter shows the item on a search result and on an observation.
- **Documents → Frontmatter… is a checklist.** It asks for the file and lists what `kb document frontmatter`
  proposes (title, author, dateCreated, dateModified, and keywords: known concepts the text mentions, and new
  candidate terms), with nothing selected. Space selects a row, `a` all, Enter shows the selection as a dry
  run with the command that does the same, and only `y` writes the file. `--set FIELD=VALUE` stays on the
  command line.
- **The removing writes have screens.** `d` on a Browse list deletes a concept, source or document behind the
  typed confirmation (`source remove` and `document delete`; a source that observations cite and a document
  with a reviewed summary are refused with what to do first), and `u` unlinks: on a project's Concepts tab
  the selected concept from the project, and on an observation a list of its concept and source links to
  pick one. The gate says Unlink and not Delete, names what stays, and now shows the equivalent command
  before you confirm. `:` reaches the same gates.
- **`kb --json verbs` carries the menu fields**: a verb or subverb with a row in the menus has a `menu`
  object (`label`, `desc`, `order`, `built`, `equivalent`, and `since` while it is not built), so a wrapper
  can draw the same menus from one table.
- **Library** (additive; `Search` is unchanged): `SearchScoped` with `SearchScope`, `ScopedSearchResult` and
  `SearchKinds`, and `ErrNoMembers` for a scope and kind that cannot have rows; `ObservationConcepts`;
  `SourceObservationCount`; and `KBSearchResult` carries `SourceID` and `ProjectID`.

### Changed

- **`/` no longer starts the search**; `S` does, and the screens' legends name `/ filter` (and `S search`
  when the window has the room). The summary screen, which has no list, still takes `/` for the search.
- **`source check-retractions` is a changing write, not a read** (DR-0067's classes). It changes the database
  and uses the network, so in the interface's `:` command line it asks first, as other changing writes do.
  On the command line nothing changes.
- **A plan's command wraps at spaces**, so a long path no longer hides the end of it on the confirmation.

### Fixed

- **Dimmed menu rows named v0.0.20, a release that had shipped.** A test now fails when a row that is not
  built names a release at or below the current version.
- **The `Makefile`'s `BRANCH` printed a `cut` error** on every `make save`; it uses
  `git branch --show-current`.

## v0.0.21 — 2026-10-13

Records are read in kb's own viewer with Markdown highlighting, and a pager no longer depends on which programs
are installed (knowledge DR-0071, a partial supersede of DR-0066 point 5). Written and tested red first; the
race detector passed on darwin/arm64 at `13c96bf`, the last code commit.

### Fixed

- **Enter on a record in the interface returned straight to the list.** `bat` was chosen as the pager when
  installed, and its default quits at once when the record fits one screen, so the interface repainted over it.
- **`kb ingest`'s "missing" line said kb had no verb to remove the row.** It now names the command:
  `kb record delete clasm/DR-0002`.
- **The `kb-index(1)` man page pointed at `TODO.md`**, a developers' file; the sentence now says what the
  flags do.
- **`kb help ingest` showed `kb ingest clasm/decisions`**, which exits 66 from the workspace root. `PATH` is a
  directory relative to the current directory, one only, walked recursively; the examples now work and the
  text says where the project and tier come from. The `kb index` and `kb record fmt` examples are corrected too.

### Changed

- **The built-in record viewer can find text:** `/` finds (case-insensitive), `n` and `N` move between
  matches, `g` and `G` jump to the ends. Esc abandons a find.
- **kb highlights Markdown itself** when showing a record, in the interface's viewer and in `kb record
  set-status REF` on a terminal. `bat` and `less` are no longer looked for; `$KB_PAGER` is the override and is
  used exactly as written (give `bat` `--paging=always`). `NO_COLOR` turns the colour off.

## v0.0.20 — 2026-10-09

The rest of the TUI writes behind the same gates (knowledge DR-0066 to DR-0070 and the plan,
`agents/projects/knowledge/plans/tui-keys-and-write-flows-plan.md`, items U1 to U7). Written and tested red
first, including the built binary on a pseudo-terminal. The race detector passed on darwin/arm64 at `5fd9b2e`;
the interface was tried by hand on Raspberry Pi OS and macOS. It has not been run on Windows.

### Added

- **The removing gate** (DR-0067, DR-0064 amendment; plan item U3). `d` deletes the selected project (the project
  list), observation or concept (a project's tabs), or record (the Records screens and tab). It is not a y/n: a
  screen shows what will be removed and what points at it, for a record the records that supersede or relate to
  it, and asks for the thing's name, a record's qualified reference, or an observation's number, typed exactly.
  Only an exact match and `Enter` delete; `Esc` cancels; there is no flag. While the name is typed every key is
  text, so a project called `quokka` can be confirmed (tested on a real terminal). The delete is the library call
  the command uses (`DeleteProject`, `DeleteObservation`, `DeleteConcept`, `DeleteRecord`), and the plan shows the
  command's own usage summary, so the two cannot disagree. A delete the command would refuse is refused with no
  gate and the reason: a project that owns observations, records or documents, and a record whose file still
  exists (delete the file, or retire it with `set-status REF cancelled`). After a delete the screen shows
  `equivalent:  kb ... delete ...` and the lists, counts and header are refreshed.
- **Changing writes in the TUI** (DR-0067, DR-0064 amendment; plan item U2). On the project list `s` sets a
  project's status (one key each; `concept`, `active`, `paused` and `concluded` take `c`, `a`, `p` and `l`),
  `e` edits its description and `r` renames it; on an observation `e` writes a correction; on a concept `e`
  renames it. The item is shown with its current value, the new value is picked or typed, and `y` confirms old
  to new. Each change calls the command's own function (`cmdProject`, `cmdObservation`, `cmdConcept`), so the
  rules and the errors are the command's, and a refusal (a rename onto a taken name) is a notice with nothing
  changed. A text field is a `bubbles` text area that starts from the current text (`Enter` accepts, `Ctrl-J`
  starts a new line, `Ctrl-U` clears the line, `Esc` cancels) and takes every key as text, `q` included. An
  observation correction says on the confirmation that, as `kb observation update` does (DR-0023), it adds a new
  observation that supersedes the old and keeps the original wording. A chooser's keys are no longer only the
  first letter, which two project statuses share.
- **`u` makes the selected record supersede another** (DR-0067). The field starts with the record's scope, so a
  number is enough; the typed reference is checked by `resolveSupersession`, now shared with
  `kb record supersede`, so a record that is not there, the record itself, and a record in another tier are
  refused in the field before any confirmation; the confirmation shows both records and that the replaced one
  becomes superseded; the write is `recordSupersede`, both files and the database with its rollback. The
  command's `--partial` option is not offered. `supersede` has no extra gate, as DR-0067 says: it removes no
  knowledge.
- **`kb ingest` says which concepts it created, or would create** (DR-0068). A `[[wikilink]]` or a `tags:`
  entry that matches no concept creates one, so a typo adds a concept without a word. The summary prints
  `concept: created Alpha, Beta` (and `concept: would create ...` with `--dry-run`, which creates nothing and
  used to skip concept linking entirely), and `-json ingest` has them all in `concepts_created`. A case
  variant of an existing concept is that concept; a `[[DR-0012]]` is a record reference. Library:
  `(*KnowledgeBase).HasConcept`, a case-insensitive lookup that creates nothing.
- **Additive forms in the TUI** (DR-0067, DR-0064 amendment; plan item U1). New project…, New observation…,
  New concept…, New source… and New record… on the menus, and `n` on the project list, an observations tab, a
  concepts tab and the Records screens, ask the fields one at a time (a text field, or a choice made with one
  key; an optional field may be left empty), keep what has been entered on the screen, and end with the command
  that does the same and `y`. `Esc` cancels the whole form at any step; `q` is text in a text field. One form
  engine serves all five; each write is the command's own function (`cmdProject`, `cmdObservation`,
  `cmdConcept`, `cmdSource`, `recordNew`), so the rules and the refusals (a project that exists, a source's bad
  date) are the command's. A project name is checked in the field before the form goes on, as is a record's
  scope. An observation's kind takes `n f d u h` (question has `u`, since `q` cancels), a record's trigger
  `d p i l v r x`. A new record is written `proposed` and reaches the database at the next ingest, which the
  notice says. A source's publisher, rights and version stay on the command line. A text field starts empty or
  from the scope and an empty required field says so.
- **Plan-then-apply screens** (DR-0068, DR-0067 class plan_apply; plan item U4). Ingest (top menu), Records →
  Fuzzy-tag…, and Documents → Ingest a document…, Tag… and Fuzzy-tag… show the command's own `--dry-run` output
  first, scrollable, with nothing written; `y` runs the same command without `--dry-run` and shows its output
  with the equivalent command, and `n`, `q` and `Esc` leave with nothing done (`Enter` does nothing). `ingest`
  and the scope's project follow the Records scope, with every scope the project is asked first, and Ingest a
  document asks for the file, the project and an optional title. `document frontmatter` stays on the command
  line until it has a field picker.
- **The document summary workflow** (DR-0069; plan item U7). Documents → Review queue lists the sections
  waiting for a person in the library's triage order (gist first), each with its status, size, tag density and
  confidence. `Enter` starts a unit of two steps. The summary is written in `$VISUAL` or `$EDITOR`, with the
  interface suspended and resumed, from a file that starts with `#` lines (removed on return), or, with no
  editor set, in a text area; an empty or unchanged text is refused. It is then shown above its source and `y`
  runs `DraftDocumentSummary` as `human` and `PromoteDocumentSummary`, the library calls the commands make;
  `e` writes it again; `n`, `q` and `Esc` leave with nothing done and keep what was approved before. A section
  with a draft starts at the review, which is the review form for promote: a model's draft is read beside its
  source and, promoted as it is, keeps its author. A gist has no text of its own, so it is written from the
  document's sections in order. The promote is a person's act at a terminal (DR-0070), which being in the
  interface is. `document review promote ID` typed at `:` opens the same form.
- **The `:` command line** (DR-0066 point 2, DR-0067; plan item U6). `:` on a menu or a browsing screen opens a
  one-line prompt (every key is text, `Esc` cancels); the line is split as a shell would, a leading `kb` is
  optional, and it is run in-process by the command line's own dispatcher, so the verbs, flags, errors and exit
  statuses are the command's (a failure shows its message and `exit status N`). What happens next follows the
  verb's write class from the table: reads and direct verbs (`index`, `record fmt`) run and are shown; additive
  and changing writes show the typed command and ask `y`, `record set-status REF STATUS` showing old to new and
  checking the move against the table first, and with no status opening the same review as `s`; `project`,
  `observation`, `concept` and `record` `delete` meet the typed-name gate that `d` opens; `ingest`,
  `document ingest|tag|fuzzy-tag|frontmatter` and `record fuzzy-tag --write` show their `--dry-run` first;
  `source remove`, `unlink` and `document delete` say they have no confirmation screen here, `document review promote ID` opens the
  review form below, `document draft` asks first, and `merge`, `import`, `init`, `export`, `completion` and the
  global options are refused. The legend of the menus names the key.
- **`index` and `record fmt` from the menus** (DR-0067; plan item U5). Index (top menu) and Records → Format
  files… run the commands at once, with no confirmation, on the Records scope's decisions directory
  (`agents/projects/NAME/decisions`, or the whole `agents` tree with every scope, with `--all` for `index`).
  The command's own output is shown on a result screen you leave with `q`, with the command that does the
  same; a scope with no decisions directory is a notice and nothing is created; the command's errors (a record
  that cannot be parsed) are notices. The built-in viewer now shows a screenful even before the terminal has
  reported a size.
- Long notices wrap to the window instead of being cut at the edge, and a legend that is wider than the window
  drops its spacing, then its movement hint, instead of losing its last key.

### Changed

- **`cmt` is no longer part of `make`.** `make build` compiles the program and regenerates the help text and man
  pages only. `make generate` runs `cmt` for `version.go`, `CITATION.cff`, `about.md` and the installers, and
  `make release` depends on it, so a release cannot be built from a stale `version.go` and the version and
  release hash change only when asked for.

### Not in the interface yet

Documents → Browse and Frontmatter (`document frontmatter` runs through `:`), Concepts → Recall and Suggest,
Check, Enter on search results and observations, and the removing writes `source remove`, `unlink` and
`document delete`, which `:` refuses with the command to run. `kb verbs --json` does not carry the menu fields.

## v0.0.19 — 2026-10-09

The terminal interface can now change something, and `kb` describes its own command language in one table.
The decisions are knowledge DR-0059 (one verb table, in part) and DR-0064 to DR-0070 (accepted 2026-10-09),
from the design brief `agents/projects/knowledge/design/tui-keys-and-write-flows-design.md` and its plan.
Everything was written and tested red first. The race detector passed on darwin/arm64 at the last code commit
(`727f963`); the Linux-only pseudo-terminal tests skip there. The interface was tried by hand in a real
terminal on Linux. The next release, v0.0.20, brings the rest of the writes behind the same gates.

### Added

- **`kb verbs` prints the verb table** (DR-0059). One table in `cmd/kb/verbtable.go` now describes every verb:
  its summary, subverbs (and `document review`'s own), flags, which subverbs take a project, which have
  deprecated `--project`/`--workspace` aliases, and its **write class** (DR-0067: read, additive, changing,
  removing, direct, plan_apply, guided, cli_only). `kb verbs` prints it as text, and `kb -json verbs` as JSON
  (the global option goes before the verb), so a model or script has one description of the command
  language. It opens no database. Completion, the subverb help flags and the deprecation notes now read the
  table instead of hand-kept lists; the generated completion scripts are byte for byte what they were,
  held by golden files in `cmd/kb/testdata/`. Parsing is still per-verb (flags are declared three ways);
  the TUI menu and `:` will read the table in later items.
- **`kb ingest` reports a status that arrives through a file** (DR-0068). Ingest is how a status edited by
  hand in a record file reaches the database, without the transition table or the terminal rule; that is by
  design (the file is the source of truth) but nothing said so. The summary now prints
  `status: clasm/DR-0012 proposed -> accepted (edited in file)` for a stored status that differs from the
  file's, and `status: clasm/DR-0013 arrived accepted` for a record first ingested already accepted. A report,
  not a failure: the status is applied and the exit code is unchanged, and a move `set-status` would refuse is
  reported like any other. The text lists the first 20 and says how many it left out; `kb -json ingest` has
  every one in a new `status_changes` array (`ref`, `from`, `to`, `kind`). `--dry-run` reports the same.
- Table finding: `observation delete` and `project delete` are removing verbs too, beside the five DR-0067
  names; the table classes them so and a test pins the full set.

### Added

- **The first write in the TUI: read a record and set its status** (DR-0066, DR-0065, DR-0067, DR-0061). On
  the Records screens and a project's Records tab, `Enter` reads the selected record and `s` sets its status.
  Both show the record file in the pager (`$KB_PAGER`, else `bat`, else `less -R`) with the TUI suspended while
  it runs (`tea.ExecProcess`); with no pager, or one that cannot start, the record is shown in a built-in
  scrolling viewer. `s` then runs the T3 chooser and confirmation inside the TUI and writes through
  `applyRecordStatus`, the function `kb record set-status` uses, so the two cannot disagree. Esc, `q` and
  `Ctrl-C` back out at either step and write nothing; a move the file now refuses is a notice, checked against
  the record as it is on disk; a superseded record says it is final before any pager starts. The screen then
  shows `✓ REF status set to X` and `equivalent:  kb record set-status REF X`. Accepting is allowed because the
  TUI is a terminal. The list keeps its cursor on the record. Tested at unit level with a pager seam, and on a
  pseudo-terminal with a pager that waits for a key, showing the terminal is handed over and taken back.

### Changed

- **The TUI opens at a menu, in a frame, with tabs** (DR-0066 and its 2026-10-09 amendment). Bare `kb` on a
  terminal opens a top menu with one row per verb group, derived from the verb table, under a header naming the
  workspace directory, its database and what it holds. Each group opens its own menu. Rows with no screen yet
  are dimmed with the release that brings them, and choosing one shows the equivalent command. Back is
  structural, so a deep link has a way back: `q` goes to the screen above and quits only at the top menu.
  Every screen is drawn in one box (title, body, divider, legend) the width of the window; the frame no longer
  ends in a newline, which made the view a line taller than the window. A project's observations, concepts and
  records are tabs with counts and a rule under the active one (`o`, `c`, `r`), all three loaded when the
  project is opened. **New screens:** Records → Browse (newest first) and Pending (oldest first), one line a
  record with its qualified reference, in the scope `kb record list` would use (the same code), `a` widens it.
  **Keys typed together** ("qq", a paste) are taken in turn instead of being dropped.
- **Deep links.** A complete command always runs and prints, on a terminal or not. Only an incomplete one opens
  the interface, and only on a terminal: bare `kb`, a bare group (`kb record`), and `kb record show` or
  `kb project show` with no argument. Without a terminal those are usage errors (exit 2), and bare `kb`
  without one no longer tries to start a terminal program. **`-i` is a new global option** that opens the
  interface at a command: `-i record list`, `-i record pending`, `-i record show REF` (the cursor on that
  record), `-i project list`, `-i search TERM`, `-i` alone, or a group. A command with no screen yet is a
  usage error that says so. Opening the interface no longer creates a database where there is no workspace
  (exit 66, as every other verb).
- **The TUI follows clasm's key conventions, and every screen shows its keys** (DR-0064). **This changes
  today's keys.** `q` now goes back to the screen you came from (a search's results return to where the search
  began) and quits only at the project list; `Esc` cancels something in progress and otherwise does nothing,
  so it never closes a screen; `Ctrl-C` quits from anywhere, including while typing and over an error.
  A legend line at the bottom of every screen lists the keys that apply, and changes with the mode. While you
  type in the search prompt every key is text, `q` included, so a term that starts with `q` works; the model
  asks one question, `capturingText()`, before it binds any letter. An error is dismissed with `q` or `Enter`
  (it used to stay on screen for ever). The lists no longer carry quit keys, a hidden filter or help of their
  own, and the records list is resized with the others. A test per screen types `q j k a y n :` into the
  prompt, and the built binary on a pseudo-terminal shows a lone `Esc` does not quit.
- **The `kb record set-status REF` review takes single keys** (DR-0065). A status letter chooses at once and
  `y` confirms; `Esc`, `q` or `Ctrl-C` backs out at either step, as does `n` at the confirmation, all without
  Enter. `Enter` on the confirmation does nothing, so a habitual Enter is never consent to a write. It
  replaces the v0.0.18 prompt, which read whole lines and could not see a bare `Esc`; the whole-name answers
  and `[y/N]` default are gone. It runs as a small inline bubbletea program, the same component the TUI will
  embed, and a review fed from a pipe treats the end of input as a cancel instead of waiting. A text field
  never treats `q` as a command (DR-0064 amendment); the typed confirmation the removing gate will use
  (`typedConfirmModel`) is built and tested for it already.
- **`kb document review promote` needs a person at a terminal** (DR-0070, extending DR-0061). It exits 2,
  writing nothing, unless standard input and standard output are both terminals, with a message that a person
  must promote it. No flag or environment variable turns that off, and `draft`, `review list` and every other
  document verb need no terminal, so a model or script can draft a summary but cannot make it trusted. The
  library is unchanged: `PromoteDocumentSummary` has no terminal rule, and harvey's `LearnSession.Accept` is
  unaffected. Scripts that promote without a person at the keyboard must hand that step over. `kb document`
  gains an EXIT STATUS section.

## v0.0.18 — 2026-10-09

Review then decide. The decisions are knowledge DR-0060 and DR-0061 (accepted) and DR-0063 (proposed, for the author to promote), from the design brief `agents/projects/knowledge/design/scoped-refs-and-tui-parity-design.md`. Everything was written and tested red first. The release shipped before the race detector was run; it was run afterwards, on darwin/arm64 (Go 1.26.5) at the release commit `258600d`, and both packages pass (the Linux-only pseudo-terminal tests skip there).

### Changed

- **`kb record set-status` follows a transition table** (DR-0060). It used to write any status on any record.
  Now `proposed` may become `accepted`, `rejected`, `cancelled` or `superseded`; `accepted` may become
  `cancelled` or `superseded`; `rejected` and `cancelled` may go back to `proposed`; `superseded` is final.
  `superseded` also needs `superseded_by` already set, so use `kb record supersede`. A move outside the table,
  including setting the status a record already has, exits 1 with the allowed moves named and writes nothing.
  A record whose status is outside the vocabulary can be set to `proposed` and nothing else. Scripts that
  relied on arbitrary moves (for example `accepted` to `rejected`, use `cancelled`) will see exit 1.
- **`cancelled` is wider than DR-0038 said** (DR-0063): pursued or explored, then abandoned, and need not
  have been accepted. `rejected` is considered and not pursued. `DECISION_RECORD_FORMAT.md` and `kb-record(1)`
  carry the wording.

- **`accepted` needs a person at a terminal** (DR-0061). `kb record set-status REF accepted` exits 2 with a
  message that a person must accept it unless standard input and standard output are both terminals, and writes
  nothing. There is no flag or environment variable to turn it off; every other move works without a terminal.
  A script that promoted records must hand that step to the author. This guards the accidental path (a model or
  script following instructions), not a determined one: a process can allocate a pseudo-terminal, and a file can
  be edited by hand. The terminal test asks the driver, not the file mode, so `< /dev/null` does not count.
  `github.com/charmbracelet/x/term` and `golang.org/x/sys` are now direct dependencies; both were already built
  into `kb` through bubbletea.

### Added

- **`kb record set-status REF` with no status is a review** (DR-0060): the record is shown through `$KB_PAGER`
  (else `bat -l markdown`, else `less -R`, else printed), the prompt names the current status and the moves the
  table allows (`harvey/DR-0004 is proposed -> [a]ccepted [r]ejected [c]ancelled [q]uit`), and a confirmation
  line (`[y/N]`) comes before anything is written. Statuses are chosen by first letter or whole name; `q` backs
  out, which is not the status `cancelled` (`c`). Backing out at either step, an empty confirmation or end of
  input leaves the record unchanged and exits 1. The review needs a terminal and takes no `--json`, exit 2; the
  form with a status is unchanged and is what scripts use. Both forms end in one function, so they cannot
  disagree about what a status change is. `KB_PAGER` is new.
- Library: `AllowedTransitions` and `CanTransition`, so the CLI, the review prompt and the TUI read one table.

## v0.0.17 — 2026-10-08

Everything below is written and tested red first. The decisions are knowledge DR-0057 (qualified record
references) and DR-0058 (scope), accepted 2026-10-08, from the design brief
`agents/projects/knowledge/design/scoped-refs-and-tui-parity-design.md`. DR-0059 to DR-0062 (a verb table,
review-then-decide, the terminal requirement for `accepted`, a read/write TUI) are accepted but are not in this
release. The race detector was run on darwin/arm64 at the last code commit and the suite passed; the new
commands were checked read-only, with a scratch build, against both the Laboratory and the WorkLab workspaces
(277 records, 23 projects in the second, with `DR-0001` repeated ten times).

### Added

- **A workspace is found by walking up** (DR-0058): from the current directory to the nearest ancestor with
  `agents/knowledge.db` or `agents/knowledge.jsonl`, as git finds `.git`, so every verb works from any
  subdirectory. `-db` still wins. A fresh clone that has only the JSONL file is told to run
  `kb import -in agents/knowledge.jsonl`, not `kb init`, and `kb import` builds the database in the workspace
  and not in the current directory. Library: `knowledge.FindWorkspace`, `MarkerDB`, `MarkerJSONL`.
- **Environment:** `KB_DB` (the database, as `-db`), `KB_PROJECT` (the project to act on when the directory
  gives none), `KB_CEILING_DIRECTORIES` (directories the walk never enters or passes, as git's
  `GIT_CEILING_DIRECTORIES`), `KB_QUIET` (silences advisory notes, never an error). When the workspace found is
  not the current directory, a note on standard error says so; standard output is untouched.
- **Qualified record references** `SCOPE/DR-NNNN` (DR-0057), where SCOPE is a project name or `workspace`. The
  workspace directory's own name, in any case, is accepted for `workspace`, and a project of that name wins. A
  short id is padded (`harvey/4` is `harvey/DR-0004`). Library: `Ref`, `ParseRef`, `(*KnowledgeBase).ResolveRef`
  and `*AmbiguousRefError`, so harvey shares the syntax and the lookup.
- **Scope on the record verbs** (DR-0058): `kb record list harvey clasm workspace`; with no scope, the project the
  working directory belongs to (under `agents/projects/NAME/`, or a repository directory `NAME/` beside it), then
  `KB_PROJECT`, then the whole workspace; `--all` widens it. `record new` takes its project the same way.
  Library: `(*KnowledgeBase).ProjectForDir`.
- **`kb record pending [SCOPE...] [--all]`**: every `proposed` record in scope, oldest first, with the other
  `list` filters. `--status` is a usage error.

### Changed

- **Listings name records by reference.** `record list` starts each line with `harvey/DR-0004` (columns
  aligned) in place of the bare id and the `-` project column; `--json` gains `ref` beside the unchanged
  `record_id`, `project` and `scope`. `record show` heads with the reference and qualifies every relation.
  `set-status`, `supersede`, `delete`, `new` and `fuzzy-tag` confirm with references, and their `--json` gains
  `ref` (`new_ref` and `old_ref` for `supersede`).
- **A change needs a scope.** `set-status`, `supersede` and `delete` refuse a bare id with no scope, even when
  it is unique (exit 2, offering the qualified form). Say `harvey/DR-0004`, run it inside the project, or set
  `KB_PROJECT`. Reading verbs resolve a bare id inside the inferred project.
- **A bare id is looked up in this workspace's records only**, where it used to count every workspace's.
- **`record list` takes scope arguments**, so a trailing word is no longer a surplus argument (exit 2); an
  unknown scope is exit 1, as an unknown `--project` always was.
- **`--project` and `--workspace` are deprecated** on `list`, `pending`, `show`, `concepts`, `set-status`,
  `supersede` and `delete`. They still work, must agree with a qualified reference, and print one line on
  standard error naming the better spelling. `record new`, `record fuzzy-tag` and other verbs' `--project`
  are unchanged.
- **A project cannot be named `workspace`** (any case): `project add` and `project rename` refuse it, exit 2.
  It names the workspace tier in a reference, so such a project could never be reached.
- The tests set `KB_CEILING_DIRECTORIES`, `KB_DB` and `KB_QUIET` themselves, so a developer's shell cannot
  change them, and the record round-trip test reads only the workspace it sits in.

### Upgrade notes

- A script that reads `record list` output by column breaks: the first column is now the reference and its
  width varies. Use `--json`; `record_id` is unchanged and `ref` is new.
- A script or skill that changes a record with a bare id (`record set-status 0004 accepted --project X` still
  works, with a note) should use `X/DR-0004`. Skills that quote the old forms need `kb >= 0.0.17`.
- `kb` run from a subdirectory of a workspace used to fail with exit 66; it now finds the workspace. A scratch
  directory inside a real workspace therefore reaches it: set `KB_CEILING_DIRECTORIES` to the scratch directory
  to prevent that.

## v0.0.16 — 2026-10-06

Written and tested red first. The decision is knowledge DR-0056. It was checked by sourcing the generated
script in real bash and PowerShell (`TabExpansion2`) against the real workspace; that run found a
placeholder left unsubstituted in the project-name path, which the unit tests had missed, and it is fixed
and now tested.

### Added

- **`kb completion bash|powershell [-install]`** (DR-0056): writes a shell completion script to standard
  output, or with `-install` installs it. It completes verbs, subverbs, each verb's flags, help topics,
  paths after `-db`, `-in`, `-out`, `-a`, `-b`, `-jsonl`, `-root` and `-dir`, and project names (from
  `kb project list`, honouring an earlier `-db`) after `--project` and after the `project` subverbs that
  take a name. Bash installs to `$XDG_DATA_HOME/bash-completion/completions/kb` or the same under
  `~/.local/share` and never overwrites a file `kb` did not write (exit 73). PowerShell writes
  `kb-completion.ps1` beside the profile and adds one dot-source line, once. Windows PowerShell 5.1 is not
  covered. The verb opens no database and refuses `-db`.
- The verbs are read from the registered `verbs`; subverbs and flags are tables that tests compare with the
  code (each verb's own usage text, and a scan of the sources for declared flags), so a new flag or subverb
  fails `go test` until the tables are updated. The flag check is union-wide, not per verb.
- `kb-completion(1)`, and `completion` in `kb(1)`, `kb help topics` and the Makefile's `KB_TOPICS`.

### Upgrade notes

- Nothing that worked changes. `kb completion` did not exist before, so a script that called it got exit 2
  (unknown verb) and now gets a script.

## v0.0.15 — 2026-09-29

Everything below is written and tested red first. The decisions are knowledge DR-0051 (concept
show and recall), DR-0052 (record fuzzy-tag), DR-0053 (check-db), DR-0054 (import keeps an unknown
observation kind) and DR-0055 (project add). DR-0052 was amended twice
and DR-0051 once after acceptance, each with a dated note. The release was checked by running
the v0.0.14 build beside the new one on a copy of the real workspace, 415 commands in plain and
`--json` mode: the only changed exit codes are the two new verbs' own (2 to 1, from "unknown
subverb" to "not found"), and nothing exits 70. That comparison was made before the `kb import` and
`kb project add` fixes below, and `project add` on an existing name changes from exit 0 to 1.

### Added

- **`kb concept show NAME [--limit N]`** (DR-0051): a concept's description and identifier, and per
  kind (projects, observations, records, document sections) the full count and up to N items, newest
  first. Default 10; `--limit 0` gives counts only. The name matches exactly, as `concept delete`
  does, and a miss (exit 1) offers a case variant. `--` passes a name that looks like a flag; `--json`
  gives one object.
- **`kb concept recall [TEXT... | -] [--concept NAME,...] [--project NAME] [--limit N]`** (DR-0051):
  finds the concepts named in the text (arguments, or stdin with `-`) and lists the observations,
  records and document sections linked to them, ranked by matched concepts then recency, each with
  the concepts it matched and an excerpt. `--concept` names concepts directly and is unioned with
  any found in the text. Text that matches no concept, or an unknown project, is exit 1; nothing to
  recall from is exit 2. Nothing is written and no concept is created.
- **`kb record fuzzy-tag --project NAME [--concept NAME,...] [--write] [--dry-run] [--root DIR]`**
  (DR-0052): reports near-miss spellings of known concepts in decision records, with the variants, the
  count, the plain exact mentions that link nothing, and the `tags:` line that would link the concept.
  Only the body is searched; a concept is skipped for a record only when the record already links it
  (in `tags:` or as a `[[wikilink]]`). By default nothing is written. `--write` adds the concept to the
  `tags:` of `proposed` records, changes nothing else in the file (a one-line flow list, a block list, or
  a new line), never touches an accepted record, and is both-or-neither across the run; `kb ingest`
  then links the new tags. Without `--concept` the length and distance rules of `document fuzzy-tag`
  apply. A named concept is widened to tokens that contain its name (`detoast`, `toasting`) plus what
  those rules already admit; DR-0052's first amendment reused the document bypass unchanged, and a
  smoke test on real records showed it flags every short word within distance 3 of a short concept
  (`to`, `that`, `has` for `toast`), so the second amendment narrows it for records only.
- **`kb check-db [--jsonl FILE]`** (DR-0053): compares the database with the JSONL dump beside it (the
  database path with `.jsonl` for `.db`; the resolved paths are printed) by full content, never by file
  time, and recommends `kb import`, `kb export`, or both. The report has per-table counts, rows only
  in the JSONL, rows only in the database, and rows in both that differ. File times appear as a hint
  only. Exit 0 in sync, 1 not in sync (the report is still printed), 66 no dump, 65 malformed dump.
  There are no tombstones: rows only in the JSONL are labelled "never received, or deleted here", and
  the import recommendation warns that it brings back anything deleted on purpose.
- Library: `ConceptDetail`, `RecallByText` and `RecallByNames` (with `TextRecall` and `TextRecallHit`),
  `RecordFuzzyReport` and `AddRecordTags`, `CompareToJSONL` (with `DBComparison`, `TableDiff` and
  `RowDifference`), `DiffDatabases`, `PrepareMergeScratch` (with `MergeScratch`),
  `DetectIdentityIssues` and `CheckpointAndCopy`. `RecallByConceptNames` is unchanged and ranks the
  same way; `RecallByText` adds a project filter, the project and matched concepts on every hit, and
  the list of linked projects.

### Changed

- **`kb project add` refuses a name that already exists** (DR-0055): exit 1, `project "NAME" already
  exists (id=N)`, and nothing is written. It used to print "added", exit 0, drop the requested status
  and description, and move `updated_at`. **A script that re-ran `kb project add` and relied on exit 0
  now gets 1.** The library's `AddProject` is unchanged.
- **`kb project add NAME DESC --status X` is a usage error** (exit 2, "must come before NAME") instead
  of storing `DESC --status X` as the description. `--` before NAME keeps a flag-looking word as text.
- The detection half of `kb merge` (copy, normalise, collision and divergence reports) is now a
  read-only library pipeline, `PrepareMergeScratch` and `DetectIdentityIssues`, shared with
  `check-db`. `merge`'s output is unchanged, guarded by golden tests captured before the move.
- Harvey's `recallKB` calls `RecallByText`, the same call `kb concept recall` makes.

### Fixed

- **`kb import` no longer rewrites an observation kind outside the vocabulary to `note`** (DR-0054).
  The kind is kept and reported as a `warning:` line (a `Warnings` list under `--json`); the run
  exits 0. This also removes a false `kb check-db` "diverged" whose recommended fix would have
  corrupted the dump.
- A record file that does not parse is now exit 65 (wrong content) from `kb record set-status`,
  `kb record supersede`, `kb project rename` and `kb record fuzzy-tag`, where the first three exited 2.
  The file's content is what is wrong, not the command line.

### Upgrade notes

- Nothing that worked changes, apart from the malformed record file exit above. A script that treated
  2 from `record set-status` or `supersede` as "bad command line" will now also see 65 for a record
  file it cannot parse.
- `kb concept show`, `kb concept recall`, `kb record fuzzy-tag` and `kb check-db` did not exist before,
  so a script that called them got exit 2 (unknown verb) and now gets a real answer.

## v0.0.14 — 2026-09-25

Everything below is written and tested red first. The decisions are workspace DR-0003 and
knowledge DR-0045 to DR-0050.

`kb` now tells a script *what kind* of failure it was from the exit number alone, and
a batch of inputs that were accepted silently are refused. The exit codes follow one
convention for every command-line tool in the workspace (workspace DR-0003): 0 and 1
answer the question that was asked, 2 says the command was wrong, and the `sysexits(3)`
numbers above that say what went wrong. Read **Upgrade notes** before updating a script.
The whole change was checked by running the v0.0.13 build alongside the new one, 387
commands in plain and `--json` mode, on a copy of the real database.

### Added

- **Removal verbs** (DR-0050), so a mistake is fixable without raw SQL, which skips the search
  index: `kb project delete NAME` (for a stray empty project; a project that owns any observation,
  record or document is always refused, `--force` or not, and `--force` removes only its concept
  links), `kb observation delete ID` (refused while it has concept links, source links or
  supersessions; `--force` removes them), `kb document delete ID` (refused while any section's
  summary is reviewed, since that is human-gated data; `--force` deletes anyway) and `kb record
  delete RECORD_ID` (only once the record's file is gone, because `ingest` is additive and the file is
  the truth; `kb` never deletes a decision record from disk). `kb unlink project|observation|source`
  is the inverse of `link` and `source link`. Each takes `--dry-run`, refuses with what and how many
  (exit 1), and treats a target or link that is not there as exit 1, not success. A delete is local to
  one database: `kb merge` and `kb import` from a database that still has the row bring it back. Library:
  `DeleteProject`, `DeleteObservation`, `DeleteDocument`, `DeleteRecord`, their `...Usage` functions, the
  three `Unlink...` functions and `InUseError`.
- **Exit codes** (DR-0003, DR-0047, DR-0048, DR-0049): 0 success; 1 a normal negative
  answer (not found, no results, a stale index, an operation the current state forbids);
  2 usage; 65 wrong content; 66 a missing input or workspace; 69 an unreachable service;
  70 an internal error; 73 an output that cannot be created; 74 an I/O error; 75 a locked
  database; 77 permission denied. An error nothing classified is 70, never 1, so a gap
  shows as an internal error. The main page's EXIT STATUS section lists them.
- The `--json` error object carries the class and the number beside the message:
  `{"error": "...", "class": "no_input", "code": 66}`.
- Library: `ErrInvalid`, `ErrNotFound`, `ErrInUse`, `ErrConflict` (markers matched with
  `errors.Is`, message text unchanged) and `RetractionCheckError`.
- `kb source add` checks what it is given (DR-0045): a blank title, a `--published`
  that is not `YYYY`, `YYYY-MM` or `YYYY-MM-DD`, a `--url` that is not absolute, and a
  `--doi` that is not the bare `10.NNNN/suffix` form are refused. The DOI check matters:
  `check-retractions` sends the DOI to Retraction Watch, and a mistyped one used to read
  as "not retracted".

### Changed

- **Bulk commands do everything they can, then exit with the class of the first failure**
  instead of 0: `kb ingest` (65 for a record that does not parse or two files claiming
  one identity, 77 for one it may not read), `index --all` (a corpus that could not be
  indexed outranks a stale one), and `source check-retractions` (69, after trying every
  source). The summary is still printed, in `--json` too. A record that failed to insert
  is counted as failed only; it was counted as added as well.
- `source check-retractions` stamps `last_checked_at` only on a source it got an answer
  for. It used to stamp the ones it could not reach and report them checked. The `--json`
  result gains `failed`.
- A project or concept name is one line (DR-0046): surrounding whitespace is trimmed,
  any interior run of whitespace (a newline, a tab) becomes a single space, and a control
  character is refused. A hard-wrapped `[[wikilink]]` in a document or record is now the
  ordinary one-line concept; it used to mint a second concept with a newline in its name.
- `--` ends flag recognition for `record`, `document`, `ingest` and `source add` too
  (DR-0046), so a dash-leading title or path can be given.
- `kb merge` refuses a zero-byte input whether or not a `-wal` sits beside it (DR-0046):
  SQLite discards that WAL on opening an empty file, so the allowance protected nothing,
  and merge used to exit 0 with no rows and delete the `-wal`.
- `record new` and `record set-status` refuse a trigger, kind or status outside the
  vocabulary unless a record already carries it (DR-0045, DR-0048); they wrote it
  silently before. `record list` filters keep their lookup behaviour (exit 1).
- Failures before a verb runs (no workspace, the database will not open, the debug log)
  are reported like any other error, so they honour `--json` and carry a class.
- `kb search` and `kb init` read a flag-shaped first argument as a mistyped option
  (exit 2), and take a dash-leading term or path after `--`.

### Fixed

- Silent successes: `source retract 99` and `source remove 99` on an id that does not
  exist exited 0; `source link` and `link observation` with a missing id failed with a
  raw foreign-key error (74); `concept suggest --limit -1` was accepted; `kb init --bogus`
  created a workspace in a directory named `--bogus`; `kb search --json foo` searched for
  the text and answered "no results"; `kb ingest` with failed records exited 0.
- Refusals the current state forces are exit 1, not an internal error: a rename onto a
  name that exists, a project that still owns records, a section not yet drafted.
- A SQLite constraint violation is wrong data (65), not an I/O failure (74): an ingest
  under the wrong workspace root now says so.
- `document frontmatter --accept-keywords` with an unknown keyword is a usage error.
- `agents/skills/review-knowledge-base` passed `--db` to `kb index`, which has refused it
  since v0.0.13 (exit 2), and its `|| true` hid the failure: the index check never ran.

### Upgrade notes

For scripts. **Exit 1 no longer means "anything went wrong".** It is the normal "no"
(not found, nothing matched, a stale index, refused by the current state), as it is for
`grep` and `diff`. A script that treated any non-zero as failure is unaffected. One that
treated 1 as "the command failed" now also has to handle 2 and the numbers above it.

| What happened | v0.0.13 | now |
|---------------|---------|-----|
| A bad value on the command line: unknown observation kind or project status, a blank name, a bad `--published`, `--url` or `--doi`, a negative `--limit`; an unknown record status, trigger or kind given to `record new` or `set-status` | 1, or 0 (`record new`, `source add`) | 2 |
| A named input or the workspace is missing (`ingest`, `import -in`, `merge`, `index`, no `agents/knowledge.db`) | 1 | 66 |
| Wrong content: a malformed record, JSONL or document; a file that is not a knowledge base; a zero-byte merge input; a merge collision; a constraint violation | 1 | 65 |
| `ingest` with records that could not be ingested | 0 | 65, 77 or the first failure's class |
| An output cannot be created: `merge -out` exists, `export -out`, `init` | 1 | 73 |
| An I/O error; a locked database; permission denied | 1 | 74; 75; 77 |
| `check-retractions` with lookups that failed | 0 | 69 |
| `source retract` or `remove` on an id that does not exist | 0 | 1 |
| Not found, `search` finds nothing, a stale index, a concept or source still linked | 1 | 1 (unchanged) |
| An internal error | 1 | 70 |

- `--json` failures before the verb runs (no workspace, an unreadable database) are now
  JSON on stderr; they were plain text.
- `kb search` and `kb init` refuse a flag-shaped first word; `kb search -- -x` searches for
  a dash-leading term.
- `record set-status ID STATUS` refuses a status outside `proposed`, `accepted`,
  `superseded`, `rejected` and `cancelled` that no record carries.
- The three knowledge skills in `agents/skills/` branch on the new codes; a skill or script
  that ran `kb --db PATH index ...` must drop `--db` (it has been refused since v0.0.13).

The new removal commands change no existing status. A script that used `sqlite3` to delete a row
still works and still skips the search index; `kb` now has a supported form.

For library callers:

- `AddSource` trims and validates (`ErrInvalid`); `RemoveSource`, `RetractSource`,
  `LinkObservationSource`, `LinkObservationConcept` and `LinkProjectConcept` return
  `ErrNotFound` for an id that is not there (`RetractSource` and `RemoveSource` returned
  nil); `RemoveSource` on a linked source is `ErrInUse`.
- `CleanName` collapses interior whitespace and refuses control characters.
- `CheckRetractions` returns a `*RetractionCheckError` after checking every source when
  some could not be checked, and its `checked` counts the answered ones only.

## v0.0.13 — 2026-09-24

A sweep for commands that answer a mistake with success. Every verb was run
with empty, malformed, unknown and surplus input against a copy of the real
database, and each one that exited 0 for input it had not understood, or lost
part of it, is fixed, along with the `kb search` hyphen bug found while testing
Harvey's `/kb search`. Several changes are visible to scripts: usage errors now
exit 2, unknown flags and surplus arguments are refused instead of dropped, and
three verbs that ignored `--db` now refuse it. Read **Upgrade notes** before
updating a script. The decisions behind the changes are DR-0040 to DR-0044.
Every fix below was written red first, and the command-line changes were
checked by running a build from before the change alongside the new one, on a
copy of the real database.

### Added

- `CleanName(kind, name)`, exported (DR-0042): trims surrounding whitespace from a
  project or concept name and refuses one that is empty afterwards. It is the
  one definition of a usable name, shared by the library and the CLI.
- `DistinctRecordValues(field)` (DR-0043): the values a record's `status`, `kind`,
  `trigger` or `initiative` actually takes in this database, sorted and
  without the empty string. The field name is spliced into SQL, so only those
  four are accepted. It exists so `record list` can tell a typo from a real
  filter that matches nothing.
- An ARGUMENTS section in `kb(1)` (DR-0041): global options go before the verb,
  a name that begins with a dash follows `--`, and free text after a verb's
  fixed arguments is taken as typed. EXIT STATUS now says exactly what 1 and 2
  mean.

### Changed

- **Usage errors exit 2** (they exited 1; DR-0040). `kb -help` had always
  documented 2 for "usage error", but only an unknown verb produced it, so a
  script could not tell "fix the command" from "handle the result". Exit 2 now
  means the command line itself is wrong and nothing was attempted: an unknown
  verb, subverb or flag, a missing or surplus argument, a flag without its value
  or with one that does not parse, a malformed id, a missing required flag. Exit
  1 stays for a command line that was fine and a result that was not: not found,
  no results, a value the knowledge base rejects (an unknown kind or status), a
  database error. Over 67 commands run through the old and new binaries, 35
  changed from 1 to 2, all of them real mistakes, and the other 32 kept their
  codes. About 75 error sites were converted; a mechanical edit of mine dropped
  a word from one message and was caught by auditing the diff.
- **Unknown flags and surplus arguments are refused** (they were dropped;
  DR-0041). Of 25 verbs probed, 15 accepted a bogus flag and 19 ignored an extra
  argument; all 25 now refuse both. The damage was real: `source add T more
  words` stored the title `T` and lost the rest, `record new --title A decision`
  kept only `A`, `source link 1 1 --relationship` with no value linked anyway,
  and `project list --json` printed plain text and exited 0, ignoring the
  option. A global option after the verb is now refused with a message saying it
  goes before it (`kb --json project list`). Verbs with plain positionals check
  their fixed arguments for flag shape and their count; FlagSet verbs check
  their leftovers; the `record` verbs check for exactly the arguments they take.
  **A name that begins with a dash now needs `--`** on the verbs that take one
  (`kb project show -- -name`), as `concept delete` already did. Free-text tails
  are unchanged: `project set-description P a -x b`, a retraction note and an
  observation body may contain dashes. Over 65 commands the old and new binaries
  left an identical database and identical exit codes, apart from the two
  intended cases.
- **`init`, `index` and `merge` refuse `--db`** (DR-0041). None of them opens
  the ambient database, and `--db` was dropped silently: `kb --db rt.db init`
  reported success and created `./agents/knowledge.db`, and `rt.db` never
  existed. Refused rather than honoured because `--db` names a database file
  while `init` creates a workspace, and any verb that does use the database
  already open-or-creates an explicit path. `kb --db x init -help` still prints
  the page.
- **`record list` validates its filters** (DR-0043). Every mistake used to read
  as `no matching records`. A `--status`, `--kind`, `--trigger` or
  `--initiative` that no record carries and the vocabulary does not list is now
  an error naming what is known; `--project` naming no project is an error
  listing the known ones; `--since` must be a real `YYYY`, `YYYY-MM` or
  `YYYY-MM-DD`; and `--workspace` with `--project` is refused, since
  workspace-tier records have no project. The vocabularies are documented rather
  than enforced, so a value outside them that some record does carry still
  filters, and a value inside them that matches nothing is still a valid empty
  answer. On a copy of the real 44-record database, 16 valid filters were
  byte-identical and 9 mistakes became errors.
- **Project and concept names are trimmed, and a blank name or observation body
  is refused** (DR-0042). `kb project add '  '` created a project named two
  spaces, `kb concept add ''` an empty concept, and `kb observation add ... ''`
  an empty body; all three then showed up in every list, and `' harvey '` was a
  second project beside `harvey`. This is in the library, so ingest, Harvey and
  a script get it too. An observation body is only refused when blank and is
  otherwise stored exactly as given. `import` and `merge` use raw SQL and are
  unchanged, so an existing database with such rows still loads.
- `kb search ''` and `kb search ' '` are usage errors (exit 2, DR-0040,
  DR-0041), not `no results`.

### Fixed

- **`kb project rename demo ''` corrupted a project that owns records**
  (DR-0042). The command rewrites every owned record's `project:` frontmatter
  before the library sees the new name, so a blank name wrote `project: ""` into
  each file, renamed the row to an empty string, and the next ingest hit `UNIQUE
  constraint failed: records.uuid`, the deadlock DR-0026 exists to prevent. The
  name is now cleaned before any file is staged, so the files and the row cannot
  disagree about it, and `--dry-run` refuses too. Found while verifying the name
  fix on a real scratch corpus.
- **`kb merge` succeeded on inputs that do not exist** (DR-0044). `kb merge -a x
  -b y -out z` with neither present exited 0, created zero-byte `x` and `y`, and
  wrote a schema-only `z`, so a mistyped `-a` merged an empty database and
  reported success. Cause: each input was opened with `sql.Open` and a pragma,
  and SQLite creates a missing file. Now a missing input (exit 1, naming the
  flag and path), a directory or other non-file, and a zero-byte file are
  refused before anything is opened, as is `-a` and `-b` naming the same file by
  any spelling or symlink (exit 2). A directory used to fail with SQLite's
  `unable to open database file: out of memory (14)`. A refused merge changes
  nothing on disk, and a test compares the directory before and after. A
  zero-byte main file with a non-empty `-wal` is not refused; that state could
  not be produced with this driver, so it is a defensive allowance, not an
  observed case. A real merge of the actual database with an older backup gives
  an identical 14-table summary and identical merged content (518 rows
  compared).
- **`kb VERB SUBVERB -help` did something different for every verb** (DR-0041).
  `project add -help` printed `kb: flag: help requested` and exited 1, `project
  show -help` looked up a project named `-help`, `document frontmatter -help`
  tried to open a file called `-help`, and `record list -help` said `unknown
  flag`. It now prints the verb's page and exits 0, before any database is
  opened, so it works outside a workspace and creates nothing. A help flag after
  other flags (`project add --status active -help`) is answered too. It is not a
  scan of every argument: `kb observation add --project p note pass -h to it`
  still records its body. Checked over 33 subverbs in three spellings.
- **`kb search` failed on any term containing a hyphen** (`map-reduce`,
  `JSON-L`, `cross-machine`) with `SQL logic error: no such column: reduce`,
  because FTS5 reads `a-b` as `a` minus column `b`. v0.0.11's punctuation fix
  retried only on a syntax error, so a hyphen slipped past it. `Search` now
  retries once as a quoted phrase on any failure of the raw term; a trailing `*`
  stays outside the quotes so prefix search still works, and the documented
  syntax (AND, phrases, NOT, OR, prefix) is unchanged. Of 23 terms run against a
  copy of the real database, 11 gave identical results and 12 that errored now
  return results (`map-reduce` 4, `JSON-L` 17, `cross-machine` 30). Harvey's
  `/kb search` calls the same function and is fixed with it.
- `TestImportJSONL_SameNameDifferentUUIDMergesUnderLocalProject` failed about
  one run in 40 (test only; no product change). It asserted that the local
  project's description wins a tie, but `updated_at` has one-second resolution
  and DR-0025's last-writer-wins correctly lets the incoming row win when the
  clock ticks between the two creations. Both timestamps are now pinned, and
  the two cases that used to happen only by accident, newer incoming wins and
  an exact tie keeps the local row, are tests of their own. The old test failed
  3 of 3 with a forced tick; the new ones pass with it, and 600 runs are
  clean.

### Upgrade notes

For scripts:

- Exit 2 now means a usage error. A script that treated any non-zero as failure
  is unaffected. One that tested for exactly 1 to mean "not found" still gets 1
  for a lookup that found nothing, and now gets 2 for a mistyped command line.
- `--json`, `--db` and `--debug` go before the verb. After it they are refused,
  where they used to be ignored (`--json` after the verb printed plain text).
- A name that begins with a dash needs `--`: `kb project show -- -name`.
- `kb --db PATH init`, `index` and `merge` are refused. Use `kb init PATH`, and
  `merge`'s `-a`, `-b` and `-out`.
- `record list` exits 1 for a typo'd `--status`, `--kind`, `--trigger`,
  `--initiative` or `--project`, and 2 for a malformed `--since`. A script that
  relied on those returning an empty list should check for the value first.
- `kb merge` fails on a missing or empty input instead of merging an empty
  database. A zero-byte `.db` left by an earlier failed merge can be deleted.

For library callers:

- `AddProject`, `AddProjectWithStatus`, `AddConcept`, `AddConceptWithIdentifier`,
  `ResolveConceptName`, `RenameProject`, `RenameProjectRow` and `RenameConcept`
  trim the name and return an error for a blank one. `AddObservation` and
  `AddObservationWithSource` return an error for a blank body. A caller that
  passed untrimmed names now gets the trimmed name's row, not a new one.
- New exports: `CleanName` and `DistinctRecordValues`.

## v0.0.12 — 2026-09-23

The corpus-improvement toolchain moves out of `cmd/kb` and into the
importable `knowledge` package, so a second program can drive it in-process
instead of shelling out to `kb`, plus a concept delete verb, a `cancelled`
record status, and a sweep of bugs that only showed up by running a build from
before each change against the new one on real data. Every fix below was
written red first, and each move was checked by diffing the old binary's output
against the new one, byte for byte.

### Added

- **The workflow logic is now library API** (DR-0035). `cmd/kb` is `package
  main`, so everything implemented there was reachable from exactly one caller,
  the `kb` binary. It moved into the root package as exported functions that
  take text or bytes and return results, never touching `flag`, `io.Writer`,
  `os.Exit` or a file, so a consumer's own permission layer stays in charge of
  its writes. Each of the verbs below is now flag parsing, one library call and
  rendering, and its output and `--json` shape are unchanged. Record ingest
  (`kb ingest`) was not part of this move and stays in `cmd/kb`.
  - `IngestDocument` with `DocumentIngestOptions`/`DocumentIngestResult`:
    create or reconcile a document, tagging and density-scoring each section.
    The path is stored exactly as given and `DocumentByPath` is an exact match,
    so a caller must pass one form consistently.
  - `TagDocumentText`, `EligibleTagConcepts`, `FuzzyEligible`,
    `FuzzyTagDocumentText` and `FuzzyTagInsertion`: text in, text out, for
    `document tag` and `document fuzzy-tag`. `StripCodeSpans` is exported too.
  - `SuggestConcepts` with `ConceptSuggestions`, `ConceptCandidate` and
    `NearExistingMatch`, and `CandidateTerms`, the one definition of a
    candidate word that concept suggestion and the frontmatter keyword scorer
    share.
  - `ProposeFrontmatter` and `ApplyFrontmatter`, which take the file's bytes
    and return the new bytes. Git access sits behind a `Provenance` interface,
    with `GitProvenance` as the default and this module's only `os/exec`, so a
    caller can supply its own authorship and dates, and tests need no real
    repository. `ApplyFrontmatter` creates a new-candidate keyword's concept
    before returning (never on a dry run).
- `kb concept delete NAME [--force] [--dry-run]` (DR-0039), backed by
  `ConceptUsage`, `DeleteConcept` and `ConceptInUseError`. There was no way to
  remove a concept, so a junk one had to be deleted with raw SQL, which skips
  the search index. NAME matches exactly, including case. A concept still
  linked to a project, observation, record or document section is refused with
  the counts unless `--force`, which removes only the links. `--` lets a name
  that looks like a flag (`---`) be deleted. Deletion is local to one database,
  with no tombstone: the command's output and `kb-concept(1)` say that a
  `merge` or `import` from a database that still has the concept brings it
  back, and that a file still naming it recreates it when that file is next
  ingested after it changes (an unchanged file is skipped) or on a rebuild.
- `cancelled` joins the record `status` vocabulary (DR-0038): adopted, then
  abandoned. It differs from `rejected` (never adopted) and `superseded`
  (replaced), and needs no replacement record. The reason goes in the record's
  body, by convention. `kb help record` documents it.

### Changed

- **Concept names that begin or end in punctuation now match** (DR-0037).
  `C++`, `F#` and `.NET` could never match a mention, because the matcher was
  `\b` + name + `\b` and `\b` only fires between a word character and a
  non-word one; and `.NET` matched inside `ASP.NET`. A mention now counts when
  it is not glued to an ASCII word character on either side, which is exactly
  what `\b` meant for a name that starts and ends with a letter: a differential
  test against the old regex agrees on 4,000 random strings. A name with no
  letter or digit never matches, or a junk concept such as `...` would match
  every ellipsis. This reaches `MatchConceptNames`, `MatchConceptNameCounts`,
  `RecallByConceptNames`, tag density, density-linking and `document tag`.
- **A wikilink inside a code span or fenced block no longer mints or links a
  concept**, in both document and record ingest (DR-0037). Documentation about
  wikilink syntax was minting junk concepts (`...`, `recall: ...`); over 159
  real documents ingest went from 213 concepts to 147 with none newly minted,
  and all 66 that stopped were examples inside code. A database ingested with
  v0.0.11 may still hold some; `kb concept delete` removes them.
- **`document fuzzy-tag` proposes far fewer false matches** (DR-0036). A dry
  run over 159 real documents against the real vocabulary returned 614
  proposals, most of them noise: `fts` for `its` (96 times), `drift` for
  `draft` (47), `madr` for `made`, and distance-2 substitutions like
  `retirement` for `requirement`. A concept shorter than 6 letters is no
  longer fuzzy-matched without `--concept`, and a distance-2 match needs a
  6-letter shared prefix. That took 614 to 224 proposals, all 14 measured false
  positives to zero and kept all 10 measured true positives. The constants
  are provisional. A short concept's plural (`merge` for `merges`) now needs
  `--concept`.
- **`concept suggest` requires terms to share a first letter** to be treated as
  spelling variants or near-existing (DR-0036), which removes
  `nested ~ testing`, `nesting ~ testing` and `around ~ grounding`, and stops
  `preference` clustering into `reference` and `treats`/`treating`/`treated`
  into `created`.
- `document frontmatter --accept-keywords` accepts a name only if it is a known
  concept or one of the report's proposed new candidates, checked before
  anything is created or written (DR-0036). It used to write any string into
  the file and mint a real concept for it, and it did so under `--dry-run`.
- The `--debug` trace for the lifted verbs is coarser: one event at the call
  boundary rather than one per internal KB call, and `concept suggest` logs the
  candidate count rather than the item count.

### Fixed

- **Output that changed between identical runs** (DR-0037), found by repeating
  every verb and by an audit of each `range` over a map. Five sites: known-
  concept proposals in `document frontmatter` (now sorted); `--accept` and
  `--set` writing new frontmatter keys in map order, which changed the key
  order written into users' files (two orders in eight runs; now the fixed
  order title, author, dateCreated, dateModified); the unknown `--set` field
  named in an error; `RemovedHeadings` after a re-ingest, in text and `--json`
  (now the old document's own order); and the notes `project rename` prints
  when index refreshes fail (now sorted by directory). A pre-fix build gave 12
  different outputs in 12 runs of the same script; this one gives one.
- `document frontmatter --dry-run` with a new-candidate keyword created the
  concept in the database while leaving the file alone (DR-0036).

## v0.0.11 — 2026-09-23

Three new corpus-improvement features, plus a search bug fix — fuzzy
near-miss tagging, a frontmatter provenance generator, and fuzzy
candidate clustering, each of which surfaced and fixed a real
self-contradiction in its own design doc before shipping, verified by
hand rather than trusting the design's own worked examples.

### Added

- `kb document fuzzy-tag --project NAME [--concept NAME,...] [--dry-run]`
  (DR-0032) catches what `tag`'s exact whole-word matching can't: a
  typo, plural, or simple tense variant of a known concept's name
  (Levenshtein distance, not paraphrase). Inserts a footnote marker at
  the near-miss and a footnote definition carrying the canonical
  `[[Concept]]`, rather than bracket-wrapping the near-miss text itself,
  so `ResolveConceptName` never mints a duplicate concept from a
  misspelled or inflected form. `retrieval.go` gains the exported
  `LevenshteinDistance`/`StripCommonSuffix` primitives, shared with
  fuzzy clustering below. Live-smoke-tested against a real scratch
  document; a follow-up review caught and fixed a real corruption bug
  before release — two near-misses in the same section spliced a later
  footnote marker *inside* an earlier one's own definition text, from a
  single running byte-offset delta that overcorrected.
- `kb document frontmatter PATH [--accept FIELD,...] [--accept-keywords
  NAME,...] [--set FIELD=VALUE] [--dry-run]` (DR-0033): propose-then-
  accept `title`/`author`/`dateCreated`/`dateModified`/`keywords` for
  one document, deriving signals from the document's own prose and
  git/filesystem provenance — this module's first `exec.Command`
  dependency. `title`/`author`/`dateCreated` are absent-only, never
  overwritten once present; `dateModified` is the one exception, always
  refreshed on an accepted run. `author` is a layered signal (a byline
  in the prose, then git's earliest-commit author, then `git config
  user.name`), shown together when they disagree rather than collapsed
  to one guess. `keywords` diffs the current list against known-concept
  mentions and new candidate terms distinctive to the document itself,
  fixing an idf-degeneracy bug the design doc flagged in its own draft.
  Live-smoke-tested against a real git-tracked project; a follow-up
  review caught and fixed two bugs — an explicitly-empty frontmatter
  value (`title: ""`) locked a field from ever being filled in, and
  `--set FIELD=` (an explicit empty value, documented as bypassing the
  absent-only rule) silently no-op'd instead of writing.
- Fuzzy candidate clustering for `kb concept suggest` (DR-0034):
  spelling variants of the same underlying term (`chunking`/
  `chunkings`/`chunked`) now merge into one candidate before scoring,
  not after, so a signal split across variants no longer falls
  individually below the occurrence/distinctiveness floor. A candidate
  fuzzy-close to an already-known concept is excluded from candidacy
  entirely and reported in a trailing near-existing section — that's
  `fuzzy-tag`'s job, not this command's. `--json`'s shape changes from a
  bare array to `{"candidates": [...], "near_existing": [...]}` — a
  breaking change for any existing consumer. Live-smoke-tested against
  the real `agents/knowledge.db`, which found a second problem beyond
  the shared design correction: a flat distance-1 threshold with no
  length floor produced heavy false-positive clustering on short common
  words (`table`+`stable`+`able`, `old`+`cold`+`told`+`hold`+`fold`),
  fixed with a length gate.

### Fixed

- `kb search TERM` threw a raw SQLite error (`fts5: syntax error`)
  instead of a normal no-results outcome for any term containing bare
  punctuation FTS5's own query grammar treats as significant (a `.` in
  a version string, the case found). `Search` now retries once, quoting
  the term as an FTS5 phrase, but only when the first attempt fails with
  an FTS5 syntax error specifically, so `kb-search(1)`'s documented raw
  query syntax (multi-word AND, quoted phrases, `prefix*`) keeps working
  unchanged.

## v0.0.10 — 2026-09-18

The project-rename completion this module had refused to do since v0.0.9,
an answer to the foreign-ADR question open since 2026-09-15, and two
corpus-improvement verbs that surface candidates for a human to confirm
rather than committing anything themselves.

### Added

- `kb concept suggest [--project NAME] [--limit N]` (DR-0028), a
  read-only verb that scans every record body and document section body
  and prints candidate *new* concepts, ranked by corpus-wide
  distinctiveness — a TF-IDF shape: occurring several times, confined to
  relatively few items. It closes the half of corpus improvement that
  density-linking cannot reach, since `MatchConceptNameCounts` only
  matches against concepts that already exist and can never propose one.
  Never writes to the database. Live-tested against the real workspace
  corpus it is a roughly-50%-signal mechanical pass — `rename`,
  `harvey`, `divergence`, `collision`, `uuid` genuinely useful alongside
  generic nouns like `row` and `table` — so a human still curates.
- `kb document tag --project NAME [--concept NAME,...] [--dry-run]`
  (DR-0029), a pure file operation that gives that judgment somewhere to
  land in the corpus itself: it inserts an explicit `[[Name]]` wikilink
  at the first safe occurrence of each eligible concept in every
  already-ingested document for a project, so the next
  `kb document ingest` links it through the wikilink path that already
  exists. Eligibility reuses DR-0027's density threshold verbatim with no
  `--concept` given. A minimal position-based edit on the raw bytes, no
  parse-and-rerender cycle, excluding frontmatter, fenced blocks, inline
  code spans, anything already inside `[[...]]`, and — found live,
  smoke-testing against a real document — the document's own first H1.
  Both-or-neither across a project's document set; a second run is a
  no-op.
- Density-based concept linking on document ingest (DR-0027): a known
  concept mentioned more than once in a section, outside inline code
  spans and fenced blocks, is auto-linked. `tag_density` is deliberately
  left counting the unfiltered text — it is the raw signal the threshold
  is applied to, not the threshold's output.

### Changed

- `kb project rename OLD NEW` now completes for a project that owns
  records (DR-0026), lifting v0.0.9's outright refusal. The fix is
  smaller than either shape originally sketched: `records.project_id`
  never needs to change, since it is a stable foreign key and only
  `projects.name` moves, so the corpus rewrite is a pure file operation —
  every owned record's `project:` frontmatter edited in place,
  both-or-neither, `--dry-run` and `--root` supported — and the next
  ordinary `kb ingest` takes the UPDATE path rather than the INSERT that
  collided. New `RenameProjectRow` library method does the DB-only rename
  without the records-owning guard, called only after every file is
  confirmed rewritten.
- A colleague's MADR-format ADR is modeled as a **document**, not a
  record (DR-0027). We do not own its status and can never promote or
  supersede it. Answering it that way dissolves the identity collision
  the question had been stuck on — both dialects number from 0001, but a
  document never enters the records identity tuple at all — so the
  `dialect` column, the `external` scope value and the `--format madr`
  adapter are moot rather than deferred. Accepted cost, stated rather
  than glossed: a document cannot be cited from `relates_to`, so a record
  responding to a foreign ADR links it in prose.
- `ParseDocumentFile` falls back to a document's first true H1 when
  frontmatter supplies no `title:`, instead of the caller's filename
  (DR-0027). General rather than MADR-specific, but MADR is what
  surfaced it, having no frontmatter at all.
- `user_manual.md`'s verb table is current again — it was six verbs out
  of date (`ingest`, `record`, `index`, `document`, `init`, `topics`) and
  linked a `DECISIONS.md` removed when this module became the decision-
  record format's first conversion pilot. `kb(1)`'s DESCRIPTION and SEE
  ALSO now name records and documents too.

### Fixed

- `kb merge` could silently keep a stale project or concept name, or drop
  a side outright, depending on merge order, because `INSERT OR IGNORE`
  cannot distinguish a uuid collision from a name collision; `kb import`
  hard-failed the *entire* import rather than one row on the same
  collision (DR-0026). Conflict resolution for both moves from name-keyed
  to uuid-primary, reconciling `name` by `updated_at` the same way
  `description` and `status` already did, with a name-keyed fallback
  retained for two genuinely independent, never-synced entities that
  happen to share a name. Both were traced live, not merely suspected,
  and shipping the rename completion without them would have made the
  corruption risk worse by making the trigger routine.
- `kb index ROOT --all` descended into hidden directories (DR-0031), so a
  git worktree — which keeps a whole second copy of the tree under
  `.claude/worktrees/<name>/`, corpus and generated `index.md` included —
  was reported as a corpus in its own right. Under `--check` that is a
  duplicate of a corpus already listed; in write mode `--all` would have
  *rewritten* the worktree's copy, editing a throwaway tree instead of the
  real one. The two-signal rule added last release could not catch it:
  a worktree copy satisfies both signals correctly, because it is a
  byte-identical copy of something that genuinely is a corpus. The walk now
  prunes any dot-prefixed directory, but never `ROOT` itself, so naming a
  hidden directory as `ROOT` still finds the corpora inside it. Found
  running `--all` live against `~/WorkLab`, where it reported 8 corpora
  where 6 was right.
- `TestParseRecordFile_RoundTripsEveryLiveRecord` (DR-0030) named five
  fixed corpus paths, three of which went stale when DR-0021's
  `agents/projects/<project>/decisions/` layout was rolled out. It had
  quietly stopped exercising four fifths of the live corpus — 54 records
  of 267 — and reported that as a count shortfall rather than a discovery
  failure. Corpora are now discovered rather than listed, using the same
  two-signal rule `kb index --all` settled on (a record-shaped filename
  *and* real frontmatter in the file), which also keeps a foreign MADR
  corpus out of a round-trip test it would fail by construction. The
  remembered count floor is gone, in favour of the per-file property the
  test was always really asserting — the same lesson DR-0015 drew.

## v0.0.9 — 2026-09-17

Rename verbs for projects and concepts, cross-machine reconciliation for
their mutable fields, and a multi-corpus mode for `index.md` — three items
closed out of `TODO.md`, two of them correcting their own original
diagnosis along the way.

### Added

- `kb project rename OLD NEW` and `kb concept rename OLD NEW` (DR-0024)
  replace the only prior route, raw SQL against `projects.name`/
  `concepts.name`. `project rename` refuses if `NEW` already exists or if
  the project owns any records — a live repro showed that renaming a
  project with a corpus and then re-ingesting it silently mints a phantom
  project under the old name and duplicates the record under it, data
  corruption rather than just a stale search label. `concept rename` has
  no such corpus to desync and ships unconditionally beyond the name
  collision every rename needs. Both reuse `refreshProjectFTS`/a new
  `refreshConceptFTS` so search never lags a rename.
- Cross-machine last-writer-wins for a project or concept's mutable
  fields (DR-0025). `concepts` gains `updated_at`; `kb merge`'s conflict
  path becomes `INSERT OR IGNORE` for new rows plus a guarded
  `UPDATE ... FROM ... WHERE incoming.updated_at > existing.updated_at`
  for existing ones, so whichever side is actually newer wins regardless
  of which side is applied first. `kb import` gained the matching
  comparison. Observations needed none of this — DR-0023 already resolved
  observation correction via supersession.
- `kb index ROOT --all [--check]` discovers every corpus under `ROOT`
  that already has an `index.md`, refreshes or checks each one, keeps
  going past an individual corpus's failure, and exits non-zero if any
  needed attention — closing the index-staleness item's multi-corpus
  half. Running it live against the real workspace caught a bug before it
  shipped: matching on the filename alone picked up unrelated `index.md`
  files (a docs site, a blog) and would have silently overwritten them in
  write mode. Fixed by requiring both a content-heading match and an
  actual record file in the directory.

## v0.0.8 — 2026-09-16

A bug-fix-and-small-features release: closing the `index.md` staleness gap
at its source, and giving observations a correction path.

### Added

- `kb index PATH --check` compares a fresh render against `PATH/index.md`
  byte-for-byte and fails with "does not exist" or "is stale" instead of
  writing, naming `kb index PATH` as the remedy — same exit-code convention
  as `kb search`'s fix last release.
- `kb observation update ID BODY...` gives observations a correction path
  they never had. It does not mutate the old observation — it inserts a
  new one (inheriting the original's project and kind) and links the two
  with a new `observation_relations` table, `record_relations`' own shape
  reused rather than reinvented (see DR-0023, `knowledge/decisions/`,
  which reverses DR-0012's original observations-stay-immutable stance
  after review found that an in-place edit destroys history and answers
  the amend-vs-supersede question by accident). The old observation's
  body is never rewritten, so history retention is free; no `updated_at`
  column was added, since the new observation's own `created_at` is the
  correction timestamp. `kb observation show ID` now resolves and prints
  `supersedes`/`superseded_by`, mirroring `kb record show`. `kb merge`
  and JSON-L export/import carry `observation_relations` from this
  release, not as a follow-on, per the standing rule that a table missing
  from the merge summary is a table whose loss goes unreported.

### Fixed

- `kb record set-status` and `kb record supersede` now refresh a corpus's
  `index.md` themselves after a successful write, via the new
  `regenerateIndexIfPresent`, closing the gap `--check` only detects. Only
  when one is already present — never creating one where a corpus hasn't
  opted in. Together with `--check`, this fixes `index.md` silently
  drifting from `status`/`kind`/`trigger`/`superseded_by`/title changes,
  which bit WorkLab twice.

## v0.0.7 — 2026-09-15

A bug-fix release: four defects found running v0.0.6 against real corpora
(clasm, WorkLab, caltechauthors), all in `kb ingest`'s re-run behavior plus
`kb search`'s exit code.

### Fixed

- `kb ingest` no longer leaves stale edges behind on re-ingest. A
  `relates_to`/`supersedes` entry removed from a record's frontmatter, or a
  `[[wikilink]]` concept tag removed from its body, is now actually removed
  from `record_relations`/`record_concepts` — previously both only ever
  grew, since re-ingest inserted what a file currently declared but never
  deleted what it no longer declared. The new `ClearRecordRelationsFrom`/
  `ClearRecordConcepts` (and `ClearDocumentSectionConcepts` for
  `kb document ingest`) run before every re-insert.
- `[[0007]]`/`[[DR-0007]]` in a record body — the natural way to write "see
  DR-0007" — no longer silently mints a junk concept named after the record
  id. It is now skipped with a warning pointing at `supersedes`/
  `relates_to`, the actual way to cite another record.
- `kb ingest` now updates a record's stored `path` when its file moves but
  its content is unchanged, rather than leaving `records.path` (and so
  `kb export`'s `agents/knowledge.jsonl`) silently stale. The "DR-%s was
  stored at %s" warning now fires only when content changes alongside the
  path, since a path change alone is an ordinary move, not a possible id
  collision. The message for a record with no file at its stored path no
  longer asserts deletion as the only explanation and recommends
  `kb record remove` outright — a moved file looks identical to a deleted
  one, and the old wording would have walked a user into deleting live
  records.
- `kb search` now exits 1, in both text and `--json` mode, when it finds
  nothing, matching the workspace's search-tool convention instead of
  exiting 0 with an empty result.

## v0.0.6 — 2026-09-13

Three related features, each building on the last, extend `knowledge`
toward a small-model-friendly knowledge base: inline concept tagging,
embedder-free concept-based retrieval, and narrative/article ingestion at
graduated abstraction levels.

### Added

- `kb ingest` resolves `[[Name]]` wikilinks in a record's body, and its
  previously-unused `tags` frontmatter field, into concepts linked via a
  new `record_concepts` table — case-insensitive via a new
  `ResolveConceptName` (kept separate from `AddConcept`/`kb concept add`,
  which stays exact-match, since a human typing a concept name at the CLI
  is a deliberate act, unlike capitalization in prose). `kb record concepts
  RECORD_ID` shows the result.
- New `retrieval.go`: `MatchConceptNames` finds known concepts mentioned
  (whole-word, case-insensitive) in arbitrary text, and
  `RecallByConceptNames` returns observations, records, and documents
  linked to a given set of concepts, merged and ranked by match count then
  recency — a cheap, embedder-free first pass for small/CPU-only models,
  not project-scoped.
- New `documents`/`document_sections` entity ingests narratives and
  articles (Markdown, Fountain, plain text — PDF is a reserved format
  value, not yet supported, since no text-extraction path exists anywhere
  in this workspace) at graduated abstraction levels: a document-level
  gist plus one row per structural section (Fountain scene headings via
  `github.com/rsdoiel/fountain`, the same module harvey already depends
  on; Markdown headings; a whole file for plain text), each with its own
  summary lifecycle (`unsummarized` → `drafted` → `reviewed`, mirroring
  decision records' own author/promote split) via new
  `kb document ingest/list/show/draft/review` verbs. Frontmatter
  (title/description/pubDate/author/keywords, matching antennaApp's own
  documented vocabulary) seeds metadata and an initial gist when present,
  without ever being required. Re-ingesting a changed file matches
  sections by heading text and flags a changed one `summary_stale` rather
  than discarding its summary; a heading with no match is reported, never
  deleted. Only a reviewed summary is ever indexed for search or returned
  as trustworthy content by `RecallByConceptNames`.
- All three features carry through `kb merge` and `kb export`/`kb import`
  — `record_concepts`, `document_section_concepts`, and
  `documents`/`document_sections` all appear in every portability path,
  per the project's standing rule that a table missing from the merge
  summary is a table whose loss goes unreported.

### Changed

- The independent hand-rolled CLI flag/positional parsers in `ingest`,
  `record`, `source`, and the new `document ingest` were consolidated into
  one shared `splitFlags` helper; `source add` now errors on an
  unrecognized flag instead of silently dropping it.

## v0.0.5 — 2026-08-28

Decision records now travel on every portability path — `merge`, `export`,
`import` — not just `ingest`. Before this, `records` and `record_relations`
were invisible to all three, so running `merge` (or an export/import round
trip) discarded every decision record while reporting success (DR-0013).

### Added

- `kb merge` carries `records`/`record_relations` in its union, reports a
  record collision keyed by identity (workspace, project, scope, record id)
  rather than by `project_id` or a project's own uuid, and reports a
  **content divergence** — same record, different text — without blocking
  the merge on it. `--json` gains `content_divergences` alongside
  `collisions_reconciled` and the per-table `tables` summary.
- `kb export`/`kb import` carry `record`/`record_relation` JSON-L lines. A
  `-project`-scoped export carries only that project's records; a
  workspace-tier record, having no project, appears only in an unscoped
  export (DR-0019). Import matches a record by identity, not uuid — two
  machines' ingest of the same file mint different uuids for it, so
  identity is the normal case for "already present," not the exception
  (DR-0018) — and resolves its project by name for the same reason.
- `CollisionReport`/`ReconcileCollisions`/`DivergenceReport`,
  `NormalizeForMerge` (migrates a merge scratch copy to the current schema
  before ATTACHing, so a database predating a table still merges).
- Every table `merge` carries now appears in its per-table summary, so a
  table that would lose rows says so.

`kb record new`'s default write location for project-scoped records moves to
`agents/projects/<project>/decisions/` (was `<project>/decisions/`), part of
a workspace-wide reorganisation moving process artifacts out of project
repositories (DR-0021). `kb` also stops silently creating an ambient
`agents/knowledge.db` in whatever directory it happens to be run from — a new
`kb init` verb is now the explicit way to start a workspace (DR-0021,
DR-0022).

### Added

- `kb init [PATH]`: creates a schema-only, idempotent `agents/knowledge.db`,
  the same shape as `git init`. Documented at `kb-init(1)`.
- `kb record new --dir DIR`: overrides the default write location for a new
  record, relative to `--root` like every other stored record path.

### Changed

- `kb record new --project P` (no `--dir`) now writes to
  `agents/projects/P/decisions/` instead of `P/decisions/`. `--workspace`
  scope is unchanged (`agents/decisions/`). Existing corpora under the old
  layout are not migrated by this change.
- Any verb resolved through the ambient default (no `--db` given) now fails
  with a message pointing at `kb init` or `kb import -in FILE` if
  `agents/knowledge.db` doesn't already exist, instead of silently creating
  one — fixes `kb record new`/`kb observation add`, run from inside a
  project directory, building a stray nested workspace. An explicit `--db
  PATH` and `kb import` keep today's open-or-create behavior unchanged.

### Notes

- DR-0013 through DR-0019 cover the records-portability effort's design and
  implementation decisions; DR-0021 and DR-0022 cover the record layout and
  workspace-init change. See `knowledge/decisions/index.md`.

## v0.0.4 — 2026-08-26

Adds Decision Record support: episode-scoped Markdown files with YAML
frontmatter, kept in a project's `decisions/` directory and indexed as
first-class rows, so the reasoning behind a decision is retrievable rather than
living only in files the knowledge base never reads. The format is specified in
`~/WorkLab/DECISION_RECORD_FORMAT.md`; this release is its reference
implementation.

### Added

- **Schema**: `records` and `record_relations`. A record's identity is
  `(workspace, project, scope, id)`. The workspace name is the directory name
  of the workspace root, derived from the path rather than written in a file,
  because every workspace has an `agents/decisions/` and two of them may each
  hold a DR-0001. Records are indexed into `kb_fts` with
  `source_type = 'record'`. Existing databases migrate lazily on open.
- **`kb ingest PATH`** — walks a tree of `NNNN-slug.md` records and resolves
  `supersedes`/`relates_to` in two passes, so forward references work. Additive:
  a record whose file has vanished is reported, never deleted. Never writes to
  a record file.
- **`kb record list|show|new|set-status|supersede|fmt`** — `new` scaffolds with
  `status: proposed`; `supersede` writes both sides and the relation together
  or not at all; `fmt` normalises a tree and never writes to the database.
- **`kb index PATH`** — generates `decisions/index.md`, one greppable line per
  record, newest first. Byte-identical to the Deno generator it replaces.
- **Standard options** `-help`, `-license` and `-version`, which `kb` had
  lacked entirely, declared through a `flag.FlagSet` so each is accepted in
  either dash form.
- **`kb help topics`** — the topic index. Named `topics` rather than the
  conventional `index` because `index` is a verb here.
- **Library**: `ParseRecordFile`/`RenderRecordFile`, `ListRecords`,
  `RecordByIdentity`, `RecordsByRecordID`, `RecordsUnderPath`, `NewUUID`,
  `Today`, and a `SourceType` field on `KBSearchResult`.
- **TUI**: browse a project's records read-only, with `r`.
- Man pages for `kb-ingest(1)`, `kb-record(1)`, `kb-index(1)`.

### Changed

- `kb search` labels a hit by its source table rather than its own kind, so a
  decision record reads `[record]` rather than `[decision]`.
- Informational commands no longer open or create a database. `kb index` joins
  `kb merge` in this, since it builds from the record files and never queries
  one — it had been leaving a database in whatever directory it ran in.
- The frontmatter struct declaration is the canonical format specification:
  field order, flow-styled sequences, and a double-quoted string type for the
  seven fields the format requires quoted, so every writer produces
  byte-identical output.

### Fixed

- A record path read from the database is confined to the workspace root before
  it is read or written. `filepath.Join` cleans a path without confining it, so
  a path reaching the database by some route other than ingest could otherwise
  have made `set-status` rewrite an arbitrary file.

### Notes

- Vocabularies for record `status`/`kind`/`trigger` are documented and reported
  against, **not** enforced: in a format several tools write to, a typo should
  be a fixable row and not a failed run. Observation kinds remain enforced,
  which is a deliberate asymmetry.
- Adds `gopkg.in/yaml.v3` as a direct dependency.
- Verified against 205 real records across five corpora, all round-tripping
  byte-for-byte.

## v0.0.3 — 2026-08-08

Adds JSON-L export/import: `ExportJSONL`/`ImportJSONL` in the knowledge
package, plus `kb export [-project NAME] [-out PATH]` and `kb import [-in
PATH]`. A portable, no-file-access alternative to `merge` — the resulting file
can be pasted, emailed or committed to git, then applied elsewhere with
`import`. Projects and concepts are matched by name (existing local rows win),
sources by identifier, observations and links by uuid, so re-importing the same
file is a no-op.

## v0.0.2 — 2026-07-28

Adds project status management: `AddProjectWithStatus` and `SetProjectStatus`,
plus a `--status` flag on `kb project add` and a `kb project set-status NAME
STATUS` verb, all validated against `concept`/`active`/`paused`/`concluded`.
`AddProject`'s default behaviour is unchanged.

## v0.0.1 — 2026-07-27

Proof-of-concept pre-release. Full CRUD API (projects, observations, concepts,
sources) with FTS5 search and cross-machine merge; `cmd/kb` ships a git/go-style
CLI with `--json` output and a read-mostly bubbletea TUI; `--debug` emits a
JSONL trace of every knowledge-base call and TUI event. Extracted from harvey's
`knowledge.go`/`knowledge_merge.go`.
