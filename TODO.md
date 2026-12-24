
# Action items

## Requested features

- [ ] A "Q", capital Q, quits the program completely. *Built 2026-12-24, unreleased.*
- [ ] **Offer gomlx/compute the author's Pi 5 and Apple Silicon Mac for arm64 NEON SIMD benchmarks.** In the #44 thread the
  maintainer (Jan Pfeifer) said the missing optimisation for the Pi's Cortex-A76 is arm64 NEON SIMD (it would also help Apple
  users), that scheduling has little left to give, and that they have no Pi or Mac to develop or benchmark on. 77% of our embed
  CPU time is the portable matmul kernel (kb observation 524). The author can run benchmarks on `harvey.local` (Pi 5) and
  `macmini-rd.local` (arm64 Mac) once such a kernel exists; the offer goes in the #44 thread or a new gomlx/compute issue, which
  the author files. The work is upstream; nothing to build here. Added 2026-10-30. *2026-11-09:* not pursued unless the
  benchmark rerun shows a problem. *2026-12-24:* semantic search left `kb` in v0.0.34, so this belongs to the
  `semantic` experiment; its `TODO.md` does not have it yet. Remove it here once it is moved or dropped.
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

## GitHub

- [ ] issue #7: plans do not show in a project's Plans list. *Fixed 2026-12-24, unreleased:* the tab also lists the
  files in `design/` and `plans/` that are not records. Close the issue after the release. The record refining DR-0098
  awaits the author. Not done: the key line still offers `s`, `u` and `d` on a plain file, which answer that it is not a
  record.
- [ ] issue #6: an edit of a decision was lost (kb 0.0.34 `abf3eea`). *Fixed 2026-12-24, unreleased:* an edit that is not
  applied is saved as `NAME.edited`. The reported loss was not reproduced, so close the issue after the release. The
  record refining DR-0101 point 4 awaits the author.
- [ ] issue #3: semantic search was removed in v0.0.34 (DR-0103). Nothing left to build; close the issue on GitHub.
- [ ] issue #4 Integrate a Markdown search engine
      I've created a Markdown search module, CMarkFind, and since the corpus of the agents tree structure is largely Markdown documents it makes sense for that to be indexed and search able. I also think it makes sense to be able to at external references the the knowledge base discoverable through search (thinking of this as an indirect memory).  The knowledge base is about curating information so integrating this makes sense.

  Design it with the document search follow-ups below. It also decides whether plain `kb search` widens to any word
  when the typed query finds little (only the removed hybrid search did that).

## Next release

- [ ] `CHANGES.md` has no entry for what is on `main` since v0.0.34: `kb project NAME` opens that project (issue #8), the
  charm module upgrade, and `fountain` v1.0.6 (which moves the `go` line to 1.27.5).
- [ ] The `kb ingest` help says "Walks PATH" and speaks only of decision records; it takes `NAME|workspace|DIR`, and a
  name or `workspace` reads notes too.

## Follow-ups from completed items

- [ ] A summary typed in the interface and not yet approved is dropped by `n`, `q`, Esc or `Q` on its review screen (from
  reading `tui_summary.go`; not reproduced). The same kind of loss as issue #6.
- [ ] Document search: the excerpt tier and `trust` field of DR-0091, full-text search of section text (DR-0093 `kb_text_fts`), and a `kb check-db` check for the `'document'` search entry.
- [ ] A design or plan file edited by hand can say `status: accepted`; `kb` gates `set-status`, not the file.
- [ ] PL-0001 phase 5: migrate the older designs and plans to records (DR-0100); it starts when the author asks. Only
  `DS-0001` and `PL-0001` are records; the Plans tab lists the rest as plain files.
- [ ] How another workspace, or a renamed `agents/`, is reached now that ingest reads only `agents/` (DR-0102).
- [ ] Manual pages in sections 5 and 7: the design brief (`design/man-page-sections-design.md`) is still in discussion.
- [ ] Story support: beats and compile (DR-0075 items 9 and 11), `kb story` in the interface, and a `story` and concept-kind line in the three skills.
- [ ] harvey's `recallKB` does not read the provenance fields (work in harvey).
- [ ] The author decides whether a read-only report of the copied blog abstracts (workspace DR-0010) is wanted.
- [ ] The author decides whether the five `kind = release` observations on `clasm` and `CMTools` in the second workspace
  are migrated to a valid kind or left (DR-0054).
