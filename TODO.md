
# Action items

- [x] The command line `kb ingest` should accept a project name or "workspace" to do the ingest from rather than requiring a path to the project or workspace *Done 2026-12-07, unreleased: `kb ingest NAME|workspace|DIR` reads only the workspace's `agents/` tree; a directory outside it is exit 2 (breaking: needs an upgrade note).*

- [x] For the individual Project view, tab/shift+tab or right/left arrow should be supported to cyclce through observations, concepts, records, plans and notes views *Done 2026-12-07, unreleased: the arrows show in the key line only when there is room (not at 80 columns).*

- [x] When browsing the projects, the list should be in alphabetical order, the order appears random right now. *Done 2026-12-07, unreleased: `Projects()` sorts by name ignoring case, so `kb project list` too.*

- [x] We need to improve the release process. Probably just integrate the `go release edit` into the sequence so the two levels of the reposities get handle correctly. Otherwise we can abandon the semantic or or turning it into a separate module in it's own github.com/rsdoiel namespace. *Done 2026-11-29 (v0.0.33): `release.bash` offers to publish the draft with `gh release edit --draft=false` and then tags the nested module itself; `semantic` stays nested. Not yet exercised against GitHub: the first real release is its live test.*

- [x] When reviewing a decision there should be an option to edit it which would then open the decision in EDITOR or VISUAL and allow editing before returning to the TUI *Done 2026-11-29 (v0.0.33): `e` edits a proposed record on a draft copy, shows a diff and writes it on `y`; accepted records are superseded, not edited.*

- [x] Plan should be browsable for a project in the TUI, like decisions and observation there needs to be a way from the TUI to edit the document like the proposal for being able to edit decisions from the TUI. *Done 2026-11-29 (v0.0.33): the project's Plans tab (`p`) lists its designs and plans; `e` edits them. The pre-existing plain plan and design files appear once they are migrated to records.*

- [x] Notes should be browsable for a project in the TUI, like decision records, concepts and observations. They also should be a means of editing them from the TUI like the proposal for editing decisions. *Done 2026-11-29 (v0.0.33): the project's Notes tab (`N`); Enter reads, `e` edits, `i` ingests notes on disk that are not in the database.*

## Bugs

- [x] **`kb record show` and `relates-to` say "no record DR-0013 in the workspace tier" for a record whose file is on disk but not yet *Fixed 2026-11-20 (fix (1), unreleased): `resolveRecordScoped` (`internal/cli/record.go`) looks for `NNNN-*.md` in the tier's decisions directory when the database has no such record and says `DR-NNNN is on disk (PATH) but not ingested; run kb ingest DIR`, exit 1; covers every record verb that resolves a reference. Test: `recordondisk_test.go`. Options (2) and (3) not done.*
  ingested, and `kb index` ("1 record indexed") does not change that.** Found 2026-11-18 (kb 0.0.31 `93cff1fe`) while writing workspace DR-0013; the
  author asked for it to be filed. *Reproduce* (scratch workspace, nothing else needed): `kb init .`; `kb record new --workspace --title T --trigger design`
  (prints `workspace/DR-0001 written to agents/decisions/0001-t.md (proposed)`); then `kb record show workspace/DR-0001` or
  `kb record relates-to workspace/DR-0001 workspace/DR-0001` gives `kb: no record DR-0001 in the workspace tier` (exit 1), and `kb record list --all`
  gives `no matching records`; `kb index agents/decisions` prints `1 record indexed to .../index.md` and `show` still fails; `kb ingest agents/decisions`
  then makes all of them work. *Cause:* by design, `record new` "writes the file; does not ingest it" (`kb help record`), and `index` regenerates
  `index.md` from the files without loading the database. `refInTier` (`ref.go`) knows only the database, so it reports a record that exists as a file
  the same way as one that does not exist at all. *Other record verbs (`set-status`, `supersede`, `concepts`) were not tried; they use the same lookup and probably behave the same.* *Why it bites:* the message names no next step, "indexed" reads as "now findable", and the sequence
  in the workspace CLAUDE.md (`record new`, then `ingest`, then `index` after a status change) is easy to run out of order; the author's session ran
  `index` first and then edited `relates_to` by hand instead of ingesting. *Fix to decide* (smallest first): (1) when `refInTier` finds nothing, look for
  `NNNN-*.md` in the tier's decisions directory and say `DR-0013 is on disk (agents/decisions/0013-....md) but not ingested; run kb ingest agents/decisions`,
  exit code unchanged (1, not found); (2) `kb index` warns for a record file that is not in the database, or says "N files written to index.md, M not
  ingested"; (3) `record new` ingests the file it just wrote (it writes the file anyway, and ingest is additive). Not a data-loss bug: nothing is written
  wrongly, and a hand-set `relates_to` survived ingest. Test-first (workspace DR-0007): a test that runs `record new` then `show` through the dispatcher
  and fails for the reported reason (the message), then the fix, then the whole suite. Whenever the exit codes change, review them (it should stay 1).
- [x] **`kb search -hybrid` gives the same results as `-semantic` for a sentence-length question: its lexical half ANDs every word,
  so it matches nothing and fusion has nothing to fuse.** Known and measured in part (kb observations 539 and 542; note
  `20261029-semantic-search-built-and-measured.md`: "an any-word variant was measured and not adopted"), reopened 2026-11-08 by
  larger sets in `agents/tmp/eval/` (not in git). Fix implemented 2026-11-08 per knowledge DR-0094 (proposed): `LexicalRankingWide` plus the hybrid path in
  `internal/cli/searchsemantic.go`, tests in `searchsemantic_test.go` files; gains smaller than the harness predicted (DR-0094 item 5), so
  tuning the any-word ranking was tried and changes nothing (DR-0094 item 5). *Committed 2026-11-08 as `b29ea20`; DR-0094 accepted 2026-11-09 (ticked 2026-11-09, unreleased).*
  *Cause:* `LexicalRanking` (`searchsemantic.go`) runs the query as typed against `kb_fts MATCH`, so FTS5 requires every word
  to appear in one row. Its only fallback (`quotedPhrase`) runs on an FTS syntax error, not on an empty result.
  *Why it was not adopted:* on the 34 labelled queries (written and labelled by the model, optimistic) any-word hybrid scored
  MRR 0.784 against semantic 0.821, with recall@5 and @10 slightly higher (0.789 and 0.897 against 0.756 and 0.883).
  *Correction, 2026-11-08 later:* the figures below ranked `-hybrid` among all rows and the fused methods among records only; ranked among records, with the harness fixed and re-run, `-hybrid` as shipped scores 0.42, 0.84 and 0.35 and as built 0.44, 0.89 and 0.44 (DR-0094 item 5).
  *New evidence* (RRF of semantic and an any-word OR, `evalset.AnyWord`, against `-hybrid` as shipped; MRR, use within 500 tokens):
  365 questions built from citing sentences 0.48 and 73% against 0.38 and 60%; 30 drafted questions 0.89 and 100% against 0.76
  and 97%; 12 author-approved paraphrased questions 0.43 and 67% against 0.29 and 58%. An AND-first variant that falls back to the
  OR when AND finds fewer than three rows scored 0.49, 0.87 and 0.43 on the same sets, so about the same.
  *Fix to decide:* AND first, as today, and only when it finds fewer than a few rows and TERM is plain words, run the any-word OR
  and rank by `bm25`. That leaves every query that works today unchanged, including a TERM written in FTS5 syntax (quotes,
  `prefix*`, `AND`), which semantic-search-design.md says `-hybrid` accepts. A plain OR everywhere would break that and scores no
  better. The lexical half alone then needs its own check (it was MRR 0.54 alone on the 34 queries).
  *Needs first:* a short amendment record to the semantic-search design (the "words half is FTS5 as typed" line), and a score floor
  decision, since fusion returns rows the floor does not filter.
  *Guard narrowed 2026-11-08 (later):* `hasFTS5Syntax` had treated a quote, parenthesis, colon or caret as FTS5 syntax and skipped 235 of 365
  citing sentences; it now stops only for deliberate syntax (DR-0094 item 1). `-hybrid` MRR 0.47, 0.89, 0.44 against 0.42, 0.84, 0.35 before.
  *Test first* (DR-0007): a ten-word question whose words are spread over one record's title and text, not all in one place, plus
  one written in FTS5 syntax; assert the first is found by `-hybrid` and ranked differently from `-semantic`, and the second
  returns what it returns today.

- [x] **A document is not findable by `kb search` until one of its summaries is reviewed: the title-only `'document'` entry in
  `kb_fts` was designed and never built.** Found 2026-11-07 while measuring retrieval (not yet fixed; to be handled in the
  design, decide, plan and implement phases of knowledge DR-0091's work).
  *Spec:* `agents/projects/knowledge/design/narrative-documents-design.md` decision 8 (status "Decisions confirmed",
  2026-09-13): "`documents` itself gets a thin `'document'` FTS entry (title only, indexed at ingest) — mirrors how `projects`
  are indexed by name, so a document is findable by title even before anything about it is summarized."
  *What was built:* only `indexDocumentSummaryFTS` (`documents.go`), written when a summary is promoted (`source_type =
  'document_summary'`), and the matching `documentSummaryFTSSelect` in `knowledge.go` for the rebuild and backfill. No code
  writes a `'document'` source type. `narrative-documents-plan.md` says promote "is the only place that writes the `kb_fts`"
  document entry and lists no work item or test for a title entry, so it fell out between design and plan; no record,
  observation or comment says it was dropped on purpose (git history of the design and plan not read beyond that).
  *Reproduce (on HEAD, `kb 0.0.30`):* ingest any markdown file with a title and no reviewed summary, then `kb search "<its
  exact title>"` exits 1, "no results". In the real database `kb_fts` holds 9 `document_summary` rows and no document rows
  (29 documents ingested); in a scratch database with 157 ingested blog posts it holds none, and searching "Lagrange" misses
  "Building Lagrange on Raspberry Pi OS". Evidence: the harness in `agents/tmp/eval/` (`go run . run-blog`; method 2 scores
  0 on the blog sets); findings note `agents/projects/knowledge/notes/20261107-summarization-exploration-findings.md`
  (addendum); kb observation 632.
  *Effect:* the worst case of DR-0091's backlog: 25 of 27 documents on wren have no reviewed gist, so nearly every document is
  invisible to search, by title included. Concept recall can still reach them but returns no text (DR-0091).
  *Why it is wider than a one-line fix:* knowledge DR-0091 (accepted) item 4 assumes the entry exists and "widens" it to title,
  `description` and section headings; DR-0092 (proposed) corrects that to "a new entry". Build to DR-0091 item 4 once, not
  title-only first and widened later: the content is already accepted, only DR-0091's wording is wrong, so the fix need not wait
  for DR-0092 to be promoted.
  *Tests first (workspace DR-0007), through the production path:* ingest a document with nothing reviewed (the real ingest
  verb, not `AddDocument` alone); `Search` finds it by its title, by its `description`, and by one section heading, and the hit
  names the document and carries its `Material` (path, checksum) so a consumer can cite it; `TestPromoteDocumentSummary_RawSectionBodyNeverIndexed`
  still passes (section bodies stay unindexed until a later record says otherwise); deleting a
  document removes the entry; re-ingesting a changed title or heading replaces it (no duplicate row); the rebuild from the
  tables (`rebuildFTSIfNeeded`) and an idempotent backfill produce the same rows for a database made by merge or import.
  *Also check:* `kb merge`, `kb import`, `kb export` and `kb check-db` for the new source type (documents travel, the index
  is derived, so the likely answer is no change, but the rebuild path must emit the rows); `kb stats` and `kb search`
  scope/kind filters (what `KIND` names a document hit); the TUI search view; the man page and `help` topic for `search`
  (which says it covers "documents' reviewed summaries" and must now say what else it covers); harvey's
  consumption of search hits (`harvey/kbrecall.go`). Exit codes unchanged (no new class), but `kb search` for a title that now
  matches keeps its 0 and 1.
  *Semantic search depends on this:* `EmbedCorpus` (`embedcorpus.go`) reads its rows from `kb_fts` filtered by `EmbeddedKinds`
  (`records`, `observations`, `concepts`, `documents`), so a document with no reviewed summary is not embedded either. The new
  `document` source type needs a place in `EmbeddedKinds` and in the `documents` scope filter (today `document_summary` only),
  or `kb search -semantic` still cannot find an unreviewed document.
  *Open for design:* the ranking between a document entry and a reviewed summary of the same document; whether the hit's
  `Kind` is a new value or `document`; whether a document can opt out of indexing (DR-0091's open item); `description` taken
  from `abstract` when absent is a separate request (the blog uses `abstract`) and is not part of this fix.
  *Fixed 2026-11-20 (branch `document-fts-entry`, unreleased):* ingest writes one `kb_fts` entry per document (`source_type = 'document'`, `source_id` = the document id; title, front-matter description, section headings), `documents.description` is a new column (lazy migration; export, import, merge carry it), the `documents` search kind finds both source types, hits carry the document's `Material`, delete removes the entry, import and the open-time backfill rebuild it, and a skipped ingest fills a missing description. Tests: `documentfts_test.go`. *Embedding decided 2026-11-20 (branch `embed-document-entry`):* the entry is embedded (`searchKindSources`, one place), tests `TestEmbedCorpus_HoldsTheDocumentEntry` and `TestSearchSemantic_FindsAnUnreviewedDocumentByItsEntry`; recall with a real model is not measured (no model on this machine). *Not done:* DR-0091's excerpt tier and `trust` field, DR-0093's `kb_text_fts`, the TUI search view and harvey's `kbrecall.go` (not checked), a `kb check-db` check for the entry (check-db does not look at `kb_fts`).
- [x] **An unknown verb was reported as a missing workspace.** `kb version` outside a workspace said "no agents/knowledge.db
  here" and exited 66; with `--db` it created that database. Fixed 2026-11-09, unreleased: `mainRun` checks the verb against
  the table before it looks for the workspace, so it is exit 2 and nothing is made. Test: `TestMainRun_UnknownVerbIsUsage
  BeforeTheWorkspaceIsLooked_For` (red first, four command lines). Under `--json` the error is also the envelope on stdout
  (class `usage`, code 2; the plain line stays on stderr, no usage page): `TestMainRun_UnknownVerbUnderJSONIsTheEnvelope`. The
  same change applies to every error (workspace DR-0011, accepted): `printError(out, errOut, ...)`; about 25 tests that asserted an
  empty stdout on failure now assert the object. Exit codes reviewed: only this path changed, 66 to 2.
- [x] **The older manual pages are held to the exit status check.** Done 2026-11-09, unreleased. All seven (and `verbs`,
  `version`) are in `checkedAgainstVerbTests`; the proofs are table cases or named in `provedElsewhere`. It found one wrong code:
  `completion -install` over a file in the directory's place exited 74, not 73 (fixed, `completionexit_test.go`).
- [x] **Two TUI binary tests timed out at 10 s when run from inside tmux** (`TestBinary_TUIIngestPlanThenApplyOnATerminal`,
  `TestBinary_TUIDeleteAProjectByTypingItsName`). Fixed 2026-10-28. Cause: the pseudo-terminal tests gave the binary the
  caller's environment, so under `TERM=tmux-256color` (and `TMUX`) it wrote differently from the xterm the 80 by 24 emulator
  (`ptyemu_test.go`) is built for, and the grid came out wrapped mid-word, so an expected phrase never matched. The program
  itself was fine. Every test that starts the binary on a pty now uses `terminalEnv()` (TERM=xterm-256color, the terminal
  variables dropped). Tests: `TestBinary_TUITestsIgnoreTheTerminalTheyWereRunFrom` (fails without the fix),
  `TestTerminalEnv_ReplacesTheCallersTerminal`. The suite passes from inside tmux, under xterm and with TERM empty.
  Not investigated: why the program's layout width differs under `tmux-256color` when the pty has no size set; the author
  uses the interface under tmux and it works, so this is low priority, but the emulator may be missing a sequence tmux terminals
  produce.
- [x] **Hugot's pure-Go backend kept one executable per input shape** (OOM-killed a 893-row first index at 14.2 GB on a 16 GB
  Pi 5). Filed by the author 2026-10-29 as `knights-analytics/hugot#154`; fixed upstream in Hugot v0.8.5 (dynamic axes, with a
  padding fallback). Verified 2026-10-30: the issue's reproduction stays at 643 MB over 100 new lengths, and a real first index
  of 947 rows (4,380 passages) in one session took 15 min 36 s and peaked at 1,190 MB, against 19 min 46 s and 868 MB with the
  replace-every-four-shapes workaround. The workaround (`maxShapes`) is removed from `semantic/embedder.go`; the test is now
  `TestEmbedHoldsMemoryAcrossNewShapes`. The author posted the numbers on the issue. Evidence: kb observation 537 (corrected),
  `tmp/hugot-issue/v085/`, `tmp/kb-bench/results.txt`.
- [x] **An unreadable database file exited 74, not 77.** Fixed 2026-10-28, released in v0.0.28.

- [x] **Four bugs fixed 2026-10-25, released in v0.0.27 (DR-0087, accepted).** (1) *The summary editors held the
  source text:* for a gist the external editor's file and the built-in text area started with the whole document, so the
  saved summary was the document plus the author's words, and the review screen showed only its first four lines, hiding
  the edit; `e` then re-saved an unchanged candidate and the unit ended with "unchanged". Found by the author on document 9
  (gist, section 107), diagnosed from the debug log (one `viewSummary` to `viewReviewQueue` at the second save). The
  editors now hold the summary only, with the source below a `# ---- source text` marker (dropped on the way back) or under
  the box; the review scrolls the whole summary (`Tab`); the debug log records the editor result, the notice and the
  draft and promote writes. Tests: `cmd/kb/tui_summary_test.go`. (2) *`kb document tag` did not see a wrapped existing
  link* (`alreadyWikilinked` matched the name byte for byte): `TestInsertWikilink_SkipsWhenTheExistingLinkIsWrappedOverLines`,
  `TestCmdDocumentTag_AWrappedExistingLinkCountsAsPresent`. (3) *A `source add` title was not made one line:*
  `TestAddSource_TitleIsOneLine`, `TestAddSource_TitleWithAControlCharacterIsRefused`, `cmd/kb/sourcetitle_test.go`. The
  database holds 7 sources and none needed repair. (4) *Document ingest dropped a refused wikilink silently:* `TagWarnings`,
  `TestIngestDocument_ARefusedWikilinkIsReportedAndTheRestIsTagged` and two more, `cmd/kb/documentagwarn_test.go`. All
  were red first. Items (2) to (4) were the "left as they are" paragraph of DR-0046; its first item, `kb search -- -x`,
  was already fixed by `b2d33b4` and needs nothing.

- [x] **Manual page list and `kb(1)` SEE ALSO had drifted.** Fixed 2026-10-25, released in v0.0.27. `MAN_PAGES_1` is
  built from `KB_TOPICS`; `$(wildcard)` for the 3 and 7 lists and `DOCS`; a dead rule removed; `kb(1)` SEE ALSO names all
  21 pages; `kb-project(1)` pointed at `kb-format(1)`, which is not a page. `TestManPages_DoNotPointAtTODO` never checked
  `kb(1)`. Tests: `TestMakefile_*`, `TestManPages_KbSeeAlsoListsEveryPage`. Left for a later release, as a brief:
  sections 5 and 7 and 13 pages without an EXIT STATUS section (`agents/projects/knowledge/design/man-page-sections-design.md`).

- [x] **`make install-skills` copied each skill's `scripts/` directory (`compiled.bash`, `compiled.ps1`) into the target,
  although skills are no longer compiled (workspace DR-0008).** Fixed 2026-10-25, released in v0.0.27. Found while
  installing to `../agents/skills`: six tracked files here, none in the workspace copies. The six files are deleted, the
  update skill no longer mentions "the compiled script", and `TestSkills_EachIsCompleteAndPinnedToThisRelease` now fails if
  a skill has a `scripts/` directory (it used to require one; red first).

- [x] **A merged or imported database could not search a reviewed document summary.** Fixed 2026-10-18, unreleased
  (for v0.0.25); found by the provenance acceptance test, not reported. A summary a person promotes
  (`kb document review promote`) is indexed in `kb_fts` as `document_summary` at that moment and nowhere else, so the
  machine that promoted it found it with `kb search` and a database built by `kb merge` or `kb import` did not: the
  merge rebuild (`rebuildFTSIfNeeded`) indexed observations, projects, concepts and records, and the importer never
  ran promotion. A merge-then-search or export-import-then-search returned nothing for the same words. Both now index
  reviewed summaries, and `Open` indexes the ones an existing database is missing (`backfillDocumentSummaryFTS`, which
  repairs databases already merged). Tests: `TestProvenance_TwoDatabasesMergedExportedImportedThenSearched` (failed
  first, at the merged database and then at the imported one), `TestOpen_BackfillsReviewedDocumentSummariesTheIndexLacks`.
  Not checked on real data: the database in the workspace has no reviewed summaries to lose.

- [x] **`kb ingest` treated a dated note as a decision record and failed on its missing frontmatter.** Fixed
  2026-10-16, unreleased (reported the same day on v0.0.21, macmini-rd). `kb ingest agents/projects/clasm`
  printed `4 failed` for `notes/2026-09-29-....md` and three more. `recordFilePattern` (`^[0-9]{4}-.*\.md$`)
  took the year of a date-prefixed name for a record id, and the walk is recursive. A record file name is now
  `NNNN-slug.md` and not `YYYY-MM-DD...` (`isRecordFileName`, used by `kb ingest` and `kb index`). Notes
  need no frontmatter. Tests: `TestCmdIngest_DatedNotesAreNotRecords` (a project directory with `decisions/`
  and `notes/`, the shape of the report) and `TestRecordFilePattern`; both failed first. Checked on the
  real data: a dry run of the new build on macmini-rd over `agents/projects/clasm` gives 190 skipped, 0
  failed, exit 0, where v0.0.21 gave 4 failed. Two leftovers fixed the same day, also unreleased: the closing `kb: ingest: N
  error(s)` line no longer repeats the first error (it keeps the count and the class), and the walk skips
  `design`, `plans`, `feature_requests`, `notes` and `hand-off` below the directory it was given (a directory named on the
  command line is read whatever it is called; a custom corpus directory keeps any name). Tests:
  `TestCmdIngest_ClosingErrorDoesNotRepeatTheListedFailure`,
  `TestCmdIngest_SkipsTheProjectLayoutsNonRecordDirectories`.

- [x] **`kb import` silently rewrote an observation `kind` outside the vocabulary to `note`, which
  made `kb check-db` report a false "diverged".** Fixed 2026-09-29 (DR-0054, accepted): import keeps
  the kind and reports a warning, exit 0. Tests: `importkind_test.go` (library and `cmd/kb`).

  Still open, and not a code question: the five `kind = release` rows on `clasm` and `CMTools` in the
  second workspace (created 2026-06-18 to 2026-07-24, `origin_host = unknown`) may be migrated to a
  valid kind, or left as they are. `~/Laboratory/agents/knowledge.*` holds none. The trap note in
  `agents/skills/wrap-up-session/SKILL.md` ("Reading check 4 correctly") can be dropped once v0.0.15
  is what both machines run.

- [x] **`kb help ingest` showed `kb ingest clasm/decisions`, which does not work: a documentation bug.**
  Fixed 2026-10-13, released in v0.0.21. `PATH` is a directory taken relative to the current directory, so from the
  workspace root a project's records are `agents/projects/clasm/decisions` (the layout of
  `PROJECT_CYCLE.md`), and `clasm/decisions` exits 66 "is not a directory". The `kb-ingest(1)` text now says
  what `PATH` is (a directory, cwd-relative, one only; a file is refused), that the walk is recursive (unlike
  `kb index`), that the project and tier come from each record's `project:` frontmatter and not from the path,
  what `--root` is, and gives working examples. The same stale `clasm/decisions` is corrected in the
  `kb index` and `kb record fmt` examples; `record new --dir clasm/decisions` is left, it is the example of
  filing under the old layout. Regenerated `kb-ingest.1.md`, `kb-index.1.md`, `kb-record.1.md`; the `.html`
  pages are `make website` output and not rebuilt. Reported 2026-10-13.

- [x] **Enter on a record in the terminal interface returned straight to the list, so a record could not be
  read there.** Fixed 2026-10-13, released in v0.0.21 (DR-0071, accepted). When `bat` was installed it was the
  pager, and its default quits at once when the text fits one screen, so the interface repainted over it.
  (`batcat` on Debian was never found at all.) kb now shows a record itself with Markdown highlighting;
  `$KB_PAGER` is the only external pager, run exactly as written. The built-in viewer gained `/`, `n`, `N`,
  `g` and `G`. Tests: `markdownhl_test.go`, `tui_viewfind_test.go`, `recordreview_test.go`. Reported 2026-10-13.
  Not reproduced here: this machine has only `batcat`, so the `bat` branch was diagnosed from the symptom and
  the `bat` default.

- [x] **Two smaller documentation and message bugs, fixed in v0.0.21.** `kb ingest`'s "missing" line said kb had
  no verb to remove the row, and now names `kb record delete REF`; the `kb-index(1)` man page pointed at
  `TODO.md`, a developers' file, and no longer does. `manpages_test.go` now fails if any help topic mentions
  `TODO.md`.

## Requested features

- [x] **DECLINED 2026-11-09: a summarization tool for document indexing (gota, gonum, prose).** *Original request:* a Go
  extractive-summary tool in the style of Python's NLTK, using `github.com/dreamsxin/gota`, `gonum.org/v1/gonum` and
  `github.com/tsawler/prose/v3` or `github.com/jdkato/prose/v3`. *Why declined:* the weekend's exploration of search and
  semantic search (DR-0091 to DR-0094, the retrieval battery) showed that searching the full text of a document, in sections,
  finds what a short summary hides, so the better direction is to index the whole corpus rather than a condensed form of it.
  A summary is a lossy copy that the full text already outranks, and a drafted one still needs the author's review before
  it counts. Search the document's own sections (DR-0093) instead. Reopen only if the full-text path proves too slow or
  too noisy at scale. The related survey of deterministic text processing (below) stays open as a nice-to-have.

- [x] `kb version` and `kb license` are verbs, as well as `-version` and `-license`. Done 2026-11-09, unreleased. Tests:
  `versionlicense_test.go`. Page `kb-version(1)`; `license` shares it as `summary` and `format` share `search`.
- [x] Add a sub verb, relates-to similar to supersede so it makes it easy to update the relationship without resorting to sed. Done 2026-11-09, unreleased: `kb record relates-to REF TARGET [--remove]`; tests `recordrelates_test.go`. In the interface too: `l` on the Records screen and a project's Records tab (`tui_change.go`, `relateSelected`; `--remove` is not offered there).
- [x] **Bump `gomlx/compute` to v0.1.17 in `semantic/`, then offer the author's Pi 5 benchmark upstream.** v0.1.17 is
  gomlx/compute#46 (adaptive chunking for the non-SIMD kernels; the maintainer measured it within the noise). Bump, rebuild,
  rerun `tmp/compute-bench/` (the micro-benchmark behind the #44 thread, now `cmd/ka_microbench` in gomlx/compute) and a first
  `kb embed`, then post the Pi 5 numbers on gomlx/compute#44 if the maintainer is still collecting them. The author posts.
  Added 2026-10-30. *Done 2026-11-09, unreleased, except the posting:* `semantic/` is on compute v0.1.25 (the whole gomlx stack
  at its latest; hugot has nothing after v0.8.5). A first `kb embed` of the same 947 rows took 15 min 25 s and peaked at 905 MB,
  against 15 min 36 s and 1,190 MB, so the speed is unchanged and memory is a quarter lower. `tmp/compute-bench/` was not rerun.
  *Decided 2026-11-09:* the numbers are not posted upstream unless a problem turns up; `tmp/compute-bench/` is rerun here to
  show there is none. *Rerun 2026-11-09, three alternating rounds on the Pi 5, v0.1.16 against v0.1.25 (ms per text):* batch 16 of
  20 words 37.4 and 37.5; batch 8 of 100 words 197.2 and 185.3; single 53.5 and 57.1. The 4x gain of v0.1.16 over v0.1.15 is kept and
  the differences are within a few percent, so there is no problem to report. The first-index figures are in `semantic/README.md`.
- [ ] **Offer gomlx/compute the author's Pi 5 and Apple Silicon Mac for arm64 NEON SIMD benchmarks.** In the #44 thread the
  maintainer (Jan Pfeifer) said the missing optimisation for the Pi's Cortex-A76 is arm64 NEON SIMD (it would also help Apple
  users), that scheduling has little left to give, and that they have no Pi or Mac to develop or benchmark on. 77% of our embed
  CPU time is the portable matmul kernel (kb observation 524). The author can run benchmarks on `harvey.local` (Pi 5) and
  `macmini-rd.local` (arm64 Mac) once such a kernel exists; the offer goes in the #44 thread or a new gomlx/compute issue, which
  the author files. The work is upstream; nothing to build here. Added 2026-10-30. *2026-11-09:* not pursued unless the
  benchmark rerun shows a problem.
- [x] When using knowledge with a commercial LLM like claude, we have designs and plans that have a status that start as proposed and moves through an approval process. It seems like there should be an approval workflow similar do how decision records are proposed and approved. *Done 2026-11-20, unreleased: designs and plans are records of kind `design` and `plan` with their own prefixes (`DS-NNNN`, `PL-NNNN`) and the same terminal-gated acceptance as a decision (knowledge DR-0096, accepted). Still open: a design file edited by hand can say `status: accepted`; `kb` gates `set-status`, not the file.*
- [ ] **Say whether a piece of knowledge is fact, fiction or speculation.** *Nice to have; may move to a later release (decided 2026-11-09).* Added 2026-11-01 at the author's request; no
  design yet. The knowledge base will hold non-fiction, fiction and hypothetical or speculative material side by side,
  and today nothing tells them apart: an observation, concept or source reads as a claim about the world. A story's
  invented fact (Foul Papers) and a model's hypothesis (harvey) would be recalled as if they were established findings.
  Harvey and Foul Papers need different things from it, so settle what each needs before choosing a shape.
  - **Harvey** recalls into a prompt, where a speculative or fictional item mistaken for a finding is a wrong answer;
    it needs to filter or label by standing, as `kb concept recall` already carries `RETRACTED:`.
  - **Foul Papers** works inside an invented world, where the fiction *is* the subject and "true" means "true in the story";
    it needs to keep a story's facts apart from reality and from other stories (the concept kinds and `story_events`
    of DR-0075 are the start), without losing the ability to cite real sources for a real-world fact the story leans on.
  - **Questions to settle in the design:** is this a per-row field (a "standing" or "mode" on observations, concepts,
    sources, records and documents) or a scope (a project or world a row belongs to)? Is it closed vocabulary
    (`fact`, `fiction`, `speculation`, perhaps `hypothesis` with a way to record that it was later confirmed or refuted)
    or open? Does `kb search` and `kb concept recall` default to a standing, and what does harvey ask for? How does a
    fictional concept that shares a name with a real one (a real city in a novel) stay distinct? What does export,
    import and merge do with it (see the old-reader rule DR-0090 adopted: an older kb must not read it as a plain fact)?
  - **Not the same as DR-0090.** Draft/reviewed says whether a *person has reviewed* a row; this says what kind of claim
    the row *is*. A reviewed row can be fiction and a drafted row can be a fact. Keep them as two columns, and design
    this one so it can reuse the filter sites DR-0090's guard test (`observation_sites_test.go`) enumerates.
  - Next step: a feature request in `agents/projects/knowledge/feature_requests/`, then a design and a decision record.

- [x] **Foul Papers asks of knowledge: the story foundation (knowledge DR-0075, accepted).** Done 2026-10-17,
  for v0.0.24. Wikilink alias, story front matter and Fountain boneyards, concept kinds, `story_events`,
  `kb story timeline` and `check`, and the library surface tested from outside the package (DR-0078 and
  DR-0079 settled the open questions). Plan: `agents/projects/knowledge/plans/release-plan-v0.0.23-v0.0.24.md`.
  Still open from it, none for v0.0.24: beats and compile (DR-0075 items 9 and 11), `kb story` in the interface, and a
  `story` and a concept-kind line in the three skills. Built since, for v0.0.25: multi-scene Markdown files (DR-0082),
  `kb story who-knows` and `who-learns` with the checks that need them (DR-0083).

- [x] **An interactive frontmatter editor for notes, offered at ingest.** Done 2026-10-16, unreleased (for
  v0.0.23). On a terminal, `kb document ingest PATH --project P` on a file with no frontmatter block offers
  `title` (first heading), `author` (byline, git), `dateCreated` and `keywords` (known concepts the text
  mentions) one at a time (Enter accepts, text replaces, `-` skips, `q` stops) and writes the block only after a
  final confirmation, then ingests as before. `--no-prompt` turns it off; it is also off with `--dry-run`,
  `--json` and without a terminal, and nothing turns it on there. It never creates a concept. A YYYY-MM-DD at the start of a
  file's name is now the first `dateCreated` signal for `kb document frontmatter` too (`2026-09-29-x.md` gives
  `2026-09-29`, `filename`), ahead of git. Tests: `cmd/kb/documentedit_test.go`, `documentfrontmatter_test.go`;
  also run on the real binary under a pseudo-terminal. Not done: the TUI's "Ingest a document…" row captures
  output, so it never prompts (its Frontmatter… checklist is the TUI route); a file that has a block but no title is not
  offered one; no directory form (one file per command, as ingest is); no ingest of a whole `notes/`
  directory as documents.

- [x] **DONE 2026-10-14, unreleased (for v0.0.22): every row of the menus is built.** Built since v0.0.21:
  Check, Concepts → Browse, Recall and Suggest, Documents → Browse, Sources → Browse and Check retractions,
  Observations → Browse (the project list), Enter on search results and observations, `d` on a Browse list,
  `u` to unlink (a project's Concepts tab, and an observation's links), Documents → Frontmatter… (a
  checklist; `--set` stays on the command line), `/` to filter every list and `S` to search, and the Search
  menu (`design/scoped-search-design.md`, DR-0072 to DR-0074). `kb verbs --json` carries the menu fields.
  What is left, and optional: the summary screen still uses `/` for the search; the Browse lists filter only
  what they show; the viewer has no horizontal scroll and its find does not mark the match inside a line
  (`KB_PAGER=less -R` is the escape hatch).

- [x] **Provenance as a first-class capability, and two meanings of "source" (raised 2026-10-14, for
  exploration).** **DONE 2026-10-18, unreleased (for v0.0.25): knowledge DR-0080 and DR-0081, design
  `agents/projects/knowledge/design/provenance-design.md`, plan `plans/provenance-plan.md`.** Documents and decision records
  cite sources (`document_sources`, `record_sources`, a `sources:` front matter key), a hit carries `Sources`, `Material` and
  `Retracted`, sources are in `kb_fts` and a `sources` search kind, `observations.source_doi` is no longer written, and it all
  travels on merge, export, import and `check-db`. Not done: harvey's `recallKB` reading the new fields (harvey's repository),
  a `materials` table and section-level citation (deliberately left out), dropping the `source_doi` column. *Original item,
  as raised:* **Target v0.0.24, design brief only.** Provenance is a distinguishing capability of harvey, and the knowledge base may not have
  been designed with it as one. The word "source" has been used for two different things, and the design
  should keep them apart:
  1. **Source as material.** The code, text or document (a blog post, a design brief, a source file) that is
     integrated into the knowledge base: where it came from, what version, what its checksum was when read,
     and which rows were derived from it. Today `documents` carries `path`, `checksum`, `format` and a
     project, records carry `path` and `checksum`, and `kb document frontmatter` has git and filesystem
     provenance primitives; observations carry no pointer to the material they were drawn from.
  2. **Source as citation.** A cited work: the `sources` table (identifier, authors, publisher, rights,
     version, retraction flag), linked to observations through `observation_sources`. There is also an
     `observations.source_doi` column, unused (0 of 407 rows).

  Known pieces: the `scholarly-provenance` concept records the minimum payload for inference-time
  provenance (persistent identifier, `indexed_at`, content hash, source version, rights, retraction flag);
  sources are deliberately not in `kb_fts` (DR-0013), so a result cannot say what supports it; documents and
  records have no link to a citation at all; and nothing ties an observation to the file it came from.
  Questions to settle first: what a retrieval result must carry for harvey to show its provenance; whether
  the two senses are one table or two; whether `source_doi` is kept or retired; whether sources should be
  indexed (this amends DR-0013, and decides the `sources` search kind of
  `design/scoped-search-design.md`); and what merge and import must preserve. Start with a design brief
  under `agents/projects/knowledge/design/`, with harvey's retrieval path (`UnifiedMemory.Recall`) as the
  consumer to design against.

- [x] **Search results should say where a hit is and carry enough to act on.** Done 2026-10-16, unreleased (for
  v0.0.23). A hit, scoped or not, now carries a record's qualified reference and status and the passage that
  matched (FTS5 `snippet()`, the matched words between « and »), and for a record the section it is in: the
  bold label of the paragraph (`Decision:`), or `title:`. `KBSearchResult` gained `Ref`, `Status`, `Passage`
  and `Section`; the scoped command no longer looks each record up one at a time for its reference. The
  rule is per kind, not common: observations, concepts and projects have no reference, status or section, and
  a concept or project has no passage. Tests: `searchhit_test.go`, `cmd/kb/searchhit_test.go`. Not done: the
  passage for a short record includes the title and the start of the body (the whole text fits in the
  snippet's 24 tokens), and a `kb search` hit has no line number in the file.

- [x] **No verb showed how things are linked: counts of concept, source and record links.** Done 2026-10-16,
  unreleased (for v0.0.23). `kb stats` (a read verb, `--json`, exit 0 whatever it counts) reports rows per table,
  links per join table, five checks (`observations_without_project`, `concepts_without_links`,
  `sources_without_links`, `records_without_project`, `documents_without_project`) and a line per project, with a
  project's concepts as the union of project, observation and record tags. `kb concept show` gained a "spans"
  section (and `spans` in `--json`): every project the concept reaches, tagged directly or through observations,
  records and document sections. Library: `Stats()` and `ConceptDetailResult.Spans`. Tests: `stats_test.go`,
  `cmd/kb/stats_test.go`. Checked on `~/Laboratory/agents/knowledge.db`: it gives the 213 observation-concept and
  181 record-concept links the request quoted, and no null `project_id`. The scoped search's "projects a concept
  is in" (`design/scoped-search-design.md`, section 5) can use `Spans`.

- [x] **DONE 2026-10-06, released in v0.0.16.** *Original request:* **Shell completion with an install option, as in antenna.** `kb completion bash|powershell [-install]`,
  following `antennaApp/completion.go` (shipped 2026-10-05; `InstallCompletion` is the install half).
  Specifics for kb: the verb table must not be hand-maintained a second time. `cmd/kb/help_dispatch_test.go`
  already ties `KB_TOPICS` to the verbs, so derive completion from that source, or add a test that
  fails when a verb is missing. Complete flags per verb, and consider completing project names from the
  database. A bad shell name is exit 2 and a failed install write is 73/74 under the workspace
  exit-code convention (`cmd/kb/usage.go`). Document in `kb(1)` and add `completion` to `KB_TOPICS`.
  Tests first. Same behaviour as antenna: bash goes to the bash-completion user directory and never
  overwrites a file kb did not write; PowerShell writes beside the profile and adds one dot-source line, once.


- [x] **DONE 2026-09-29 (DR-0053, v0.0.15).** *Original request:* `kb check-db` this would check the knowledge's SQLite3 database against the JSONL dump file agenct to it if it exists (example knowledge.db and knowledge.jsonl). It would determine if the knowlege.jsonl file was newer and should be loaded if a merge is neccessary and give a recommendation. This would help keep knolwedge bases better syncronized across machines where I use git version control for the agents directory tree in a workspace.
- [x] `[[double-bracket]]` inline concept tagging when ingesting Markdown
  record bodies, beyond formal frontmatter. Filed as
  `wikilink-tagging-feature-request.md` (2026-09-08) — inspired by
  [Build a digitally sovereign second brain](https://www.raspberrypi.com/news/build-a-digitally-sovereign-second-brain/)
  (Raspberry Pi magazine). Implemented 2026-09-13: see
  `wikilink-tagging-design.md` and `wikilink-tagging-plan.md` (W1-W5). Both
  `[[Name]]` body scanning and the previously-unused frontmatter `tags` list
  resolve into `record_concepts`, case-insensitively via a new
  `ResolveConceptName` (not `AddConcept`/`kb concept add`, which stay
  exact-match); visible via `kb record concepts RECORD_ID`; carried through
  `knowledge_merge.go` and `jsonl.go` export/import for portability.
  Observation bodies (`kb observation add`) remain out of scope, as decided
  at filing.

- [x] Concept-tag-based retrieval query (concept names → linked
  observations/records). Filed as `concept-tag-retrieval-feature-request.md`
  (2026-09-08). Implemented 2026-09-13: see `concept-tag-retrieval-design.md`
  and `concept-tag-retrieval-plan.md` (W1-W2). New `retrieval.go`:
  `MatchConceptNames(text)` (whole-word, case-insensitive match against
  known concepts) and `RecallByConceptNames(names, limit)` (merged,
  match-count-then-recency-ranked results across both `observation_concepts`
  and `record_concepts`, read-only — never creates a concept, unlike
  `ResolveConceptName`). Not project-scoped, per the original motivation.
  Consuming this from harvey's `UnifiedMemory.Recall` is separate,
  harvey-side work, not done here.

- [x] Ingest narratives/stories (Markdown, Fountain) and articles/posts
  (Markdown, text) as a new `documents` entity, stored/indexed at graduated
  abstraction levels (gist, section/scene, one row each) rather than as one
  flat body. Filed as `narrative-documents-feature-request.md`
  (2026-09-13); implemented 2026-09-13, see `narrative-documents-design.md`
  and `narrative-documents-plan.md` (W1-W8). PDF is a documented, reserved
  format value but explicitly not ingestible yet — no extraction tooling
  exists anywhere in the workspace. Fountain segmentation uses
  `github.com/rsdoiel/fountain` directly (the same module harvey already
  depends on), not a second parser. Tagging/tag_density reuse
  wikilink-tagging and concept-tag-retrieval verbatim — the first real
  validation that those two features' shapes generalize to a second
  consumer. Review workflow (`unsummarized` → `drafted` → `reviewed`)
  mirrors decision records' propose/accept split; only a reviewed summary
  is ever FTS-indexed or returned as trustworthy content from
  `RecallByConceptNames`, which widened to a third merged source. Re-ingest
  matches sections by heading and flags a changed one `summary_stale`
  rather than discarding its summary. Portability (merge + JSON-L) covers
  all three new tables. Consuming any of this from harvey's
  `UnifiedMemory.Recall`, and building an eventual interactive/dialogic
  re-ingest mode in harvey, remain explicitly out of scope here.

- [x] **DONE 2026-09-23 (DR-0038): `cancelled` is in the status vocabulary, documented in `kb help record`, with the reason-in-the-body convention.** *Original request:* **Add `cancelled` to the `status` vocabulary.** Raised 2026-09-21 from a
  real case in `~/WorkLab`: `cold` DR-0023 recorded eleven decisions for a
  parameterized report (cold#110), was reviewed and accepted, and the issue was
  cancelled the same day — the report already shipped in v0.0.53 turned out to
  answer the requester's need once he read its CSV into a spreadsheet and
  pivoted it. No second report was needed.

  None of the four current statuses tells that story:

  - `rejected` misstates it. The decisions were not rejected; they were
    accepted on their merits, and the reasoning is still sound. `rejected`
    belongs to a record whose decisions were *never adopted*.
  - `superseded` requires a replacement, and writing one to get the status is
    the tail wagging the dog: it inflates the corpus with a record whose only
    content is "this did not happen", and it labels the original as superseded
    by a decision that replaced nothing.
  - `accepted` leaves a reader believing the work is live. This is the one that
    actually costs something — a reader six months out finds an accepted record
    describing a report that does not exist and cannot tell whether it was
    never built or was built and removed.
  - `proposed` is simply false.

  **The distinction `cancelled` carries is temporal.** `rejected` is *never
  adopted*; `cancelled` is *adopted, then abandoned*. That difference is
  exactly what a reader needs, because a cancelled record's content stays
  valuable in a way a rejected one's usually does not — the design reasoning is
  what someone revisiting the question should start from, and cold DR-0023 says
  so explicitly.

  Worth deciding alongside it:

  - Should a cancelled record carry a *reason*, structurally or by convention?
    "Cancelled because the need was met elsewhere" and "cancelled because it
    was deprioritised" are different signals to whoever revisits it. A
    frontmatter field is probably overkill; a body convention may be enough.
  - Does `index.md` need to distinguish it, or is the status column sufficient?
    The column is already rendered, so likely nothing to do.
  - Vocabularies are documented rather than enforced — an unknown value parses
    and carries a warning — so `kb record set-status 0023 cancelled` already
    *works* today. That makes this mostly a documentation change
    (`DECISION_RECORD_FORMAT.md`, `kb-record(1)`'s VOCABULARIES section) plus
    whatever `kb record list --status` and the index renderer assume. Which is
    an argument for doing it properly rather than relying on the warning path:
    the value would otherwise spread through corpora as an undocumented
    convention.

  **Interim workaround used in the meantime:** a short cancellation record that
  supersedes the original, in `~/WorkLab/agents/projects/cold/decisions/`. It
  works and both sides are written, but it is the second bullet above and
  should be revisited once `cancelled` exists.

- [x] **Ship the knowledge skills and an agent document in this repository.** Done 2026-10-16, unreleased (for
  v0.0.23; knowledge DR-0077, proposed). The three skills are in `agents/skills/` here, canonical, with their
  `kb_version` at 0.0.23; `AGENTS.md` (what kb is, six rules, the verbs, the exit-code table, the record
  workflow) and a one-line `CLAUDE.md` pointing at it are at the root. The release zips include `agents/`;
  `make install-skills` (`SKILLS_DIR`, default `~/.claude/skills`) and `make check-skills` are opt-in, and
  `make install` does not install skills. `cmd/kb/skills_test.go` fails when a skill's `kb_version` is not
  `codemeta.json`'s version, a skill lacks a file, `AGENTS.md` misses a verb or an exit code, or a zip leaves out
  `agents`. The review skill's script was run against the new kb on macOS; this machine has no `sqlite3`.
  Still open: the Laboratory workspace's copies under `agents/skills/` are the old ones until someone runs
  `make install-skills SKILLS_DIR=../agents/skills`; harvey's repository copies, if any, were not found
  locally; the skills do not yet use `kb stats`, and a `stats` focus for the review skill is the obvious
  addition.

- [x] **Verbs that remove, unlink or retire, so a mistake is fixable without raw SQL.** Filed
  2026-09-25 at RSDOIEL's request, who wanted it resolved in the v0.0.14 release. **DONE 2026-09-25**
  (DR-0050, `accepted`, design `removal-verbs-design.md`, plan `removal-verbs-plan.md`; released in v0.0.14):
  `project delete`, `observation delete`, `document delete`, `record delete` (only once the file is gone) and
  a new `unlink` verb (`project`, `observation`, `source`), all as the shapes the user chose: project never
  cascades, a reviewed summary gates a document, `--force` and `--dry-run` as `concept delete`. Tested red
  first, mutation-checked, smoke-tested on a copy of the real database (row counts and search entries agree),
  the compare harness shows no existing exit code changed. Not added on purpose: `document review reject`,
  `cancel` verbs. Release prep redone (notes, CHANGES, derived files, man pages, `update-knowledge-base`
  skill). The original item follows.
  Checked 2026-09-25 by running each plausible verb on a scratch database. Today only three
  commands remove or retire anything: `concept delete` (DR-0039, and with `--force` the only way
  to unlink a concept), `source remove` (refuses while linked) and `source retract` (marks, does
  not delete). Everything below exits 2 "unknown subcommand". The only gap the TODO already
  mentioned was a stray empty project left by a failed ingest ("no verb to remove the stray row").
  - **Missing:** `project delete`; `observation delete`; `document delete`; `record delete`;
    unlinking a concept from a project or observation (`link` has no inverse) and a source from an
    observation (`source link` has none); `document review reject` (dropped on purpose earlier:
    `knowledge` cannot un-draft a summary); `cancel` on a project or record (records already have
    `record set-status ID cancelled`, DR-0038; projects have `paused` and `concluded`).
  - **What each entity depends on** (foreign keys, from the schema): a project owns
    `observations`, `records`, `documents` and `project_concepts`; an observation has
    `observation_concepts`, `observation_sources` and `observation_relations` (both directions); a
    document owns `document_sections`, which own `document_section_concepts`; a record has
    `record_concepts` and `record_relations` (both directions). Search entries (`kb_fts`) exist for
    concepts, observations, projects, records and document summaries and must go with their row.
  - **The pattern to follow is `concept delete`** (DR-0039): refuse while something depends on it
    and say what, `--force` to unlink and delete, `--dry-run` to preview, one transaction then the
    search entry, `--` for a dash-leading name, a library function with a typed refusal, and
    exit 1 for a refusal (`ErrInUse`/`ErrConflict`).
  - **Constraints that shape every one of them.** (1) Deletion is local: `kb merge` and `kb import`
    into a non-empty database only add rows, so a database that still has the row brings it back;
    DR-0039 chose no tombstones and said so in the man page, and the same caveat applies to all of
    these. `agents/knowledge.jsonl` is authoritative (workspace DR-0002) and the hook re-exports it
    on commit, so a delete does reach a database rebuilt from it. (2) A record's file is the source of
    truth and `ingest` is additive by design: it never deletes a row whose file vanished, only reports
    it. Deleting a row while its file exists is undone the next time the file changes and is ingested.
    (3) Accepted decision records are history: the sanctioned ways to retire one are `superseded`,
    `rejected` and `cancelled`, not deletion. (4) A reviewed document summary is human-gated data;
    deleting a document loses it.
  - **Proposed shapes, to decide** (a design note and a DR come first, tests before code, one commit
    per verb): `project delete NAME` refuses unless the project owns nothing (no observations,
    records or documents), `--force` removes only its concept links, so it removes stray empty
    projects and never cascades into content; `observation delete ID [--force] [--dry-run]` refuses
    while it has concept, source or relation links, `--force` unlinks and deletes; `document delete ID`
    refuses while any section has a reviewed summary, `--force` deletes anyway, and says a re-ingest
    of the file recreates it; `record delete ID` only when the record's file is gone (it removes the
    row, relations, concept links and search entry), and refuses while the file exists, pointing at
    `set-status cancelled`; an inverse of `link` and of `source link` (the shape is open: a new
    `unlink` verb, or `remove` subverbs).
  - **Release consequence.** The v0.0.14 prep is already committed (8ecabfd). Adding verbs means
    redoing it: `codemeta.json` releaseNotes and the four-field check, `CHANGES.md`, the man pages
    and `kb-topics`, the `update-knowledge-base` skill's verb list, and a rerun of
    `scripts/compare-exit-codes.py` (new verbs add no changed exit codes, but the synopsis-derived
    checks must cover them). Each new verb also needs the every-command test to reach it, which the
    SYNOPSIS-derived registry does automatically.

- [x] **`kb`'s classifier called a refused connection `io` (74), not `unavailable` (69).** Found and
  **fixed 2026-09-25** while writing `harvey`'s exit-code classifier from `kb`'s. `classify` tested the
  file errors (`*os.SyscallError`, which a refused connection wraps) before the network rule, so a
  real connection refusal exited 74; testing the `net.Error` interface first is no fix, because a bare
  `syscall.Errno` (what an `is a directory` error wraps) satisfies it too and would turn 74 into 69.
  Now `*net.OpError`, `*url.Error` and `*net.DNSError` are checked first, then the file errors, then
  `net.Error`. Test: `TestClassify_RealNetworkErrorsAreUnavailableAndFileErrorsStayIO` dials a closed
  port (the older tests built their net errors by hand, which could not show it); both directions
  mutation-checked. It was latent: `source check-retractions` classes its failure explicitly
  (`RetractionCheckError`), and no other verb makes a network call. No release-note entry: the
  classifier is new in v0.0.14. `scripts/compare-exit-codes.py` was not rerun (no probed command
  produces a raw network error). Knowledge-base observation 510.

## To explore

- [ ] **Deterministic (non-LLM) text processing for documents: what `knowledge` already has, and what `prose`, `gonum` and `gota` could add.** *Nice to have; may move to a later release (decided 2026-11-09).*
  Raised by the author 2026-11-06; to be explored in a separate session, before any implementation or plan. Why now: 25 of 27 document gists and
  368 of 375 sections are unsummarized (2 gists and 7 sections reviewed), and DR-0091 (proposed) makes an unreviewed document useful at ingest
  with a labelled verbatim excerpt and a *mechanical gist* (title, description, section headings). The author wants to see how far deterministic
  methods go before any model is asked to summarize, and whether a small Ollama model is then needed at all. A gist is up to a paragraph that
  helps a small language model identify a document in a concept recall or a search; not every section needs a summary.
  **Start from what exists** (all offline, no new dependency): `CandidateTerms` and the term scoring in `conceptsuggest.go`; the fuzzy matching
  in `conceptcluster.go` and `documentfuzzytag.go` (Levenshtein); paragraph chunking in `chunk.go`; `tag_density` and `MatchConceptNames`; FTS5
  ranking in `kb_fts`; the optional semantic search (`searchsemantic.go`, Hugot embeddings).
  **Questions for the session:**
  1. `prose`: is it maintained, is it English only, and does it earn its place over the standard library for sentence segmentation, tokenizing
     and tagging? (I believe it is largely unmaintained; check before depending on it.)
  2. `gonum`: can it carry an extractive summarizer (TF-IDF or TextRank over a sentence graph, or LSA with an SVD) on a Pi 5 within a
     reasonable time, and is it pure Go, so cross-compiling the `kb` release targets still works with `CGO_ENABLED=0`?
  3. `gota` (dataframes): is there a job for it here at all, or is it only useful in analysis scripts and the reports? Do not add it for its own sake.
  4. What should a deterministic *draft* look like for a hand-off, a design brief or a decision record (mostly headings, bullets and tables, where
     sentence ranking does badly)? Compare against the mechanical gist of DR-0091 and against a Claude-drafted gist on five real documents
     from different projects; time the author's review of each.
  5. Which deterministic signals help the review queue instead of replacing it (size, `tag_density`, headings, novelty against existing
     gists), as `kb document review list` already shows size and density?
  **Constraints:** offline and reproducible, so golden-file tests can pin the output; a draft goes through `kb document draft --by NAME` and
  only a person promotes it (DR-0070, DR-0090), so a deterministic engine needs no new trust rule; a new third-party module is a decision
  in its own right and needs a record. Anything that calls a model belongs in harvey, which has the Ollama client and `assay` for
  choosing a model; `kb` stays a data layer. Related: knowledge DR-0091, `narrative-documents-design.md` decisions 7 to 9, harvey TODO
  (the `recall_knowledge` item).

### Bugs collected for v0.0.13

Found 2026-09-24 by probing every verb with empty, malformed and unknown
input against a scratch copy of the real database (v0.0.12 plus `fd588ef`).
None fixed yet; each wants a test written red first. The export/import round
trip was also checked and is clean: 14 tables' row counts identical.

- [x] **FIXED 2026-09-24 (unreleased, for v0.0.13).** *Fix as landed:* new
  exported `knowledge.CleanName(kind, name)` (trim, refuse empty), applied in
  `AddProject`, `AddProjectWithStatus`, `AddConceptWithIdentifier` (so
  `AddConcept` too), `ResolveConceptName`, `RenameProject`,
  `RenameProjectRow` and `RenameConcept`; `AddObservationWithSource` refuses a
  whitespace-only body but stores a real body exactly as given. The legacy
  experiments-to-projects migration calls the unexported `addProject` so a
  strange old name cannot fail `Open`. `import` and `merge` use raw SQL and are
  deliberately untouched: a historical row must still load. The CLI cleans
  the name before echoing it, and `project rename` cleans NEW *before staging
  any file*. **Found while verifying, worse than the report:** `kb project
  rename demo ''` on a project that owns records went through. It rewrote the
  record to `project: ""`, renamed the row to `""`, and the next ingest hit
  the `records.uuid` UNIQUE deadlock DR-0026 exists to prevent. (A padded NEW
  was consistent in v0.0.12, padded in both the files and the row; trimming in
  the library alone would have put it in the files but not the row, so NEW is
  cleaned before any file is staged. An earlier line here called that a
  v0.0.12 bug; it was not.) The blank name is refused and the padded one
  trimmed now (checked old vs new binary on a real scratch corpus). 23 tests, 18 red
  first (`blankname_test.go` at the root and in `cmd/kb`); the other 5 are
  regression guards (untrimmed body, refusal already provided by the
  library). Real-corpus ingest compared old vs new binary: 302 dump rows,
  identical. Man pages not yet updated to mention the trimming. *Original
  report:* **`project add`, `concept add` and `observation add` accept an empty or
  whitespace-only name/body, and store names untrimmed.** `kb project add ''`
  and `kb project add '  '` both exit 0 and create two distinct projects
  (ids 15 and 16, names `""` and `"  "`); `kb concept add ''` creates an empty
  concept; `kb observation add --project P note ''` stores an empty body. All
  three then show up in every list. `' harvey '` is stored as a separate
  project from `harvey`, and a multi-line name is accepted. `record new`
  already refuses an empty `--title`, so the guard exists in one verb only.
  Likely fix: trim and reject empty in the library's `AddProject`,
  `AddConcept` and `AddObservation`, so `import`, `merge` and ingest are
  covered too, not only the CLI.

- [x] **FIXED 2026-09-24 (unreleased, for v0.0.13).** *Fix as landed:*
  `wantsVerbHelp` (`cmd/kb/main.go`) answers a help flag directly after the
  subverb (and after `document review`'s own subverb) with the verb's page,
  before any database is opened, so it works outside a workspace and creates
  nothing. A help flag after other flags is caught two ways: a FlagSet subverb
  returns `flag.ErrHelp`, which `dispatch` now turns into the page (exit 0);
  the hand-rolled parsers share `splitFlags`, which now reports an undeclared
  `-h`/`-help`/`--help` as `flag.ErrHelp` too (`concept delete` wrapped its
  error with `%v`, dropping the chain; now passes it through). Deliberately
  *not* a scan of every argument: `kb observation add --project p note pass -h
  to it` must record its body, and a test pins that. A genuinely unknown flag
  still errors. Checked live: all 33 subverbs x 3 spellings (99 runs) print the
  right page, exit 0, empty stderr, no database created. `subverbhelp_test.go`
  (every help case red first: 119 subtests for the first change, 7 more plus a
  `splitFlags` unit test for the second) and 2 guard tests that already passed. *Not
  changed:* `kb bogus add -help` still fails as an unknown verb (exit 1 outside a
  workspace, 2 inside). *Original report:* **A subverb's `-help` is not handled, so `kb VERB SUBVERB -help` does
  something different for each verb.** Top-level `kb VERB -help` prints the
  manual, as `kb -help` promises, but one level down: `project add`,
  `observation add`, `document tag` and `concept suggest` print the Go flag
  package's `kb: flag: help requested` and exit 1; `project show -help` looks
  up a project named `-help`; `project list -help` ignores it and lists;
  `document frontmatter -help` tries to open a file called `-help`;
  `record show|list|new`, `document list|ingest` and `concept delete` say
  `unknown flag "-help"`. Likely fix: treat `flag.ErrHelp` (and a bare `-help`
  in the hand-rolled parsers) as "print the verb's page, exit 0".

- [x] **FIXED 2026-09-24 (unreleased, for v0.0.13).** *Fix as landed:* a
  `usageError` type (`cmd/kb/usage.go`: `usageErrorf`, `wrapUsage`,
  `isUsageError`, `parseFlags`); `dispatch` exits 2 for one and 1 for anything
  else. About 75 sites converted: every `usage:` message, unknown
  subverb/flag, `X requires ...`, malformed ids, every FlagSet parse failure
  (via `parseFlags`), `splitFlags`' unknown flag and missing value, and the
  commands' own flag-value checks (`--confidence`, `--set`, `--accept`,
  surplus path arguments to `index`, `init`, `ingest`). **Decision taken, flag
  if you disagree:** a value the library rejects after the command line
  parsed (`observation add` with an unknown kind, `project set-status` with an
  unknown status) stays exit 1; and `unknown project`/`unknown concept` from
  `--project`/`--concept` are lookups, so exit 1 like `project show nosuch`.
  `kb -help`'s EXIT STATUS now says exactly this (`helptext.go` and `kb.1.md`;
  the HTML pages are not regenerated). Checked live, old vs new binary over 67
  commands: 35 changed, all 1 to 2 and all real command-line mistakes; the 32
  others unchanged (every success still 0, every not-found/no-results still 1).
  `usageexit_test.go`: 51 cases red first, 8 more mutation-verified, plus
  guards for runtime failures, `--json` and the exits that were already 2.
  My own mechanical edit dropped a word from one message ("document review
  subverb"); caught by auditing the diff and fixed. *Original report:* **Usage
  errors exit 1, but `kb -help` documents 2 for "usage error (bad flags,
  unknown verb)".** Only an unknown top-level verb exits 2. A missing
  argument (`search`, `project show`, `observation add`), an unknown flag
  (`observation add --bogus`) and a bad flag value (`concept suggest --limit
  abc`) all exit 1, indistinguishable from "the verb ran and found nothing".
  Either the code or the EXIT STATUS section is wrong; the workspace
  convention (root `CLAUDE.md`) is 2 for usage errors.

- [x] **FIXED 2026-09-24 (unreleased, for v0.0.13).** *Fix as landed:* the
  survey was wider than the three cases reported. Of 25 verbs probed, 15
  accepted a bogus flag and 19 dropped a surplus argument (recounted from the
  old binary; an earlier figure of 13 here was wrong); now all 25 refuse both
  with exit 2. Three families. Verbs with plain positionals checked only
  `len(args) < N`: new `plainArgs(args, min, max, fixed, usage)` (`usage.go`)
  rejects flag-shaped arguments among the fixed ones and enforces the count,
  with `--` as the terminator so a dash-leading name still works. FlagSet
  verbs never looked at `fs.Args()`: new `noExtraArgs`. The `record` verbs
  checked `<` where they needed `!=`. Also folded in: `source add T more
  words` silently stored the title "T" and lost the rest, `record new ...
  --title A decision` kept only "A", `source link ... --relationship` with no
  value or with a stray argument linked anyway (now `splitFlags`), `search ''`
  and `search ' '` are usage errors instead of "no results". **Behaviour
  change to know about:** a name that begins with a dash now needs `--` on the
  verbs that take a name (`kb project show -- -name`); concept delete already
  worked that way (DR-0039). Free-text tails (`project set-description P a -x
  b`, `source retract 1 note -x`, observation bodies) are unchanged. `project
  list --json` used to print plain text and exit 0, ignoring `--json`; it is
  now refused with a hint that global options go before the verb. Documented
  in a new ARGUMENTS section of `kb(1)` (`helptext.go`, `kb.1.md`; HTML not
  regenerated). Checked old vs new binary over 65 valid commands: identical
  database and identical exit codes except the two intended (`--json` after
  the verb, and a word-split title). `ignoredinput_test.go`: every behaviour
  case red first against a non-validating stub. *Original report:* **Some
  verbs silently ignore what they do not understand.** `kb project
  list -bogus` and `kb project list extra args` exit 0 and list; `kb project
  show x y` looks up `x` and drops `y`. `kb search ''` exits 1 with `no results
  for ""` where a usage error is the honest answer.

- [x] **FIXED 2026-09-24 (unreleased, for v0.0.13).** *Fix as landed:* the
  same silent drop hit `index` and `merge`, which share init's branch in
  `mainRun` (none of the three opens the ambient database), so an explicit
  `--db`/`-db` is now refused for all three with exit 2 and a message naming
  where the target really goes (`kb init PATH`; index reads record files;
  merge takes `-a`, `-b`, `-out`); `dbOptionRefusal` in `cmd/kb/main.go`.
  Refused rather than honoured because `--db` names a database *file* while
  init creates a *workspace* (`PATH/agents/knowledge.db`), and any verb that
  does use the database already open-or-creates an explicit path (DR-0022), so
  nothing is lost. A help request still wins (`kb --db x init -help` prints the
  page). Documented in `kb-init(1)` and the ARGUMENTS section of `kb(1)`
  (HTML not regenerated). Checked live, old vs new binary: old exited 0 for all
  three and created the wrong files, new exits 2 and creates nothing; plain
  `init`, `index` and `--db X project list` unchanged. `dbflag_test.go`, red
  first. *Original report:* **`kb --db PATH init` ignores `--db` and creates
  `./agents/knowledge.db` instead.** `init` takes its own `PATH` argument and never reads the global
  `--db`, which `kb-init(1)` implies but nowhere says, so `kb --db rt.db init`
  reports success while creating a database somewhere the caller did not
  name. Likely fix: refuse `--db` with `init` and name `kb init PATH`.

- [x] **FIXED 2026-09-24 (unreleased, for v0.0.13).** *Fix as landed:* wider
  than reported: every `record list` filter answered a mistake with "no
  matching records". `validateRecordFilters` (`cmd/kb/record.go`) now runs
  before the query. **The rule that mattered:** the status/kind/trigger
  vocabularies are documented, not enforced, so a record can legitimately carry
  a status outside them; rejecting every out-of-vocabulary value would have made
  such records unlistable. So a value is an error only if it is neither in the
  vocabulary nor carried by any record, and the message lists what is known.
  A real value that matches nothing (`--status rejected` on a database with no
  rejected record) stays a valid, empty answer. New library query
  `DistinctRecordValues(field)` (whitelisted to status, kind, trigger,
  initiative, since the name is spliced into SQL). `--project` naming no project
  is an error listing the known ones (exit 1, a lookup); an existing project
  with no records is still empty and exit 0. `--since` must be a real YYYY,
  YYYY-MM or YYYY-MM-DD (exit 2; `--since yesterday` used to compare as text
  and match nothing); `--workspace` with `--project` is exit 2, since
  workspace-tier records have no project. Validation lives in the CLI, not in
  `ListRecords`, which the library and harvey also call. Checked live on a copy
  of the real 44-record database, old vs new, over 25 filter combinations: the
  16 valid ones byte-identical, the 9 mistakes now errors. Documented under
  `list` in `kb-record(1)` (HTML not regenerated). One wording bug of mine
  ("known statuss") caught in that run and fixed test-first. Real data note:
  no record in this database carries an initiative, so `--initiative X` is
  always an error here, which is accurate. `recordfilters_test.go`,
  `recordvalues_test.go`, red first. *Original report:* **`kb record list
  --status bogus` and `--project nosuch` exit 0 with `no matching records`,** where `observation list --project nosuch` and `document
  list --project nosuch` both fail with a not-found error. An unknown status
  or project is a typo the caller wants told about, not an empty result.

- [x] **FIXED 2026-09-24 (test only; no product change).** *Fix as landed:* a
  helper `importSameNameProject(t, stampLocal, stampIncoming)` in
  `jsonl_test.go` pins both projects' `updated_at` explicitly (the idiom the
  DR-0025 tests already use), so the outcome no longer depends on which second
  each `AddProject` landed in. The original test now uses a *newer local* row,
  and the two neighbouring cases that used to happen only by accident are
  tests of their own: newer incoming wins, and an exact tie keeps the local
  row (which pins the strict `>` in `jsonl.go`). Verified: the old test failed
  3 of 3 with a forced 1.1 s tick between the creations; all three new tests
  pass with the same tick; three mutations of the comparison (`>=`, never, always)
  are each caught by exactly the test that names them; 600 focused runs and 200
  runs of the whole import/merge set are clean (the old test failed 1 in 40 and
  1 in 150). Swept for the same assumption elsewhere: a scan for tests that
  build two databases, cross-import or merge them, assert a value and never
  back-date found only this one (the other match, `Records_UnionAcceptance`,
  has empty descriptions on both sides and asserts on records), and 150 runs of
  every import/merge/export test found no other failure. 25 full runs of the
  root package and 8 of `cmd/kb` also passed, which on their own would have
  proved little for a 1-in-40 flake. *Original report:* **Flaky test:
  `TestImportJSONL_SameNameDifferentUUIDMergesUnderLocalProject`
  (`jsonl_test.go`) fails about 1 run in 40.** Found 2026-09-24 in a full
  `go test ./...` that had passed minutes earlier with no change to the root
  package (`-count=40` reproduced one failure: `kbA local project description =
  "kbB's version", want "kbA's version"`). Cause, confirmed: the test creates
  kbA's `shared` project and then kbB's, and `updated_at` is
  `CURRENT_TIMESTAMP` at one-second resolution. Usually the two tie and the
  local row wins, which is what the test asserts. When the clock ticks between
  the two `AddProject` calls kbB is genuinely newer and DR-0025's
  last-writer-wins correctly lets it win. Forcing a 1.1 s gap made the flip
  happen every time. So the product is right and the test's premise is wrong
  one run in forty. Likely fix: set both rows' `updated_at` explicitly (kbA
  newer or equal) instead of relying on wall-clock ties, and add a sibling
  test for the newer-incoming-wins case that is currently only accidental. Check the
  other `jsonl_test.go` and `knowledge_merge_test.go` cases that build two
  databases back to back for the same assumption.

- [x] **FIXED 2026-09-24 (unreleased, for v0.0.13).** *Fix as landed:* cause
  confirmed: `checkpointAndCopy` opens each input with `sql.Open` and runs a
  pragma, and SQLite creates a file that is not there. `checkMergeInputs`
  (`cmd/kb/merge.go`) now runs before anything opens them and refuses: a
  missing input (exit 1, naming the flag and path), a directory or other
  non-file (it used to fail with SQLite's misleading `unable to open database
  file: out of memory (14)`), a zero-byte file (exactly what the old behaviour
  left behind), and `-a` and `-b` naming the same file by any spelling or
  symlink (exit 2; the "merge" was a copy, and a repeated path is almost
  certainly a typo, compared with `os.SameFile`). A refused merge changes
  nothing on disk, and a test asserts the directory listing is identical
  before and after. **One allowance I could not verify:** a zero-byte main
  file with a non-empty `-wal` is not refused, on the theory that a WAL
  database may hold data only in its sidecar. Probing showed a WAL database's
  main file is at least one page from the moment WAL mode is set, so I could
  not produce that state; it is kept as a defensive allowance (refusing a file
  that might hold real data is the worse mistake) and the comments say so.
  Checked live, old vs new binary: the six bad-input cases (five exited 0, one
  gave the misleading message) now fail cleanly and leave no files; a real merge
  of the actual database with an older backup gives an identical 14-table
  summary and identical merged content (518 rows compared). (My first content
  comparison hashed the empty string for every table because of a bad query;
  caught by the constant hash and redone.) Also corrected `kb-merge(1)`, which
  still said merge "ignores --db" (it is refused since the `--db` fix).
  `mergeinputs_test.go`, red first. *Original report:* **`kb merge` succeeds on
  input paths that do not exist, and leaves empty files behind.** Found 2026-09-24 while checking surplus arguments:
  `kb merge -a x -b y -out z` with neither `x` nor `y` present exits 0, prints
  the per-table summary, creates zero-byte `x` and `y` (SQLite opens a missing
  path and creates it) and writes a schema-only `z`. A mistyped `-a` therefore
  merges an empty database into the real one and reports success. Likely fix:
  stat both inputs first and refuse a missing one (exit 1, naming the path),
  with a test that no file is created. Not fixed with the ignored-input work;
  it is a missing-file check, not an argument-shape one.

- [x] **Exit-code work X0 to X6 is DONE 2026-09-25** (see `exit-codes-plan.md`). Not in scope and still
  open, so nobody assumes otherwise: the copies of the knowledge skills under `harvey/agents/skills/` are
  older and different and were not updated (see the skills item above); the HTML pages are not regenerated;
  `CHANGES.md`'s `## Unreleased` section needs its heading, date and version at release prep. **The four
  `codemeta.json` fields are the release-prep check, and there is no release before the user runs it.**

- [x] **FIXED 2026-09-29 (DR-0055, accepted; v0.0.15).** *Original request:* **Two traps that are not exit-code
  questions** (noted in DR-0048). `kb project add NAME description --status paused` stored "description
  --status paused" as the description, and `kb project add` on an existing name said "added" though nothing
  was added. *Fix as landed:* an existing name is exit 1 "already exists" (as `project rename`), nothing
  written; a trailing `--status`/`-status` is a usage error naming where it goes; `--` keeps it as text.
  Tests: `cmd/kb/projectadd_test.go`. Not decided: `concept add` and `source add` keep their behaviour.

- [x] **DONE 2026-09-25 (X0 to X6), DECIDED and ACCEPTED 2026-09-25: split the exit codes** (workspace
  DR-0003 for the convention, knowledge DR-0047 for `kb`, both `accepted`, DR-0040
  superseded, root `CLAUDE.md` updated; plan in
  `exit-codes-plan.md`, X0-X6). RSDOIEL chose to split now and follow POSIX where
  sensible: 0, 1 (a normal negative answer: nothing found, stale, state forbids), 2
  (usage, unchanged), then sysexits numbers (65 data, 66 no_input, 69 unavailable,
  70 internal, 73 cant_create, 74 io, 75 temp_fail, 77 no_permission). Bulk commands
  exit with the failure's class after processing everything (`kb ingest` used to exit
  0 with failures). The root `CLAUDE.md` must be updated once DR-0003 is accepted,
  since RSDOIEL wants this convention across projects. The original item follows,
  kept as the record of the questions it raised.

- [x] **(superseded by the item above) Revisit exit codes greater than 1.** Filed 2026-09-24 at RSDOIEL's
  request, as something useful to explore later, not a bug. `kb` exits 0, 1 or
  2 and nothing else. DR-0040 (accepted) settled the split, 2 for a mistake in
  the command line and 1 for everything else, and left these open, so this
  starts from them rather than reopening it:

  - **Should 1 be split further?** Today "not found", "no results", a value the
    library rejects and a database or file error all exit 1. A script that needs
    to tell "the record is not there" from "the database is unreadable" has to
    parse stderr. Candidates are `sysexits.h` (64 usage, 65 data, 66 no input,
    74 I/O), which DR-0040 set aside because the published contract is 0, 1, 2;
    or a smaller step, such as one code for "found nothing" and another for "could
    not run". The question to answer first is which distinctions a real script
    branches on, not which are available.
  - **The workspace convention disagrees.** The root `CLAUDE.md` (written for the
    Deno tools) says 1 when a search-style tool finds nothing and 2 on a usage or
    I/O error. `kb` keeps file and database errors at 1, as `kb -help` has said
    since v0.0.1. Decide whether the two should agree, and which moves. Moving
    `kb`'s I/O errors to 2 would collide with its own usage code.
  - **A value the library rejects** (an unknown observation kind or project
    status) exits 1 because the check lives in the library. Making it 2 wants a
    typed invalid-value error from the library, and a decision on which library
    errors count. `merge -a x -b x` is 2 and a missing `-a` is 1; worth checking
    that the whole set still reads as consistent once this is on the table.
  - **Nothing enforces the classification.** A new verb that returns a plain
    `fmt.Errorf` for a bad argument exits 1 again, silently. A test that runs
    every registered verb with a bogus flag and a surplus argument and asserts 2
    would make DR-0040 and DR-0041 permanent, and is worth having whatever is
    decided about the codes themselves.

  Any change here is a breaking change for scripts: it needs an upgrade note, and
  because DR-0040 is accepted it wants a new record that supersedes or amends it,
  not an edit.

- [x] **FIXED 2026-09-25 (DR-0045, `proposed`; unreleased).** **No validation on
  free-text-looking fields.** `source add T --published notadate` and `--url
  'not a url'` and an empty `source add ''` title all succeeded; `record new
  --trigger bogus` succeeded silently. Worked through with RSDOIEL, every
  recommendation taken. `AddSource` (library) now trims, refuses a blank title,
  requires `--published` to be YYYY, YYYY-MM or YYYY-MM-DD and a real date,
  requires a `url` identifier to be absolute with a scheme and host, and a `doi`
  to be the bare `10.NNNN/suffix` form (a pasted `https://doi.org/...` is refused,
  not rewritten). The DOI check was added beyond the filed item: a mistyped DOI
  goes to Retraction Watch and a miss reads as "not retracted". `record new`
  refuses a `--trigger` or `--kind` outside the vocabulary unless a record
  already carries it, the rule `record list` uses (one shared function). Import
  is not held to the checks. Verified by running old and new binaries on a copy
  of the real database: only the refusals differ, the seven real sources are
  untouched. Left open on purpose, listed in DR-0045: an ignored `--url` beside
  `--doi` is unchecked, a document's frontmatter `published_date` and
  `observation add --source-doi` are still free text, `record new --project P`
  does not require P to exist. Breaking for scripts: needs an upgrade note.

- [x] **FIXED 2026-09-24 (unreleased, for v0.0.13).** **`kb search` fails on any term containing a hyphen** (`map-reduce`, `records-portability`, `cross-machine`, `JSON-L`, `spot-check`), with `SQL logic error: no such column: reduce (1)`. Found 2026-09-24 in v0.0.12 (and v0.0.11) while live-testing harvey's learning mode; confirmed against the real database with the installed `kb`. Cause (unverified in code, consistent with every failure): FTS5 reads `a-b` as `a` minus column `b`. v0.0.11's punctuation fix (`c702c9d`) only retries with the term quoted when the first attempt fails with an *FTS5 syntax error*; a hyphen raises a different error, `no such column`, so it is never retried. Dots (`v0.0.11`) work and hyphens do not, which is why the v0.0.11 fix looked complete. Hyphenated names are common here (concepts such as `map-reduce`, `harness-engineering`, `scholarly-provenance`), and harvey's `/kb search` goes through the same `Search`. Likely fix: also retry on `no such column` (or quote the term up front whenever it contains anything but letters, digits and the documented operators), with a test written red first for each hyphenated case above. **Fix as landed:** `Search` now retries once as a quoted phrase when the raw term fails for *any* reason (hyphen and colon give `no such column`, an unbalanced quote gives `unterminated string`, the rest `fts5: syntax error`), not only on a syntax error; a trailing `*` stays outside the quotes so prefix search still works. Six tests in `knowledge_test.go` (`TestSearch_*`), five red first; the last pins the documented syntax (AND, phrase, order, prefix, NOT, OR) unchanged. Checked with a built `kb` against a copy of the real database: 23 terms, 11 identical to v0.0.12 (all documented syntax, dots, `C++`, apostrophes), 12 that errored now return results (`map-reduce` 4, `records-portability` 9, `JSON-L` 17, `cross-machine` 30, ...) or a clean "no results", none that worked changed. Not yet in a release; the v0.0.13 CHANGES entry is RSDOIEL's step.

- [x] **FIXED 2026-09-23 (DR-0037).** **`document frontmatter` prints `known-concept proposals` in a different order every run.** Found 2026-09-23 by comparing two builds: the same binary, same file, six runs gave six different orderings (same items each time). Cause: `EligibleTagConcepts` (`documenttag.go`, moved from `cmd/kb` in L2) builds its result by ranging over a map, so the order is unspecified, and `knownKeywordProposals` passes it straight to the report. Same class as the `excludeNearExisting` tie-break bug fixed before v0.0.11. Likely fix: `sort.Strings` the result, with a test written red first. Not fixed inside L3 because L1-L3 are pure moves.

- [x] **FIXED 2026-09-23 (DR-0037).** **`document frontmatter --accept` writes new frontmatter keys in a different order every run.** Found 2026-09-23 during L4: the same command (`--accept title,author,dateCreated,dateModified` on a file with no frontmatter) run 8 times gave two different key orders, 4 runs each. Cause: `frontmatterRun` (moved from `cmd/kb` in L4) applies accepted fields by ranging over a map, and `setMappingField` appends each new key as it goes, so key order in the file follows map iteration order. Same for several `--set` flags. Likely fix: apply in the canonical order title, author, dateCreated, dateModified (and sort `--set` keys the same way), with a test written red first. Moved verbatim in L4, not fixed there, so the old-vs-new comparison stayed exact (it compared one field at a time and normalized key order for the multi-field case). Related to the entry above and to the `excludeNearExisting` tie-break bug fixed before v0.0.11.

- [x] **FIXED 2026-09-25 (DR-0046, `proposed`; unreleased). DR-0041, DR-0042 and
  DR-0044's open questions**, each probed before choosing, every recommendation
  taken. (1) `--` now ends flag recognition in `splitFlags`, so `record`,
  `document`, `ingest` and `source add` accept a dash-leading title or path.
  (2) `CleanName` makes a name one line: interior whitespace runs (newline, tab)
  collapse to a space and any other control character is refused; ingest cleans
  wikilinks and tags first, so a hard-wrapped `[[a<newline>b]]` is the ordinary
  concept `a b` (the previous binary minted two newline concepts from 212 real
  documents). (3) `merge` refuses every zero-byte input: the WAL allowance was
  tested and protects nothing (SQLite discards the WAL of a zero-byte main file),
  and it made merge exit 0 on an empty input and delete the input's `-wal`. Old
  and new binaries agree on real data: 45 records, 75 concepts, 157 links.
  Left open, listed in DR-0046: `kb search -- -x` does not consume `--`; a
  `source add` title still may hold a newline; `document tag` does not recognise a
  wrapped existing link. Breaking for scripts: needs an upgrade note.

- [ ] **Programmatic corpus-improvement techniques, as the corpus grows.** **A future release (decided 2026-11-09); after manuscripts are in the corpus.**
  **2026-10-19 (v0.0.25, DR-0085): ranking and grouping of `concept suggest` fixed (damped score, longer stoplist, grouping by stem). Still open: story metadata (`characters`, `place`) as a source of concept names once a manuscript is in the corpus; related documents by shared concepts; any model-based extraction. See `notes/corpus-improvement-2026-10-19.md`.**
  Raised 2026-09-18 while discussing the MADR item below: decision records
  already benefit from being surfaced through multiple routes (frontmatter,
  `[[wikilinks]]`, `relates_to`), and documents are new and still being
  tuned (see DR-0026/DR-0027's density-linking work). Worth a standing
  question, not a single ticket: what other mechanical, no-dependency
  techniques could improve corpus linkage as it scales past what a human
  curating by hand keeps up with?

  Two concrete candidates raised so far:

  - **Corpus-wide term-frequency/distinctiveness scoring** (TF-IDF or
    similar) to surface *candidate* concepts — terms frequent in one
    document but rare elsewhere — for a human to review via
    `kb concept add`, rather than auto-creating them. This is the
    keyword/topic-discovery half of what density-linking (DR-0026/DR-0027)
    cannot do: `MatchConceptNameCounts` only matches text against concepts
    that already exist, it can't propose new ones. **Shipped 2026-09-18,
    see DR-0028**: `kb concept suggest [--project NAME] [--limit N]`, a
    new read-only verb, scores every record body and document section body
    this way and prints a ranked candidate list; never writes to the
    database. Live-tested against the real `agents/knowledge.db`: a real,
    roughly-50%-signal mechanical pass (`rename`/`harvey`/`divergence`/
    `collision`/`uuid` genuinely useful, alongside generic nouns like
    `row`/`name`/`table`/`test`), the same character as DR-0027's own
    density-linking prototype — a human still curates the output, this
    does not close the loop on its own.
  - **Levenshtein (or similar fuzzy) matching of concept names against
    record/document prose**, to surface records or documents that are
    topically relevant but unlinked because the wording differs from the
    concept's exact name (`MatchConceptNames`/`MatchConceptNameCounts` are
    both exact whole-word matches, so a near-miss — a typo, a plural, a
    close paraphrase — currently links nothing).

  A follow-on question surfaced once `concept suggest` had a real output:
  once a candidate list is confirmed real (`kb concept add`), there was
  nowhere for that judgment to land in the corpus itself — a concept gets
  linked implicitly on the next ingest (density-linking), but invisibly,
  with no durable record in the source file of *why* it applies. **Shipped
  2026-09-18, see DR-0029**: `kb document tag --project NAME [--concept
  NAME,...] [--dry-run]`, a new pure-file-operation verb, inserts an
  explicit `[[Name]]` wikilink at the first safe occurrence of each
  eligible concept per document — eligibility reuses DR-0027's
  density-linking threshold verbatim with no `--concept` given, or bypasses
  it for explicitly-named concepts. Never writes to the database; both-or-
  neither across a project's whole document set; idempotent on re-run.
  Live-smoke-tested against a scratch copy of a real document, which
  surfaced and got a real fix: a concept mention inside the document's own
  H1 title was getting wikilinked, mechanically correct but stylistically
  wrong, now excluded alongside frontmatter/code spans/existing wikilinks.
  A frontmatter-`keywords:`-only alternative was considered and set aside
  (DR-0029's Rejected alternatives) — worth revisiting only if a corpus
  specifically wants a no-prose-edit option.

  Both fit the pattern already established for document summaries and
  decision records: a mechanical pass surfaces candidates, a human curates
  rather than the pass auto-committing. The alternative — embeddings or an
  LLM call for either keyword extraction or fuzzy relevance — would likely
  do better, but pulls in exactly the kind of dependency (a vector store,
  network calls, nondeterminism) this module has deliberately avoided so
  far; worth weighing explicitly if either of the above turns out too weak
  in practice, not assumed as the starting point.

- [x] **FIXED 2026-09-23 (DR-0037).** **`MatchConceptNames`/`MatchConceptNameCounts` can never match a
  concept name whose first or last character is non-word punctuation**
  (`\b` fires only between a word character and a non-word character, so a
  concept like `C++`, `F#`, or `.NET` mentioned as `"...using C++ for
  this..."` never matches — the space right after the trailing `+` isn't a
  word/non-word transition at all). Found reviewing `FuzzyMatchConceptNames`
  (v0.0.11 item 1) before release, since it reuses `MatchConceptNames` for
  its exact-match skip check, but the limitation is in the original
  function (2026-09-13), not new. Affects `RecallByConceptNames`, `tag`,
  `fuzzy-tag`'s exact-match exclusion, and density-linking, all silently —
  no error, just a mention that never resolves. Not fixed here: it's a
  regex-anchoring change to a widely-used, foundational function, deserving
  its own dedicated design/test pass rather than a quick patch alongside
  unrelated work.

- [x] **FIXED 2026-09-23 (DR-0037): two more bugs found while fixing those.** (1) A `[[...]]` inside a code span or fenced block minted a concept in both document and record ingest, which is where junk concepts like `...`, `recall: ...` and `tool: ...` came from; ingest now scans the code-stripped text. (2) The determinism audit found two more map-order sites, `RemovedHeadings` after a re-ingest and the notes `project rename` prints; both are ordered now. A repeat-run check (60 read-only invocations x 5, and the file-taking verbs x 12 runs, against a pre-fix binary that gave 12 different outputs in 12 runs) now finds none. **Follow-up (DR-0039): `kb concept delete` now exists.** The real `agents/knowledge.db` still holds the junk concept `...` (id 162, linked to two records, not one as first written). It is inert; removing it is `kb concept delete ... --force`, awaiting a go-ahead because it is real data.

- [x] **DONE 2026-09-23 (DR-0039): `kb concept delete`.** `ConceptUsage`/`DeleteConcept`/`ConceptInUseError` in the library; the verb refuses a linked concept unless `--force`, previews with `--dry-run`, accepts a flag-shaped name after `--`, matches the name exactly, and says in its output and man page that a merge/import from a database that still has the concept brings it back (no tombstone, chosen 2026-09-23) and that a file still naming it recreates it when next ingested after a change.

## Planned for v0.0.11

Scoped 2026-09-19, item 5 added 2026-09-22, item 6 (bug) added and fixed
2026-09-23, items 1, 2, and 5 implemented 2026-09-23. **All four items
done.** The 2026-09-19 scoping also carried forward two items — `kb
project rename`'s corpus-rewrite fix and cross-machine rename
reconciliation in `merge`/`import` — that DR-0026 (2026-09-18, see Done
below) had already shipped the day before; removed here 2026-09-22 as
stale duplicates once that was noticed.

- [x] **New verb `kb document fuzzy-tag`**, promoted from the
  corpus-improvement-techniques item above and refined 2026-09-21: see
  `fuzzy-concept-matching-design.md`. `MatchConceptNames`/
  `MatchConceptNameCounts` are exact whole-word matches today, so a typo,
  plural, or tense variant of a known concept's name currently links
  nothing (paraphrase is explicitly out of scope — a semantic problem, not
  a spelling one). Mirrors `kb document tag`'s own shape (`--project`,
  `--concept`, `--dry-run`) with fuzzy matching substituted for exact, but
  never bracket-wraps the near-miss text itself — doing so would let
  `ResolveConceptName` mint a duplicate concept from the misspelled/
  inflected form. Instead inserts a footnote marker at the near-miss and a
  footnote definition carrying the canonical `[[Concept]]`, so prose stays
  unedited and linking still resolves to the real, existing concept.

  **Implemented 2026-09-23** per `fuzzy-concept-matching-plan.md`'s F1–F4.
  Found and corrected a real self-contradiction in the design's decision 5
  while implementing F1: stemming *both* the concept name and the
  candidate token (as originally written) breaks the design's own worked
  examples — verified by hand, then fixed to raw-distance-first with a
  stemmed-token-only fallback (see `fuzzy-concept-matching-design.md`'s
  amended decision 5, and DR-0032 for the full writeup). `retrieval.go`
  gained `FuzzyMatchConceptNames`/`levenshteinDistance`/
  `stripCommonSuffix`; new `cmd/kb/documentfuzzytag.go` holds the footnote
  mechanics and `cmdDocumentFuzzyTag`, wired into `document`'s subverb
  switch and documented in `DocumentHelpText`/`kb-document.1.md`. All of
  F1–F4's listed tests pass, `go vet`/`go build` clean, and live-smoke-
  tested against a real scratch document (footnote placed correctly,
  idempotent on rerun, concept actually linked after re-ingest). Decision
  record DR-0032 authored `proposed`, not yet promoted.

  **Pre-release bug fix (2026-09-23):** an automated pre-release review
  found that two fuzzy near-misses in the same section (no heading
  between them) corrupted the file — a flat, single running `delta`
  applied to every match after the first overcorrected any match still in
  the same section as an earlier one, splicing a later marker at the
  wrong byte offset (confirmed: it landed *inside* the first footnote's
  own definition text). Fixed by tracking each insertion's two splices
  (marker, definition) as separate positional breakpoints rather than one
  flat delta. Regression test added (confirmed red against the unfixed
  code first), live-verified again with a real two-near-miss file.

- [x] **A standalone frontmatter-generator command, for documents.**
  Explicitly *not* an alternative to `kb document tag` and not folded into
  it — tagging links known concepts into existing prose; this is a
  separate, more general documentation-maintenance tool for
  producing/maintaining a document's frontmatter block on its own terms.
  Filed as `frontmatter-generator-feature-request.md` (2026-09-19):
  propose-then-accept for `title`/`author`/`dateCreated`/`keywords`, plus a
  new `dateModified` field, and provenance shelling out to `git` (this
  module's first `exec.Command` dependency), falling back to filesystem
  mtime.

  **Implemented 2026-09-23** per `frontmatter-generator-plan.md`'s FM1–FM6.
  Verb: `kb document frontmatter PATH [--accept FIELD,...] [--accept-
  keywords NAME,...] [--set FIELD=VALUE] [--dry-run]`. New
  `cmd/kb/documentfrontmatter.go`: git/filesystem provenance primitives,
  a layered author signal (byline → git first-commit author → `git config
  user.name`, all shown when they disagree), `scoreDocumentCandidateTerms`
  (a sibling of `scoreCandidateTerms`, `concept.go`, fixing the design's
  own flagged idf-degeneracy bug by excluding the target document from its
  comparison scope), and a `yaml.Node` surgical frontmatter writer that
  never round-trips through a struct (would silently drop an unrecognized
  frontmatter key). `documentFrontmatter` (documents.go) was **not**
  modified as the plan specified — it's unexported, so `cmd/kb` cannot
  reference it across the package boundary either way; current field
  values are read directly from the parsed `yaml.Node` instead, and
  nothing downstream needs the new field surfaced yet. `codemeta.json`
  gained `git` as a runtime software requirement; `README.md` regenerated.
  All of FM1–FM6's listed tests pass, plus one regression test added after
  a bug found live-smoke-testing: the plain-text report silently hid
  `dateModified`'s always-fresh proposal once a stale value already
  existed (the "already set" branch matched first) — fixed to show both.
  `go vet`/`go build` clean; live-verified end-to-end against a real
  two-document project (git-tracked, real commits): title/author/
  dateCreated/dateModified proposed and accepted correctly, a known-
  concept keyword and a brand-new candidate concept both accepted and
  written, re-ingested, and both concepts confirmed actually linked via
  `kb document show`. Decision record DR-0033 authored `proposed`, not
  yet promoted.

  **Pre-release bug fix (2026-09-23):** an automated pre-release review
  found that a frontmatter key present with an explicit empty value (e.g.
  a template's `title: ""`) made the absent-only check treat it as
  already set forever, with no way to fill it in — compounded by
  `--set FIELD=` (an explicit empty value, documented as bypassing the
  absent-only rule) silently no-oping instead of writing, since the
  write-time guard couldn't distinguish "nothing proposed" from "a
  deliberate empty assertion." Fixed: an explicit empty value is now
  treated the same as absent for proposal purposes, and `--set` writes
  unconditionally regardless of value. Regression tests added (confirmed
  red first), live-verified.

- [x] **Fuzzy-aware `kb concept suggest`**, folded in 2026-09-22 from the
  "To explore" list: see `fuzzy-concept-clustering-design.md`. A distinct
  mechanism from item 1's `fuzzy-tag` — that one matches document text
  against *already-known* concepts; this one clusters `concept suggest`'s
  own *candidate* terms *against each other*, before any of them are
  concepts, so a term split across spelling variants (`chunking`/
  `chunkings`/`chunked`) scores as one merged candidate instead of several
  individually-sub-threshold ones.

  **Implemented 2026-09-23** per `fuzzy-concept-clustering-plan.md`'s
  FC1–FC5 (FC1 was already satisfied by item 1's
  `LevenshteinDistance`/`StripCommonSuffix` in `retrieval.go` — exported
  from their original unexported form so `cmd/kb` could call them at all,
  a cross-package gap the plan hadn't accounted for). Found and corrected
  the same class of self-contradiction item 1 hit: decisions 3 and 4's
  "stem both sides via `stripCommonSuffix`" breaks the design's own
  chunking/chunkings example (distance 3, not 1); fixed with a shared
  two-tier `fuzzyTermsClose` (raw distance first, both-sides-stemmed
  fallback second — symmetric here, unlike fuzzy-tag's asymmetric
  fallback, since both sides are equally unverified candidates). New
  `cmd/kb/conceptcluster.go`: `excludeNearExisting` (FC3),
  `clusterCandidateTerms` (FC4, star clustering — verified against the
  classic cat/cot/cog/dog chain-drift case). `scoreCandidateTerms`
  (`concept.go`) now returns `(candidates, nearExisting)`; `candidateTerm`
  gained an optional `variants` field; `cmdConceptSuggest` renders
  `chunking (+chunkings, chunked)` inline and a trailing near-existing
  section, `--json` gains a parallel `near_existing` array (an
  intentional, plan-specified breaking change to the JSON shape — was a
  bare array, now `{"candidates": [...], "near_existing": [...]}`).

  Live-smoke-tested against the real `agents/knowledge.db` and found a
  real, second problem beyond the design contradiction: a flat
  distance-≤1 threshold with no length floor produced heavy false-positive
  clustering on short, common terms (`table (+tables, stable, able)`,
  `old (+holds, holding, hold, ..., told)`, `makes (+make, ..., man, map,
  ...)`) — a different failure mode than the chain-drift risk decision 4
  already guards against. Fixed with a `minFuzzyTermLength` gate (6
  characters, provisional): re-running the same corpus afterward, all of
  the above false positives are gone and genuine merges (`rename`,
  `import`, `reference`) are unaffected, aside from one small residual
  case (`reference`/`preference`, a coincidental real-word collision)
  accepted as within this feature's already-declared "deliberately crude"
  bar. `fuzzy-concept-clustering-design.md` amended in place with both
  corrections. All FC1–FC5 tests pass, `go vet`/`go build` clean. Decision
  record DR-0034 authored `proposed`, not yet promoted.

  **Pre-release bug fix (2026-09-23):** an automated pre-release review
  found `excludeNearExisting` picked the nearest known-concept match by
  iterating an unordered Go map, keeping only a *strictly* smaller
  distance — an exact-distance tie between two known concepts was
  resolved by map iteration order, nondeterministically across runs,
  despite the surrounding code sorting its own output "for deterministic
  output." Fixed with an explicit alphabetical tie-break. Regression test
  added (confirmed red against the unfixed code, which failed on the
  first run), asserting a stable result across repeated calls.

- [x] **Bug: `kb search TERM` threw a raw SQLite error instead of a normal
  "no results" for any term containing bare punctuation FTS5's query
  grammar treats as significant** (a `.` was the case found; likely also
  `-`, `:`, `*`, parens). Root cause confirmed live 2026-09-23:
  `Search` (`knowledge.go`, `WHERE kb_fts MATCH ?`) bound the user's raw
  term directly as the MATCH string. FTS5 parses that string with its own
  query grammar (`AND`/`OR`/`NOT`/`NEAR`/column-filters/phrases) *before*
  tokenizing, so an unquoted `.` — not a token character for `unicode61`
  and not a grammar operator either — had nowhere to go:
  `sqlite3 ... MATCH 'v0.0.11'` → `Error: fts5: syntax error near "."`,
  while `MATCH '"v0.0.11"'` (quoted phrase, grammar doesn't look inside
  quotes) returns 9 rows.

  **Fixed 2026-09-23.** `kb-search(1)`/the CLI helptext document raw FTS5
  query syntax as a supported feature (multi-word AND, quoted phrases,
  `prefix*`), so the fix could not blanket-quote every term — that would
  have silently turned `kb search foo bar` from an AND of two terms into
  an adjacency phrase. Instead `Search` now retries once, only when the
  first attempt's error is specifically an FTS5 syntax error
  (`isFTS5SyntaxError`, matched on `"fts5: syntax error"` in the driver's
  error text), rewriting the term as a quoted, `"`-escaped phrase before
  the retry. The `glebarez/go-sqlite` driver surfaces a MATCH parse error
  while stepping rows, not from `Query` itself, so the query logic moved
  into a `runSearch` helper whose error is observed via `rows.Err()`
  before `Search` decides whether to retry. TDD: `knowledge_test.go`
  gained `TestSearch_TermWithBarePunctuationDoesNotError` (confirmed red
  against the unfixed code) and `TestSearch_MultiWordTermStillANDs` as a
  regression guard for the documented AND syntax. `go build`/`go vet`/
  `go test ./...` clean; live-verified with `kb search "v0.0.11"` against
  the real `agents/knowledge.db` (exit 0, one result, no driver error).
  Not yet committed or given a decision record.

## Done

- [x] **Two decision-record dialects now exist in one organisation, and `kb`
  can only read one of them.** Raised 2026-09-15 after pulling
  `caltechlibrary/CL-Web-Components`, where a colleague had been recording
  architecture decisions independently; by 2026-09-18 it was two repositories
  and twelve records, `workflows/docs/decisions` being the second. Filed as a
  design question rather than a bug: the refusal `kb ingest` gave
  (`no frontmatter: file does not start with ---`, one per file) was always
  the right refusal, but it left no partial path.

  **Closed 2026-09-18 by DR-0027**, which answered what this item itself
  called "the real question to answer first": a colleague's ADR is a
  **document**, not a record. We do not own its status and can never promote
  or supersede it, and a document is exactly the shape for source material we
  read and summarise. `kb document ingest` reads MADR without complaint — no
  frontmatter required, segmenting on its `## Context and Problem Statement` /
  `## Decision` / `## Consequences` headings, 5-14 sections each.

  **Answering it that way dissolves most of what this item was worried
  about.** The identity collision — both dialects numbering from 0001, both
  claiming `(WorkLab, CL-Web-Components, project, 0001)` — cannot arise,
  because a document never enters the records identity tuple at all. So the
  `dialect` column, the third `external` scope value, and the `--format madr`
  adapter are all moot rather than deferred: each existed only to make a
  foreign ADR safe *as a record*.

  **Two gaps in the stopgap were real and were fixed in the same pass** (also
  DR-0027): with no frontmatter `title:`, a document used to be titled with
  its *filename* — `ParseDocumentFile` now falls back to the first true H1,
  general rather than MADR-specific; and no concepts used to be linked at all,
  since linking came only from `[[wikilinks]]` and frontmatter `keywords`,
  neither of which MADR has. Document ingest now also auto-links a known
  concept mentioned more than once outside code spans
  (`MatchConceptNameCounts`).

  **The cost accepted, stated plainly: a document cannot be cited from
  `relates_to`.** That is the one thing the record reading would have bought.
  There is no `document_relations` table and no record-to-document edge, so a
  decision record of ours cannot formally point at the colleague's ADR it is
  responding to — the link has to live in prose. This is a known, accepted
  limitation of DR-0027, not an oversight; it is worth reopening only if
  citing a foreign ADR by id turns out to be something we actually reach for
  repeatedly, and reaching for it twice is a better trigger than predicting it
  now.

  **Evidence, 2026-09-15: density-based linking was run by hand against those
  four ADRs before any of it shipped, and it was useful but lossy — roughly
  60% signal.** This is what set DR-0027's threshold, so it is kept here
  rather than summarised away. The script mirrored kb's own semantics rather
  than inventing new ones: the `(?i)\b<name>\b` whole-word match from
  `MatchConceptNames`, computed over `wholeDocumentText`. Confirmation the
  mirror was faithful: the match counts came out 3, 2, 4, 4 — identical to the
  `tag_density` already stored on each gist.

  It produced 13 links from 95 known concepts, and the effect was real: a
  query naming `cmtools`, `documentation` and `tooling` returned ADR-0004
  first, above a workspace decision record, where before it returned nothing
  from either retrieval pass — FTS5 ANDs its tokens, so a conversational
  question misses a document with no concept links at all.

  Eight of the thirteen were topical. **Five were coincidental, and the way
  they failed is the useful part**, because all five are the same failure — a
  concept name colliding with a word used in a different sense:

  - `format` matched `unsupported format` in a quoted *error message*, and
    separately matched the variable in `const format = outputName`.
  - `index` matched "a committed search index", a different sense from the
    `index` concept (a generated `decisions/index.md`).
  - `git` matched an incidental `git push` in a sentence about publishing.
  - `validation` matched a phrase describing a *third* project's domain, not
    the document's own subject.

  So the lesson was narrower than "density is too noisy". Whole-word matching
  is not the problem; **short, common, single-word concept names are**, and
  prose quoting code and error strings makes them worse. Of the three
  refinements costed at the time, DR-0027 shipped the first two — require more
  than one occurrence, and exclude matches inside code spans and fenced blocks
  — which between them kill `const format = outputName` and probably
  `git push`. The third, writing density matches as *suggestions* a human
  confirms, was not built; `kb document tag` (DR-0029) covers the same ground
  from the other end, by making a confirmed link explicit in the file.

  **The five coincidental links were pruned by hand the same day.** Two things
  the prune showed. It cost no coverage: all four ADRs stayed reachable from
  concept-tag recall, because each retained at least one topical link, so the
  noisy matches were redundant rather than load-bearing. And `tag_density` is
  deliberately *not* updated to match — it counts mentions, not links — so
  gists 19 and 30 read density 4 against 2 links each. DR-0027 preserved that
  divergence on purpose: density is the raw signal, links are what survived
  review, and the gap between them is exactly the quantity a suggestion
  workflow would surface.

- [x] **`kb project rename`'s documented escape hatch didn't work, so the
  refusal was absolute for any project that owns records.** Found 2026-09-17
  from WorkLab, trying to carry out that workspace's `codemeta` →
  `codemetatools` rename (WorkLab `codemeta` DR-0006, accepted). The manual
  path the refusal recommended — rewrite the corpus's `project:` frontmatter,
  re-ingest — was itself blocked: a record whose `project:` no longer
  matched its database row made `upsertAll` treat the file as *new* under
  `(workspace, project_id, scope, record_id)` identity, but the file still
  carried its old, stable `uuid`, and `records.uuid` is `UNIQUE` — the
  `INSERT` collided. A first attempt was worse than a no-op: the failed
  ingest still minted an empty project under the new name, which then
  tripped rename's *other* guard (`NEW` already exists), leaving the
  database stuck with no verb to remove the stray row.

  **The fix turned out simpler than either shape this item originally
  sketched** (routing through `ingest` with `uuid`-aware reparenting, or a
  general rename-event log): `records.project_id` never needs to change on
  a rename, since it is a stable foreign key and only `projects.name`
  changes. So the corpus rewrite never has to go through `ingest`'s
  identity resolution at all — it edits every owned record's file in place,
  touches no database row, and leaves the very next ordinary `kb ingest` to
  see a changed checksum against an unchanged identity, the ordinary UPDATE
  path, not the INSERT path that collided.

  Tracing the merge/import code while designing this turned up two further,
  live-verified bugs this item hadn't anticipated: `kb merge` could
  silently keep a stale name or drop a side outright depending on merge
  order (`INSERT OR IGNORE` couldn't distinguish a `uuid` collision from a
  name collision), and `kb import` hard-failed the *entire* import, not one
  row, on the same collision. Both are fixed in the same pass — shipping
  the rename completion without it would have made the corruption risk
  worse, not smaller, by making the trigger routine.

  See DR-0026 (`knowledge/decisions/`), which supersedes DR-0024's outright
  refusal (partial) and DR-0025's "a rename crossing machines does not
  reconcile" follow-on (partial). Shipped: `kb project rename OLD NEW`, when
  `OLD` owns records, rewrites every owned record's `project:` frontmatter
  both-or-neither before renaming the project row, via a new
  `RenameProjectRow` library method that skips `RenameProject`'s
  records-owning guard; `--dry-run` and `--root` are new flags. `kb merge`'s
  and `kb import`'s `projects`/`concepts` conflict resolution moved from
  name-keyed to `uuid`-primary, reconciling `name` by `updated_at` the same
  way `description`/`status` already did (DR-0025), with a name-keyed
  fallback retained only for the rare case of two independently created,
  never-synced entities that happen to share a name (DR-0003, unchanged).
  `reportMissing`'s advice no longer names the nonexistent `kb record
  remove` verb, found stale while reproducing this.

- [x] `kb record new`'s default write path moved to `agents/projects/<project>/decisions/`
  for project scope (`agents/decisions/` unchanged for `--workspace`), plus a
  `--dir` override. See `agents-projects-layout-feature-request.md` (filed
  2026-08-28), `DR-0021` and `DR-0022`, and
  `record-layout-and-workspace-init-plan.md`. Migrating existing corpora
  under the old shape (`clasm/decisions/`, `cold/decisions/`,
  `agents/decisions/caltechauthors/`) and whether `kb` should index `plans/`
  or `feature_requests/` at all are both explicitly out of scope, not
  overlooked — see `DR-0021`'s Consequences.

- [x] `kb record new` (and `kb observation add`) run from *inside* a project
  directory no longer silently creates a stray nested corpus or an empty
  ambient `agents/`. Fixed at the path-resolution layer, as this item itself
  suggested: `cmd/kb/main.go`'s ambient `--db` resolution now refuses to open
  (and so auto-create) a database that doesn't exist, naming `kb init` and
  `kb import -in FILE` instead — a wrong-cwd invocation fails loudly rather
  than fabricating a workspace where it happens to stand. See `DR-0021` item 4
  and `DR-0022` (the guard applies only to the true ambient default, not an
  explicit `--db PATH`).

- [x] `kb project set-description NAME DESCRIPTION` — projects had no way to
  correct a description after `add`, `set-status` being the only in-place
  mutation. Raised 2026-08-26 from the `dev-process` project, whose
  description named `DESIGN_DECIDE_PLAN.md` after that file was renamed to
  `DESIGN_REVIEW_PLAN_IMPLEMENT.md`. Refreshes the FTS row and touches
  `updated_at`. See DR-0012.

- [x] `kb concept add` no longer wipes a description. The request had listed
  `concept` among the add-only verbs; it was the opposite —
  `AddConceptWithIdentifier` carried `description = excluded.description`
  unconditionally while both identifier columns beside it were guarded, so
  `kb concept add NAME` with no description silently cleared the stored one
  in the row and in the FTS index. The guard now covers `description` too.
  See DR-0012.

- [x] `kb ingest` pruned neither a relation nor a concept link dropped from a
  record's frontmatter/body, so `record_relations` and `record_concepts` only
  ever grew (found 2026-08-27 and 2026-09-15 respectively, authoring `clasm`
  DR-0170/DR-0171 and WorkLab's DR-0010). Fixed 2026-09-15: `resolveAll`
  now calls the new `ClearRecordRelationsFrom(fromID)` before re-adding a
  record's own supersedes/relates_to edges each run, scoped to forward edges
  so the other side's own declarations survive; `linkWikilinkTags` calls the
  new `ClearRecordConcepts(recordID)` the same way before re-linking. The
  same gap existed in `document_section_concepts` via `tagSection`, fixed
  with the new `ClearDocumentSectionConcepts(sectionID)`.

- [x] `[[NNNN]]` (e.g. `[[0007]]`, `[[DR-0007]]`) in a record body minted a
  junk concept instead of citing a record — found 2026-09-15, same session as
  the concept-prune item above. `linkWikilinkTags` (`cmd/kb/ingest.go`) now
  matches such a name against `recordIDLikeWikilink`
  (`^(?i:dr-)?[0-9]{4}$`), skips linking it, and adds a warning pointing at
  `supersedes`/`relates_to` instead.

- [x] `kb ingest` never updated `records.path` on a pure file move (found
  2026-08-28 migrating `clasm`'s 173-record corpus under the
  `agents/projects/<project>/` layout; WorkLab's data separately repaired
  out-of-band on 2026-09-15, see the git history for that record). Fixed
  2026-09-15: `upsertAll`'s checksum-match (skip) branch now calls the new
  `UpdateRecordPath` when the incoming path differs. The
  "DR-%s was stored at %s" warning now fires only when the checksum *also*
  differs — a path change alone is an ordinary move, not a possible slug
  collision. `reportMissing`'s message no longer asserts deletion as the only
  explanation (it used to say "use kb record remove to drop it" for a record
  that had only moved out of the ingested prefix, which would have deleted
  five live WorkLab records); it now names a move as the other possibility
  and asks for a re-ingest of the new location first.

- [x] `kb search` exited 0 when it found nothing, against the workspace's
  search-tool convention (`~/Laboratory/CLAUDE.md`: exit 1 on no match).
  Fixed 2026-09-15: `cmdSearch` returns an error instead of printing "no
  results" and returning nil, so it now exits 1 in both text and `--json`
  mode.

- [x] `kb observation update` didn't exist — reached for in real usage
  2026-09-16, the same amend-vs-supersede question DR-0012 deliberately left
  open for observations. See DR-0023 (`knowledge/decisions/`): an observation
  is corrected by superseding it, never by mutating its body. Shipped
  2026-09-16: `kb observation update ID BODY...` inserts a new observation
  (inheriting `ID`'s project and kind) and links it to `ID` via a new
  `observation_relations` table — `record_relations`' own shape, reused —
  with `AddObservationRelation`/`ObservationRelationsFor` mirroring
  `AddRecordRelation`/`RelationsFor`. The old observation's body is never
  touched, so history retention is free; no `updated_at` column was added,
  since the new observation's own `created_at` is the correction timestamp.
  `kb observation show ID` now resolves and prints `supersedes`/
  `superseded_by`, mirroring `kb record show`. `kb merge` and JSON-L
  export/import carry `observation_relations` from this release, not as a
  follow-on, per the standing rule that a table missing from the merge
  summary is a table whose loss goes unreported.

- [x] `kb project rename` and `kb concept rename` didn't exist. **Correcting
  this item's own earlier diagnosis**: `set-description`'s reindex was
  blamed for the `kb_fts` duplicate, but `refreshProjectFTS` deletes by
  `source_id`, not by name — a live repro confirmed `set-description`
  correctly repairs a stale label after a raw rename, one row, not two. The
  real duplicate came from a different natural mistake, `project add
  NEWNAME` used to "rename" (`ON CONFLICT(name)` doesn't fire for a new
  name, so it inserts a second, fully independent project). The harder
  failure was worse than described, too: re-ingesting a renamed project's
  corpus without rewriting its files' `project:` frontmatter silently mints
  a *phantom* project under the old name and *duplicates* the record under
  it — reproduced live, not merely asserted. See DR-0024
  (`knowledge/decisions/`) for the full repros and the design. Shipped
  2026-09-17: `kb project rename OLD NEW` refuses if `NEW` exists or if the
  project owns any records, otherwise renames and reuses the existing
  `refreshProjectFTS`. `kb concept rename OLD NEW` ships in the same pass
  with no corpus-refuse condition, since every concept link is a foreign
  key to `concepts.id`, never a name matched from a file — via a new
  `refreshConceptFTS` factored out of `AddConceptWithIdentifier`'s own
  inline version. Rewriting a corpus's frontmatter automatically to lift the
  refusal remains open, filed as its own future record in DR-0024's
  Rejected alternatives.

- [x] Cross-machine reconciliation of an edited project or concept
  description. Deferred out of the `set-description` work (DR-0012) as a
  policy inversion. **Two of this item's own claims were stale by the time
  it was picked up**: `updated_at` already travelled through `merge` for
  `projects` — the bug was `INSERT OR IGNORE` never consulting it, insertion
  order alone deciding the winner, not a missing column; and observations
  need none of this at all, since DR-0023 already resolved observation
  correction via supersession, retiring the question this item was still
  asking. See DR-0025 (`knowledge/decisions/`) for both corrections in full,
  and its repros. Shipped 2026-09-17: `concepts` gained `updated_at`
  (lazily migrated, backfilled to `created_at`, mirroring how
  `concepts.created_at` itself was added). `kb merge`'s `projects`/`concepts`
  passes changed from `INSERT OR IGNORE` to `INSERT OR IGNORE` (new rows)
  plus a guarded `UPDATE ... FROM ... WHERE incoming.updated_at >
  existing.updated_at` (conflicts) — two statements rather than one
  `INSERT ... SELECT ... ON CONFLICT DO UPDATE`, because the pure-Go SQLite
  driver this project uses rejects an UPSERT clause after a SELECT-form
  INSERT ("near DO: syntax error"), confirmed live, even though the same
  UPSERT works after a VALUES-form INSERT elsewhere in this codebase.
  `importProject`/`importConcept` gained the matching comparison at the Go
  level, plus a new `UpdatedAt` field on `projectRecord`/`conceptRecord`.
  `RenameProject`, `RenameConcept`, and `AddConceptWithIdentifier`'s
  `ON CONFLICT` branch now touch `updated_at`, closing two gaps DR-0024 and
  DR-0012 left open now that the column is compared for real.
  `kb-project(1)`/`kb-concept(1)`'s CAVEATS sections now describe what
  actually happens: descriptions/status reconcile by timestamp; a *rename*
  crossing machines still does not, since `merge`/`import` dedupe by name —
  filed as its own follow-on in DR-0025, not solved here.

- [x] A mechanism for knowing when `index.md` needs regenerating — the
  single-corpus half (`--check`, and `set-status`/`supersede` auto-refresh)
  shipped 2026-09-15/16; the multi-corpus half shipped 2026-09-17.
  `kb index ROOT --all [--check]` discovers every corpus under `ROOT` and
  refreshes or checks each one, continuing past one corpus's failure so it
  does not hide the rest, then exits non-zero if any needed attention — one
  call for a whole workspace instead of naming each corpus by hand.

  **Found running it live against the real workspace, before it shipped:
  matching on the filename `index.md` alone is unsafe.** The first version
  walked for any file named `index.md`; against the real Laboratory tree it
  also matched several files with nothing to do with `kb` — a llamafile
  docs-site front page, a Jekyll blog index — and reported them as "stale"
  corpora under `--check`. In write mode it would have silently overwritten
  them with an empty decision-records template. Fixed before ever running in
  write mode against real data, by requiring both signals together: the
  file's own content has to open with this format's generated-file heading,
  *and* the directory has to hold at least one record file. Regression tests
  cover both the check and write paths directly, since this is exactly the
  kind of bug a test written after the fact would not have caught with
  confidence.

  Resolves the "does the index belong on disk at all" question left open
  alongside this item, by default rather than by new argument: `--check` and
  `--all` remove the staleness that was the only real cost of keeping it, so
  the existing case for it — `head`, `grep`, `awk` reach a corpus without
  `kb` installed — stands uncontested. Removing the file was never
  implemented or seriously pursued.

- [x] **Workspace DR-0010: knowledge follows it.** Done 2026-11-09, unreleased: knowledge already seeded a gist only from the author's
  `description`, left `abstract` unread and showed a missing summary as `unsummarized`; knowledge DR-0095 (proposed) says so, and
  `documentdescription_test.go` holds it. No behavior changed. Open: the list of copied blog abstracts DR-0010 mentions (a read-only
  report; the author says whether it is wanted); `abstract` as a fallback for `description` is still a separate request.

## GitHub

- [x] issue #8 project verb should accept project name *Done 2026-12-15, unreleased: `kb project NAME` opens that project on a terminal and acts as `project show NAME` off one. A word after `project` that is not a verb is now a name, so `kb project typo` is not found (exit 1), not a usage error; `-word` stays a usage error.*
      When I used `kb project` I should be able to also
      express the project I want to work on, example
      `kb project cmarkbrowser` would open the project
      view for the cmarkbrowser project. As of kb 0.0.34
      that doesn't work. I think we forgot to implement that.

- [ ] issue #7 PLans are showing up in the plans list
      I've noticed this before but it is still present in the
      kb 0.0.34, when looking at a project's view, the Plan
      will always list zero even through there is a plan document
      being used by the language model system.
      Example, "The plan (plans/20261211-v009-bookmark-import-export-plan.md) has four phases" in my CMarkBrowser project doesn't show up
      in the Plan's in the project view. This limits my ability to
      actual review plans that aren't a PL record.
  
  https://github.com/scripting/BonBon/issues/49
- [ ] issue #6 edit does save the edited results
      When I used the edit option to edit a decision in my knowledge
      base for a project the changes didn't make it back into
      the agents directory tree and my edits were lost.
      I was using kb 0.0.34 abf3eea

- [ ] issue #3 semantic experimental module is problematic
      I like the idea of the semantic module but it makes knowledge cgo dependent. I haven't actually used the feature much so far so I think it might be time to document the experiment then remove it so there is a better release process.
- [ ] issue #4 Integrate a Markdown search engine
      I've created a Markdown search module, CMarkFind, and since the corpus of the agents tree structure is largely Markdown documents it makes sense for that to be indexed and search able. I also think it makes sense to be able to at external references the the knowledge base discoverable through search (thinking of this as an indirect memory).  The knowledge base is about curating information so integrating this makes sense.
- [x] issue #5 When looking at a Project, each view should support ingesting for the project so the view reflects what is one disk
      *Done 2026-12-07, unreleased: `i` on any project tab and `I` on the project list; files waiting are marked; `kb ingest NAME|workspace` reads notes too. Close the GitHub issue at release.*

