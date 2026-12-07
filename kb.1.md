---
title: kb
section: 1
header: user manual
footer: version 0.0.33 3e5ef2b
date: 2026-11-29
author: R. S. Doiel
---

# NAME

kb — command-line and interactive interface for a knowledge base

# SYNOPSIS

kb [-help|-license|-version]

kb [-db PATH] [-json] [-debug] VERB [PARAMETERS...]

kb help [TOPIC]

kb

# DESCRIPTION

kb reads and writes a github.com/rsdoiel/knowledge knowledge base:
projects, observations, concepts, sources, decision records and narrative
documents, with full-text search and a cross-machine merge tool. Every verb
follows the "TOOL VERB PARAMETERS"
model (the same shape as git and go), so scripts and other language-model
harnesses can drive it directly, not just people at a terminal.

Run with no verb at all, on a terminal, to open the interactive interface
instead; see INTERACTIVE INTERFACE below.

# STANDARD OPTIONS

Each is accepted in either dash form: -help and --help are the same option.
All three are answered and exited immediately, without opening or creating a
knowledge base.

-help
: display this help page. "kb help TOPIC" reaches the same text by
  verb, and "kb VERB -help" prints that verb's page

-license
: display the license

-version
: display the program name, version and release hash

The version and license come from version.go, which is regenerated from
codemeta.json, and every help page carries the version it was generated
from — so a page naming a different release is a stale artifact rather than
a difference of opinion.

# GLOBAL OPTIONS

-db PATH
: path to knowledge.db. Without it the workspace is found by walking up from
  the current directory — see WORKSPACE AND ENVIRONMENT

-json
: machine-readable JSON output instead of human-readable text. Applies to
  every verb. An error is written to standard error as a plain "kb: message"
  line, as in text mode, and in this mode also to standard output as a JSON
  object, so standard output is always valid JSON, a failure included. A
  warning or note is plain text on standard error only. A command line whose
  options do not parse has no mode yet and is reported as text.

-i
: open the interface at this command instead of running it. kb -i
  record pending opens the Pending screen, kb -i record show
  harvey/DR-0004 opens the Records screen with the cursor on that record, and
  kb -i alone opens the top menu. It needs a terminal on standard
  input and output and cannot be combined with -json. A command with no
  screen yet is a usage error that says so; it is not run instead. See
  INTERACTIVE INTERFACE

A global option must precede the verb. Parsing stops at the first
non-option argument, which is what lets a verb's own flags through
untouched: in "kb -json ingest DIR --dry-run", -json is global and
--dry-run belongs to ingest.

-debug
: write a JSONL trace of every knowledge-base call (and, in the TUI,
  every input event and view change) to ./kb-debug-<timestamp>.jsonl in
  the current directory. The path is printed to stderr once at startup.
  Applies to every verb and the TUI. Omitting --debug costs nothing —
  no file is written and behavior is unchanged.

# INTERACTIVE INTERFACE

Bare kb, on a terminal, opens a menu with one entry per verb group
(Projects, Records, Observations, Concepts, Sources, Documents, Search, Ingest,
Index, Check), so choosing from it teaches the command line. A header names the
workspace directory, its database and what it holds, because a machine can have
more than one workspace. A group opens its own menu of the things that need no
selection; rows that are not built yet are dimmed with the release that brings
them, and choosing one prints the command that does the same. Projects: Browse
shows the projects, and opening a project shows its observations, concepts,
records, plans and notes as tabs with their counts. Plans are the project's designs
and plans (its records of those kinds, so everything a record can do works there);
Notes are its documents that live under notes/. Both read the database, so a file
on disk that is not in it, or has changed since, is counted at the top of the tab
and i ingests it (for plans, as kb ingest does for the design and plans
directories; for notes, as kb document ingest does for each file). Opening
a tab writes nothing. Enter reads a plan or a note in the pager and e edits it, as on
the Records tab; a note can always be edited, and the edit checks only that its
frontmatter, if it has one, still parses. Records: Browse (newest first) and Pending
(oldest first) show one line a record, in the scope kb record list would
use, and a widens it to every scope. Search opens a menu of scopes (everywhere,
the workspace tier, one row per kind, and the project you are in); a row opens a
prompt with that scope already typed, and the prompt takes what
kb search takes: a scope such as harvey/records and then the term. The
result list is titled with the command that does the same. kb search with
no term, or with only a scope, opens this menu or this prompt on a terminal.

Keys: the arrow keys or j and k move; Enter opens; / filters the list in front of
you as you type (Enter keeps the filter, Esc clears it); S searches, with the
scope of the screen you are on (a project's tabs search that project, a Browse list
its kind: concepts, documents or sources); o, c, r, p and N switch
a project's tabs (observations, concepts, records, plans, notes), and Tab or
Right and Shift+Tab or Left step to the next or previous one. i
on any of those tabs ingests the project, as kb ingest NAME does, and I on the
project list ingests the workspace. What is on disk and not yet ingested is marked
on the project list (name (+3)) and on the tabs (Records (12 +2)), with a line
above the list. Observations are not read from files, and a new concept is counted
only when a record would create it. q goes back to the screen above (the project list to the
Projects menu, a group menu to the top menu) and quits at the top menu. Esc
cancels something in progress, such as a search being typed, and does nothing
otherwise, so it never closes a screen. Ctrl-C quits from anywhere. A line at
the bottom of every screen lists the keys that apply. While you type in the
search prompt every key is text, q included, so a term that starts with q works;
Esc leaves the prompt, and q is a command again afterwards. In the semantic
build Tab in the prompt switches the next search between words, meaning and
both, as kb search -semantic and -hybrid rank them, and the prompt says
which; the plain build has no Tab and no label.

u cuts a link: on a project's Concepts tab it unlinks the selected concept from the
project, and on an observation it lists the observation's concept and source
links to pick one. Either asks for the same typed confirmation as a delete,
keeps both things and shows the kb unlink command that does the same.
Documents → Frontmatter… asks for a file and lists what kb document frontmatter
proposes, with nothing selected: space selects a row, Enter shows the selection
as a dry run, and y writes it.

On a record, on the Records screens and on a project's Records tab, Enter reads
it and s sets its status. Both show the record file in the pager ($KB_PAGER, else
bat, else less -R), with the interface suspended while it runs and restored when
it ends; with no pager the record is shown in a built-in viewer instead (the
arrows or j and k scroll, space pages, g and G jump to the ends, / finds a word,
n and N move between the matches and each match is shown in reverse video on a
terminal with colour, q finishes; long lines wrap, so there is no sideways scroll).
s then offers the moves the
record's status allows, each on one key, and asks for y before it writes, exactly
as kb record set-status REF does, and by the same function. Esc, q and Ctrl-C
back out at either step with nothing written. When it writes, the screen says what
was done and shows the command that does the same, so the interface teaches the
command line; a move the record's file now refuses is reported and writes nothing.

e edits a proposed record, from the same screens and from the built-in viewer while
reading it. The record's file is copied to a draft, $VISUAL (else $EDITOR) runs on
the draft with the interface suspended, and what is saved is checked: the record
must still parse, and its id, uuid, project, kind and status must be unchanged (a
status moves only with s, at a terminal). A draft that passes is shown as a diff of
the file against it; y writes it to the file and ingests the directory, e opens the
editor on the draft again, and n, q or Esc discard it. If the file changed while
the editor was open, nothing is overwritten: the draft is saved beside it as
NAME.edited and the screen says so. An accepted or superseded record is not edited;
supersede it with u. With neither $VISUAL nor $EDITOR set, e says so and does nothing.
A record that is superseded has no move to make and says so before anything is
shown. Accepting is allowed here, since the interface is a terminal.

d deletes the selected thing, from the project list (a project), a project's
observations and concepts tabs, and the Records screens and tab (a record). A
delete is not confirmed with y: a screen shows what will be removed and what points
at it (for a record, the records that supersede or relate to it), and asks you to
type the thing's name, or a record's reference, or an observation's number, exactly.
Only an exact match and Enter delete; Esc cancels. While you type, every key is text,
q included, so a project called quokka can be confirmed. A delete that the command
line would refuse is refused here without a gate and says why: a project that owns
observations, records or documents, and a record whose file still exists (delete the
file first, or retire the record with kb record set-status REF cancelled).
When it deletes, the screen shows the command that does the same. Deleting is local:
kb merge or kb import from a database that still has the thing brings it back.

Changes are made the same way: the item is shown with its current value, the new
one is picked or typed, and old to new is confirmed with y before anything is
written. On the project list s sets a project's status (each status is one key),
e edits its description and r renames it; on an observation e writes a correction
(as kb observation update does, the new text is a new observation that
supersedes the old and the original wording is kept); on a concept e renames it. On a record u makes the selected record
supersede another: it asks whether the replaced record becomes superseded or keeps
its status (kb record supersede --partial), then shows the records of the same tier
in a list; / filters it by reference or title, Enter chooses, q and Esc cancel. A choice
that kb record supersede would refuse (itself, a record that is not there, one
in another tier) is refused on the list with nothing changed, and the confirmation
shows both records and what happens to the replaced one; both files and the database
are written. On a record l links it to another with relates_to by the same list, which a
widens from the record's own tier to every scope; a full reference typed into the filter
reaches a record that is not listed. A record that already links to others is first asked whether
to add a link or remove one (kb record relates-to --remove); remove lists only the
links the record's own file holds. Only the selected record's file and the database are
written. A text field starts from the current text; Enter accepts it, Ctrl-J starts a new
line, Ctrl-U clears the line, and Esc cancels. While you type every key is text,
q included. Each change is made by the command's own function, so a refusal (a
rename onto a name that is taken) is the command's refusal, shown on the screen
with nothing changed, and a success shows the command that does the same.

New things are made with a form: the New project…, New observation…, New concept…,
New source… and New record… rows of the menus, and n on the project list (a project),
a project's observations tab (an observation in that project), its concepts tab (a
concept) and the Records screens (a decision record). The fields are asked one at a
time: a line of text (Enter accepts, Ctrl-J starts a new line, an optional field may
be left empty) or a choice made with one key (an observation's kind: note, finding,
decision, q[u]estion, hypothesis). What has been entered stays on the screen, and the
last screen shows the command that does the same and asks for y. Esc cancels the whole
form at any step and nothing is written; while you type every key is text, q
included. The write is the command's own function, so its refusal (a project that
exists, a source's bad date) is shown as it would be on the command line. A new
decision record is written proposed, as the command does, and reaches the database
at the next kb ingest.

Index (on the top menu) and Records → Format files… run kb index and kb
record fmt straight away, with no confirmation, since both only write generated
files or canonical form and are safe to repeat. They run on the Records scope's
decisions directory (agents/projects/NAME/decisions for a project, the whole agents
tree with every scope, which a widens), the command's own output is shown on a
screen you leave with q, and so is the command that does the same. A scope with no
decisions directory says so and nothing is created.

Ingest (top menu) ingests the workspace at once, as I does on the project list.
Records → Fuzzy-tag… and Documents → Ingest a document…, Tag… and
Fuzzy-tag… show a plan first: the command's own --dry-run output, scrollable with
j and k, with nothing written. y applies it by running the same command without
--dry-run, and the result is shown with the command that does the same; n, q and Esc
leave with nothing done, and Enter does nothing, so a habitual key cannot write. With
every scope the project is asked first; Ingest a document asks for the file, the
project and an optional title, and says when the file has no title in frontmatter
(the offer the command line makes on a terminal cannot run inside the interface);
Documents → Frontmatter… adds one.

Documents → Review queue lists the sections waiting for a person, gist first, with
each one's size, tag density and confidence. Enter on one is a unit of two steps. The
summary is written: in $VISUAL or $EDITOR with the interface suspended, or, with neither
set, in a text area (Enter accepts, Ctrl-J starts a new line, Esc cancels). Only the
summary is edited, and it starts empty (or as the draft, when e writes one again): in
the editor's file a few # lines at the top are removed, and the section's text sits
below a line that begins "# ---- source text", for reference, which that line and
everything under it leaves out; in the text area the section's text is shown under
the box. An empty or unchanged text is refused. Then it is shown above its source,
the whole summary in a pane that scrolls (Tab moves j and k between the summary and
the source), and y saves it as written by a person and promotes it; e writes it again; n, q and Esc leave with nothing done, and what
was approved earlier stays. A section that already has a draft starts at the second
step, so a draft is read beside its source before it is promoted, and promoted as it
is keeps its author. A gist is written from the document's sections in order. The
promote is a person's act at a terminal (DR-0070), which being here meets.

: opens a command line on the menus and the browsing screens: type any command as
you would at the shell (the leading kb is optional) and press Enter. The line is
run by the command line's own code, and what happens next follows the verb's class
(see kb verbs): a read or index runs and its output is shown on a screen you
leave with q; adding and changing writes show the command and ask y, with
record set-status showing old to new; delete asks for the name to be typed, as d
does, for a project, observation, concept or record; ingest and the document and
record fuzzy-tag verbs show their --dry-run first; document review promote ID
opens the review form for a drafted section and document draft asks first; merge,
import, init, model, export and completion are command line only. While you type, every key is text; Esc cancels.

A complete command always runs as a command and prints, on a terminal or not, so
scripts can rely on it. Only an incomplete one opens the interface, and only on
a terminal: bare kb, a bare group (kb record opens the Records menu), and
kb record show or kb project show with no argument. Without a terminal
those are usage errors, exit 2. -i opens the interface at a command that has a
screen; see GLOBAL OPTIONS.

# WORKSPACE AND ENVIRONMENT

A workspace is a directory with an agents/ directory holding knowledge.db, the
working copy, or knowledge.jsonl, the export that is tracked in git. Without
-db, kb walks up from the current directory to the nearest ancestor that
has either file, as git finds .git, so every verb works from any subdirectory
of a workspace. Where one directory has both, the database is used. A directory
elsewhere on the machine is a different workspace and is never reached: each
knowledge base is independent of the others.

A fresh clone has knowledge.jsonl but no knowledge.db, because databases are not
tracked. kb then says so and names the remedy,
"kb import -in agents/knowledge.jsonl", which builds the database in the
workspace rather than in the current directory. It does not suggest init, which
would start an empty history beside the real one.

When the workspace found is not the current directory, kb says which on
standard error, once per command: "kb: using the workspace at DIR (found above
the current directory)". Standard output is untouched, so -json stays parseable.

These environment variables are read, and an option on the command line wins
over each:

KB_DB
: the path to the database, as -db. Not read by init, index, merge or
  completion, which refuse -db

KB_MODEL_DIR
: the directory that holds embedding models, in place of the workspace's
  agents/models/ and the user data directory (see kb-model(1))

KB_PROJECT
: the project to act on when none is given and the current directory belongs to
  no project (record verbs; see kb-record(1)). The directory is closer
  evidence, so it wins over this

KB_CEILING_DIRECTORIES
: directories, separated as PATH is, that the walk up never enters or passes, as
  git's GIT_CEILING_DIRECTORIES. It keeps a scratch directory inside a real
  workspace from reaching that workspace, and is set to the temporary directory
  by the tests

KB_QUIET
: any value but empty, 0 or false silences advisory notes on standard error (the
  workspace note, and a deprecated flag's). It never silences an error

KB_PAGER
: an external program to show a record for review, with its arguments
  (KB_PAGER="bat --paging=always -l markdown"). Unset, kb shows the record
  itself with Markdown highlighting, in the interface's viewer or, for
  record set-status with no status, on the terminal. NO_COLOR turns the
  highlighting off

# VERBS

project
: manage projects — see kb-project(1)

observation
: manage observations — see kb-observation(1)

concept
: manage concepts, show one with what links to it, recall by text — see kb-concept(1)

link, unlink
: link projects/observations to concepts, and remove those links — see
  kb-link(1) and kb-unlink(1)

source
: manage cited sources and retraction checking — see kb-source(1)

search, summary, format
: full-text search and formatted views — see kb-search(1)

merge
: reconcile two knowledge.db files that drifted independently (e.g. across
  machines) into a fresh, deduped output — see kb-merge(1)

check-db
: compare the database with the JSONL dump beside it by full content, and say
  whether to import, export or both — see kb-check-db(1)

stats
: row, link and check counts for the database, and a line per project — see
  kb-stats(1)

story
: the events of a writing project in story order or reading order, and a report
  of continuity problems (it changes nothing) — see kb-story(1)

export, import
: write/read a portable JSON-L snapshot of the database — the no-file-access
  alternative to merge, for syncing over a channel that can only move plain
  text (paste, email, git) — see kb-export(1) and kb-import(1)

ingest
: index a tree of decision records into the knowledge base — see
  kb-ingest(1)

record
: read and maintain decision records — list, pending, show, new, set-status,
  supersede, relates-to, fmt, fuzzy-tag (near-miss concept mentions) — see
  kb-record(1)

document
: ingest, draft, review and tag narrative documents (Markdown, Fountain,
  text) at graduated abstraction levels — see kb-document(1)

index
: generate a decisions/index.md from a directory of records — see
  kb-index(1)

init
: create a new, empty workspace — see kb-init(1)

model
: install, fetch and list the embedding models semantic search uses — see
  kb-model(1)

embed
: bring the semantic-search index in step with the knowledge base — see
  kb-embed(1)

completion
: write a shell completion script for bash or PowerShell, or install it — see
  kb-completion(1)

verbs
: print the verb table: every verb, subverb, flag and write class, as text or
  with -json — see kb-verbs(1)

version, license
: print the version, or the license, as kb -version and -license do — see
  kb-version(1)

# ARGUMENTS

The global options -json, -db and -debug go before the verb: kb
-json project list. After the verb they are refused, not ignored. So is any
other flag a verb does not have, and any surplus argument.
init, index, merge, model and completion never open the ambient database, so -db is
refused for them as well; init takes its target as kb init PATH, merge as -a, -b
and -out.

A name that begins with a dash is given after --, as in
kb project show -- -name, so that it is not read as a flag. Every verb
that takes a name, title or path accepts --, record, document, ingest and
source add included. Words that follow a verb's fixed arguments and are free
text (an observation body, a project description, a retraction note) are taken
as they are, dashes included.

A project or concept name is one line. Surrounding whitespace is trimmed and
any interior run of whitespace, a newline or a tab included, becomes a single
space, so a [[wikilink]] wrapped across two lines names the same concept as
the one-line spelling. A name with any other control character is refused.

# EXIT STATUS

kb follows the workspace exit-code convention (workspace DR-0003, applied
here by DR-0047): 0 and 1 answer the question that was asked, 2 says the command
was wrong, and the sysexits(3) numbers above that say what went wrong, so a
script or a calling tool can tell them apart from the number alone. A command that
works through many items (ingest, index --all, source check-retractions) does all it
can, prints the counts, and then exits with the class of the first failure: it does
not exit 0 with failures, and one bad item does not stop the good ones. With -json
the error is also written to standard output as an object that carries the
class name beside the number, for example
{"error": "...", "class": "no_input", "code": 66}. A command that prints a
result before it fails (ingest, check-retractions) leaves the result and then
the error object on standard output, one after the other.

0
: success. A listing that matches nothing is still success

1
: the command ran correctly and the answer is no: search found nothing; there
  is no such project, concept, observation, source, record or document; a
  record list filter value that nothing carries; an index that is stale; or the
  current state forbids the operation (a concept or source still linked, a
  rename or add onto a name that already exists, a project that still owns
  records, a document section not yet drafted); a record scope that is neither
  a project nor the workspace

2
: usage error: the command line itself is wrong and nothing was attempted. An
  unknown verb, subverb or flag; a missing or surplus argument; a missing
  required flag; any bad value passed on the command line, whether it does not
  parse (a malformed id or date), is outside a closed vocabulary (an observation
  kind, a project status, a record status, kind or trigger given to record new
  or set-status), or is blank. A script can tell "fix the command" (2) from
  "handle the result" (1)

65
: content the command read is wrong: a malformed record file, JSONL or
  document; a file that is not a knowledge base, including a zero-byte one; a
  merge identity collision without -force; a record whose identity or uuid
  conflicts with what is already stored (ingest under the wrong workspace root
  shows as constraint failures). Distinct from 2: the command was right and the
  data was not

66
: a named input or the workspace is missing: no such file or directory, a
  directory where a file is needed, or no workspace above the current directory
  (or one with only knowledge.jsonl, which is to be imported)

69
: a network service could not be reached: source check-retractions, after it has
  tried every source. The sources it could not look up are not known to be clear

70
: an internal error, or an error nothing classified. It is never the answer for
  a known condition: report it

73
: an output could not be created: merge -out already exists; or a directory or
  file cannot be made (export -out in a directory that is missing or naming a
  directory; init or record new under a path that is a file; index where
  index.md cannot be created). Not 73: export -out onto a file that exists
  replaces it, and init on a workspace that exists leaves it alone; both are 0

74
: a read or write failed part way: a disk or database I/O error

75
: the database is locked. Retrying later may succeed

77
: the operating system refused access, including a database file or a record
  file that cannot be opened

78
: not used: kb reads no configuration file, only the environment
  variables under WORKSPACE AND ENVIRONMENT

# SEE ALSO

kb-project(1), kb-observation(1), kb-concept(1),
kb-link(1), kb-unlink(1), kb-source(1),
kb-search(1), kb-merge(1), kb-check-db(1),
kb-stats(1), kb-story(1), kb-export(1),
kb-import(1), kb-ingest(1), kb-record(1),
kb-document(1), kb-index(1), kb-init(1),
kb-model(1), kb-embed(1), kb-completion(1), kb-verbs(1), kb-version(1), kb-topics(1)

