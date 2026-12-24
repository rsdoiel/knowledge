package knowledge

import (
	"database/sql"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"

	sqlite "github.com/glebarez/go-sqlite" // pure-Go SQLite driver; registers "sqlite" with database/sql
)

// schema is the DDL applied to a new or existing knowledge base.
const schema = `
CREATE TABLE IF NOT EXISTS projects (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    name        TEXT    NOT NULL UNIQUE,
    description TEXT    NOT NULL DEFAULT '',
    status      TEXT    NOT NULL DEFAULT 'active',
    created_at  DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at  DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS observations (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    project_id INTEGER REFERENCES projects(id) ON DELETE CASCADE,
    kind       TEXT    NOT NULL DEFAULT 'note',
    body       TEXT    NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS concepts (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    name        TEXT NOT NULL UNIQUE,
    description TEXT NOT NULL DEFAULT '',
    created_at  DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS observation_concepts (
    observation_id INTEGER REFERENCES observations(id) ON DELETE CASCADE,
    concept_id     INTEGER REFERENCES concepts(id)     ON DELETE CASCADE,
    PRIMARY KEY (observation_id, concept_id)
);

CREATE TABLE IF NOT EXISTS observation_relations (
    from_id      INTEGER NOT NULL REFERENCES observations(id) ON DELETE CASCADE,
    to_id        INTEGER NOT NULL REFERENCES observations(id) ON DELETE CASCADE,
    relationship TEXT    NOT NULL,
    PRIMARY KEY (from_id, to_id, relationship)
);

CREATE TABLE IF NOT EXISTS project_concepts (
    project_id INTEGER REFERENCES projects(id) ON DELETE CASCADE,
    concept_id INTEGER REFERENCES concepts(id) ON DELETE CASCADE,
    PRIMARY KEY (project_id, concept_id)
);

CREATE VIEW IF NOT EXISTS project_summary AS
    SELECT p.id,
           p.name,
           p.status,
           p.description,
           GROUP_CONCAT(c.name, ', ') AS concepts
    FROM   projects p
    LEFT JOIN project_concepts pc ON pc.project_id = p.id
    LEFT JOIN concepts c          ON c.id = pc.concept_id
    GROUP BY p.id;

PRAGMA foreign_keys = ON;
PRAGMA journal_mode = WAL;
PRAGMA busy_timeout = 5000;
`

// sourcesSchema creates the sources authority table and observation_sources join
// table. Applied after the main schema; CREATE TABLE IF NOT EXISTS is idempotent.
const sourcesSchema = `
CREATE TABLE IF NOT EXISTS sources (
    id               INTEGER  PRIMARY KEY AUTOINCREMENT,
    title            TEXT     NOT NULL,
    identifier_type  TEXT     NOT NULL DEFAULT '',
    identifier_value TEXT     NOT NULL DEFAULT '',
    authors          TEXT     NOT NULL DEFAULT '',
    published_date   TEXT     NOT NULL DEFAULT '',
    publisher        TEXT     NOT NULL DEFAULT '',
    rights           TEXT     NOT NULL DEFAULT '',
    version          TEXT     NOT NULL DEFAULT '',
    retracted        INTEGER  NOT NULL DEFAULT 0,
    retraction_note  TEXT     NOT NULL DEFAULT '',
    first_seen_at    DATETIME DEFAULT CURRENT_TIMESTAMP,
    last_checked_at  DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_sources_identifier
    ON sources(identifier_type, identifier_value)
    WHERE identifier_type != '' AND identifier_value != '';

CREATE TABLE IF NOT EXISTS observation_sources (
    observation_id INTEGER NOT NULL REFERENCES observations(id) ON DELETE CASCADE,
    source_id      INTEGER NOT NULL REFERENCES sources(id)      ON DELETE RESTRICT,
    relationship   TEXT    NOT NULL DEFAULT 'cited',
    PRIMARY KEY (observation_id, source_id)
);
`

// ftsSchema creates the FTS5 virtual table used by Search. It is applied
// separately from the main schema so that a missing FTS5 compile flag does not
// prevent the knowledge base from opening.
const ftsSchema = `
CREATE VIRTUAL TABLE IF NOT EXISTS kb_fts USING fts5(
    body,
    kind,
    label       UNINDEXED,
    descr       UNINDEXED,
    source_type UNINDEXED,
    source_id   UNINDEXED,
    project_id  UNINDEXED
);
`

/** KnowledgeBase is a SQLite3-backed store for projects, observations, and
 * concepts. The database file is created automatically on first use at
 * whatever path Open is given.
 *
 * Example:
 *   kb, err := Open(DefaultPath(root))
 *   if err != nil {
 *       log.Fatal(err)
 *   }
 *   defer kb.Close()
 */
type KnowledgeBase struct {
	db           *sql.DB
	path         string // absolute path to the SQLite file
	workspace    string // name of the workspace this database belongs to
	ftsAvailable bool   // true when the FTS5 virtual table was successfully created
}

// Path returns the absolute path of the open knowledge base file.
func (kb *KnowledgeBase) Path() string { return kb.path }

/** Workspace returns the name of the workspace this database belongs to: the
 * base name of the workspace root, which is the parent of the directory
 * holding the database. A database at ~/WorkLab/agents/knowledge.db reports
 * "WorkLab".
 *
 * It is derived from the path rather than configured or stored in a record
 * file, so there is nothing to keep in sync and nothing to get wrong.
 *
 * Returns:
 *   string — the workspace name.
 *
 * Example:
 *   kb, _ := Open("/home/u/WorkLab/agents/knowledge.db")
 *   fmt.Println(kb.Workspace()) // "WorkLab"
 */
func (kb *KnowledgeBase) Workspace() string { return kb.workspace }

// workspaceFromDBPath returns the workspace a database belongs to: the base
// name of the parent of the directory holding it.
func workspaceFromDBPath(dbPath string) string {
	abs, err := filepath.Abs(dbPath)
	if err != nil {
		abs = dbPath
	}
	return filepath.Base(filepath.Dir(filepath.Dir(abs)))
}

/** Project represents a single project row in the knowledge base.
 *
 * Example:
 *   projects, err := kb.Projects()
 *   for _, p := range projects {
 *       fmt.Printf("%d  %s  [%s]\n", p.ID, p.Name, p.Status)
 *   }
 */
type Project struct {
	ID          int64
	Name        string
	Description string
	Status      string
	CreatedAt   time.Time
}

/** Observation represents a single timestamped note, finding, decision,
 * question, or hypothesis attached to a project. SourceDOI records the
 * normalized DOI of the paper the observation was extracted from, if any;
 * it is "" for observations not tied to a specific source document.
 *
 * Example:
 *   obs, err := kb.Observations(projectID)
 *   for _, o := range obs {
 *       fmt.Printf("[%s] %s\n", o.Kind, o.Body)
 *   }
 */
type Observation struct {
	ID        int64
	ProjectID int64
	Kind      string
	Body      string
	SourceDOI string
	CreatedAt time.Time
	// Status is "reviewed" (trusted: searchable, recalled) or "drafted"
	// (written by a model, invisible until a person promotes it; DR-0090).
	Status string
	// GeneratedBy names the drafter of a drafted observation; "" otherwise.
	GeneratedBy string
	// Confidence is the drafter's 0 to 1 estimate, or nil when none was given.
	Confidence *float64
}

/** Concept represents a named idea or term that can be linked to projects and
 * observations. A concept may also represent a scholarly entity — a paper,
 * person, institution, or funder — in which case IdentifierType is one of
 * the IdentifierType values (e.g. "doi", "orcid", "ror", "fundref") and
 * IdentifierValue is that identifier's normalized (extended) form. Both
 * fields are "" for concepts that are plain ideas/terms, not entities.
 *
 * Example:
 *   concepts, err := kb.Concepts()
 *   for _, c := range concepts {
 *       fmt.Println(c.Name, "-", c.Description)
 *       if c.IdentifierType != "" {
 *           fmt.Printf("  %s: %s\n", c.IdentifierType, c.IdentifierValue)
 *       }
 *   }
 */
type Concept struct {
	ID              int64
	Name            string
	Description     string
	IdentifierType  string
	IdentifierValue string
	// Kind is what the concept names: one of ConceptKinds. "other" is the
	// default and the value for every concept that predates kinds (DR-0078).
	Kind string
}

// kbAlterStmts are lazy-migration ALTER TABLE statements that add
// scholarly-identifier columns to pre-existing knowledge bases: a paper's
// DOI for observations extracted from it, and an identifier type/value pair
// (e.g. ORCID, ROR, FundRef — see IdentifierType) for concepts that
// represent scholarly entities. SQLite ignores "duplicate column name"
// errors via _, _ = db.Exec(...).
var kbAlterStmts = []string{
	`ALTER TABLE observations ADD COLUMN source_doi TEXT NOT NULL DEFAULT ''`,
	`ALTER TABLE observations ADD COLUMN project_id INTEGER REFERENCES projects(id)`,
	// No DEFAULT clause: SQLite rejects ADD COLUMN with a non-constant
	// default (CURRENT_TIMESTAMP) on a table that already has rows, which
	// every real-world legacy concepts table does. Existing rows are
	// backfilled separately, below.
	`ALTER TABLE concepts ADD COLUMN created_at DATETIME`,
	// Same reasoning as created_at above: no default, backfilled separately.
	// See DR-0025.
	`ALTER TABLE concepts ADD COLUMN updated_at DATETIME`,
	`ALTER TABLE concepts ADD COLUMN identifier_type TEXT NOT NULL DEFAULT ''`,
	`ALTER TABLE concepts ADD COLUMN identifier_value TEXT NOT NULL DEFAULT ''`,
	`ALTER TABLE projects ADD COLUMN uuid TEXT NOT NULL DEFAULT ''`,
	`ALTER TABLE projects ADD COLUMN origin_host TEXT NOT NULL DEFAULT ''`,
	`ALTER TABLE observations ADD COLUMN uuid TEXT NOT NULL DEFAULT ''`,
	`ALTER TABLE observations ADD COLUMN origin_host TEXT NOT NULL DEFAULT ''`,
	// DR-0090: draft-then-promote. Every existing row is trusted.
	`ALTER TABLE observations ADD COLUMN status TEXT NOT NULL DEFAULT 'reviewed'`,
	`ALTER TABLE observations ADD COLUMN generated_by TEXT NOT NULL DEFAULT ''`,
	`ALTER TABLE observations ADD COLUMN confidence REAL`,
	`ALTER TABLE concepts ADD COLUMN uuid TEXT NOT NULL DEFAULT ''`,
	`ALTER TABLE concepts ADD COLUMN origin_host TEXT NOT NULL DEFAULT ''`,
	`ALTER TABLE concepts ADD COLUMN kind TEXT NOT NULL DEFAULT 'other'`,
}

// kbDocumentsAlterStmts are lazy-migration statements for the documents table,
// applied after documentsSchema creates it. description holds the front-matter
// description verbatim (DR-0091 item 4, DR-0092): the document search entry
// needs it, and until now it survived only as the gist row's drafted summary,
// which search must never read (DR-0070).
var kbDocumentsAlterStmts = []string{
	`ALTER TABLE documents ADD COLUMN description TEXT NOT NULL DEFAULT ''`,
}

// kbSourcesAlterStmts are lazy-migration statements for the sources table,
// applied separately since sources doesn't exist yet when kbAlterStmts runs.
var kbSourcesAlterStmts = []string{
	// DR-0081: the version and content hash of the cited work, per citation.
	`ALTER TABLE observation_sources ADD COLUMN source_version TEXT NOT NULL DEFAULT ''`,
	`ALTER TABLE observation_sources ADD COLUMN source_hash TEXT NOT NULL DEFAULT ''`,
	`ALTER TABLE sources ADD COLUMN uuid TEXT NOT NULL DEFAULT ''`,
	`ALTER TABLE sources ADD COLUMN origin_host TEXT NOT NULL DEFAULT ''`,
}

// backfillUUIDs assigns a UUID v7 and the "unknown" origin_host sentinel to
// every row in table whose uuid is still empty. It is idempotent: once every
// row has a non-empty uuid, the SELECT returns nothing and it is a no-op.
func backfillUUIDs(db *sql.DB, table string) error {
	rows, err := db.Query(`SELECT id FROM ` + table + ` WHERE uuid = ''`)
	if err != nil {
		return err
	}
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return err
		}
		ids = append(ids, id)
	}
	rows.Close()
	for _, id := range ids {
		u, err := uuid.NewV7()
		if err != nil {
			return err
		}
		if _, err := db.Exec(
			`UPDATE `+table+` SET uuid = ?, origin_host = 'unknown' WHERE id = ? AND uuid = ''`,
			u.String(), id,
		); err != nil {
			return err
		}
	}
	return nil
}

/** DefaultPath returns the conventional knowledge.db location under root
 * (root + "agents/knowledge.db"), for callers with no path override of
 * their own.
 *
 * Parameters:
 *   root (string) — the project or workspace root directory.
 *
 * Returns:
 *   string — root joined with "agents/knowledge.db".
 *
 * Example:
 *   dbPath := DefaultPath("/home/user/myproject")
 *   kb, err := Open(dbPath)
 */
func DefaultPath(root string) string {
	return filepath.Join(root, "agents", "knowledge.db")
}

/** Open opens (or creates) the SQLite knowledge base at dbPath. The schema
 * is applied on every open so that tables are created on first use without
 * manual migration.
 *
 * Parameters:
 *   dbPath (string) — full path to the knowledge.db file.
 *
 * Returns:
 *   *KnowledgeBase — ready-to-use knowledge base handle.
 *   error          — if the database file cannot be opened or the schema
 *                    cannot be applied.
 *
 * Example:
 *   kb, err := Open(DefaultPath("/home/user/myproject"))
 *   if err != nil {
 *       log.Fatal(err)
 *   }
 *   defer kb.Close()
 */
func Open(dbPath string) (*KnowledgeBase, error) {
	return openWithWorkspace(dbPath, workspaceFromDBPath(dbPath))
}

/** refusedByOS tells a database the operating system will not let us open from
 * the other ways SQLite can fail to. SQLite reports both as "unable to open
 * database file" and the driver gives no errno, so on that failure the file is
 * tried with the OS directly; if the OS refuses, the permission error is joined
 * to err so errors.Is(err, fs.ErrPermission) holds and a caller can tell a
 * refused file from a broken one. Any other err is returned unchanged.
 *
 * Parameters:
 *   dbPath (string) — the database file that failed to open.
 *   err    (error)  — the error SQLite returned.
 *
 * Returns:
 *   error — err, or err joined with the OS permission error.
 *
 * Example:
 *   return fmt.Errorf("apply schema: %w", refusedByOS(path, err))
 */
func refusedByOS(dbPath string, err error) error {
	var se *sqlite.Error
	if !errors.As(err, &se) || se.Code()&0xff != 14 { // SQLITE_CANTOPEN
		return err
	}
	f, openErr := os.OpenFile(dbPath, os.O_RDWR, 0)
	if openErr == nil {
		f.Close()
		return err
	}
	if errors.Is(openErr, fs.ErrPermission) {
		return errors.Join(err, openErr)
	}
	return err
}

// openWithWorkspace is Open with the workspace name supplied rather than
// derived. Everywhere the database is where it came from, the path is the
// evidence and Open's derivation is correct. A merge scratch copy is the one
// place it is not: the copy lives under a temp directory, so deriving from it
// would backfill records.workspace with a temp name (DR-0014). Only
// NormalizeForMerge passes a workspace that is not this file's own.
func openWithWorkspace(dbPath, workspace string) (*KnowledgeBase, error) {
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		return nil, fmt.Errorf("knowledge: create directory for %s: %w", dbPath, err)
	}
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("knowledge: open %s: %w", dbPath, err)
	}
	db.SetMaxOpenConns(1) // SQLite WAL works best with a single writer
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("knowledge: apply schema: %w", refusedByOS(dbPath, err))
	}
	for _, stmt := range kbAlterStmts {
		_, _ = db.Exec(stmt)
	}
	// One-time backfill for concepts rows that predate the created_at column
	// (see the comment on the ALTER statement above). Idempotent: once every
	// row has a non-null created_at, the UPDATE matches no rows.
	_, _ = db.Exec(`UPDATE concepts SET created_at = CURRENT_TIMESTAMP WHERE created_at IS NULL`)
	// Same for updated_at (DR-0025): a row that predates the column, or has
	// never been touched since, reads as "last touched at creation" rather
	// than null.
	_, _ = db.Exec(`UPDATE concepts SET updated_at = created_at WHERE updated_at IS NULL`)
	if _, err := db.Exec(sourcesSchema); err != nil {
		db.Close()
		return nil, fmt.Errorf("knowledge: apply sources schema: %w", err)
	}
	for _, stmt := range kbSourcesAlterStmts {
		_, _ = db.Exec(stmt)
	}
	if _, err := db.Exec(recordsSchema); err != nil {
		db.Close()
		return nil, fmt.Errorf("knowledge: apply records schema: %w", err)
	}
	if err := applyRecordsMigration(db, workspace); err != nil {
		db.Close()
		return nil, fmt.Errorf("knowledge: migrate records: %w", err)
	}
	if _, err := db.Exec(documentsSchema); err != nil {
		db.Close()
		return nil, fmt.Errorf("knowledge: apply documents schema: %w", err)
	}
	for _, stmt := range kbDocumentsAlterStmts {
		_, _ = db.Exec(stmt) // a duplicate column name on an up-to-date database is expected
	}
	// The citation join tables of DR-0081 need documents, records and sources
	// to exist, so they are applied after all three.
	if _, err := db.Exec(documentSourcesSchema + recordSourcesSchema); err != nil {
		db.Close()
		return nil, fmt.Errorf("knowledge: apply citation schema: %w", err)
	}
	if _, err := db.Exec(storyEventsSchema); err != nil {
		db.Close()
		return nil, fmt.Errorf("knowledge: apply story_events schema: %w", err)
	}
	if _, err := db.Exec(storyKnowledgeSchema); err != nil {
		db.Close()
		return nil, fmt.Errorf("knowledge: apply story_knowledge schema: %w", err)
	}
	// One-time data migration: promote existing source_doi values into the
	// sources authority table and link them via observation_sources.
	_, _ = db.Exec(`
		INSERT OR IGNORE INTO sources (title, identifier_type, identifier_value)
		SELECT 'Source (DOI: ' || source_doi || ')', 'doi', source_doi
		FROM observations WHERE source_doi != ''`)
	_, _ = db.Exec(`
		INSERT OR IGNORE INTO observation_sources (observation_id, source_id, relationship)
		SELECT o.id, s.id, 'cited'
		FROM observations o JOIN sources s ON s.identifier_value = o.source_doi
		WHERE o.source_doi != ''`)
	for _, t := range []string{"projects", "observations", "concepts", "sources"} {
		if err := backfillUUIDs(db, t); err != nil {
			db.Close()
			return nil, fmt.Errorf("knowledge: backfill uuid on %s: %w", t, err)
		}
		_, _ = db.Exec(`CREATE UNIQUE INDEX IF NOT EXISTS idx_` + t + `_uuid ON ` + t + `(uuid)`)
	}
	kb := &KnowledgeBase{db: db, path: dbPath, workspace: workspace}
	if err := migrateExperimentsToProjects(kb); err != nil {
		db.Close()
		return nil, fmt.Errorf("knowledge: migrate experiments: %w", err)
	}
	if _, err := db.Exec(ftsSchema); err == nil {
		kb.ftsAvailable = true
		_ = kb.rebuildFTSIfNeeded()
		kb.backfillSourceFTS()
		kb.backfillDocumentSummaryFTS()
		kb.backfillDocumentFTS()
		if _, err := db.Exec(textSchema); err != nil {
			db.Close()
			return nil, fmt.Errorf("knowledge: apply text search schema: %w", err)
		}
	}
	return kb, nil
}

// migrateExperimentsToProjects bridges a pre-harvey, hand-authored
// agents/knowledge.db (experiments/experiment_concepts/experiment_id,
// documented historically in the Laboratory root CLAUDE.md, predating this
// package — harvey's own schema has used projects/project_id since its
// first commit) onto the current projects/project_id schema. No-op if the
// legacy experiments table doesn't exist. Idempotent: a second call finds
// no unmigrated rows, since every write here is guarded by a "not already
// migrated" condition (name lookup before insert, project_id IS NULL
// before update, INSERT OR IGNORE on the join table's primary key).
// experiments/experiment_concepts are never modified or dropped.
func migrateExperimentsToProjects(kb *KnowledgeBase) error {
	var hasExperiments int
	if err := kb.db.QueryRow(
		`SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='experiments'`,
	).Scan(&hasExperiments); err != nil {
		return err
	}
	if hasExperiments == 0 {
		return nil
	}

	rows, err := kb.db.Query(`SELECT id, name, language, repo_url FROM experiments`)
	if err != nil {
		return err
	}
	type legacyExperiment struct {
		id                   int64
		name, language, repo string
	}
	var experiments []legacyExperiment
	for rows.Next() {
		var e legacyExperiment
		var language, repo sql.NullString
		if err := rows.Scan(&e.id, &e.name, &language, &repo); err != nil {
			rows.Close()
			return err
		}
		e.language, e.repo = language.String, repo.String
		experiments = append(experiments, e)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	rows.Close()

	for _, e := range experiments {
		var projectID int64
		err := kb.db.QueryRow(`SELECT id FROM projects WHERE name = ?`, e.name).Scan(&projectID)
		switch {
		case err == sql.ErrNoRows:
			var desc string
			switch {
			case e.language == "" && e.repo == "":
				desc = ""
			case e.language == "":
				desc = e.repo
			case e.repo == "":
				desc = e.language
			default:
				desc = e.language + " — " + e.repo
			}
			// addProject, not AddProject: migrating a legacy database must
			// carry its rows across as they are, not fail Open on a name the
			// public API would now refuse.
			projectID, err = kb.addProject(e.name, desc, "active")
			if err != nil {
				return fmt.Errorf("migrate experiment %q: %w", e.name, err)
			}
		case err != nil:
			return err
		}

		if _, err := kb.db.Exec(
			`UPDATE observations SET project_id = ? WHERE experiment_id = ? AND project_id IS NULL`,
			projectID, e.id,
		); err != nil {
			return fmt.Errorf("migrate observations for experiment %q: %w", e.name, err)
		}

		if _, err := kb.db.Exec(
			`INSERT OR IGNORE INTO project_concepts (project_id, concept_id)
			 SELECT ?, concept_id FROM experiment_concepts WHERE experiment_id = ?`,
			projectID, e.id,
		); err != nil {
			return fmt.Errorf("migrate concepts for experiment %q: %w", e.name, err)
		}
	}
	return nil
}

/** Close releases the database connection. It should be deferred immediately
 * after a successful Open call.
 *
 * Returns:
 *   error — from the underlying sql.DB.Close call.
 *
 * Example:
 *   kb, _ := Open(dbPath)
 *   defer kb.Close()
 */
func (kb *KnowledgeBase) Close() error {
	return kb.db.Close()
}

// ─── Projects ────────────────────────────────────────────────────────────────

/** AddProject inserts a new project row and returns its auto-assigned ID. If a
 * project with the same name already exists, its ID is returned instead.
 *
 * Parameters:
 *   name        (string) — unique project name.
 *   description (string) — short human-readable description.
 *
 * Returns:
 *   int64 — ID of the inserted or existing project.
 *   error — if name is blank, or on database failure.
 *
 * Example:
 *   id, err := kb.AddProject("harvey", "Terminal coding agent backed by Ollama")
 */
func (kb *KnowledgeBase) AddProject(name, description string) (int64, error) {
	name, err := CleanName("project", name)
	if err != nil {
		return 0, err
	}
	return kb.addProject(name, description, "active")
}

/** CleanName makes a project or concept name one tidy line: it trims the ends,
 * collapses every interior run of whitespace (a newline, a tab, a non-breaking
 * space, two spaces) to a single space, and refuses a name that is empty
 * afterwards or holds any other control character.
 *
 * A blank name is never meaningful: it sorts first in every list, cannot be
 * typed back to select it, and used to be storable by `kb project add ''`.
 * Trimming matches what ingest already does to wikilink and tag text, so a
 * padded name resolves to the row it plainly means instead of forking a
 * duplicate. Collapsing does the same for a hard-wrapped [[wikilink]]: the
 * wrapped spelling and the one-line spelling are the same concept, and neither
 * can put a newline into a project list row or a directory name. A control
 * character such as ESC or NUL is never part of a real name and would reach the
 * terminal as typed, so it is refused (DR-0046, reversing DR-0042 item 1's
 * "interior whitespace is left alone").
 *
 * Parameters:
 *   kind (string) — "project" or "concept"; only used in the error message.
 *   name (string) — the name as supplied.
 *
 * Returns:
 *   string — the cleaned name.
 *   error  — if the cleaned name is empty or holds a control character.
 *
 * Example:
 *   name, err := CleanName("concept", "deterministic\noutput") // "deterministic output", nil
 */
func CleanName(kind, name string) (string, error) {
	name = strings.Join(strings.Fields(name), " ")
	if name == "" {
		return "", invalidf("knowledge: %s name must not be empty", kind)
	}
	for _, r := range name {
		if unicode.IsControl(r) {
			return "", invalidf("knowledge: %s name must not contain the control character %U", kind, r)
		}
	}
	// "workspace" is the canonical name of the workspace tier in a record
	// reference (workspace/DR-0003); a project of that name could never be
	// reached by one.
	if kind == "project" && strings.EqualFold(name, "workspace") {
		return "", invalidf("knowledge: %q is reserved: it names the workspace tier in a record reference", name)
	}
	return name, nil
}

// validProjectStatuses are the allowed values for projects.status (see
// kb-schema's "Valid values" table). Not enforced by the database itself
// (no CHECK constraint), only by AddProjectWithStatus/SetProjectStatus.
var validProjectStatuses = map[string]bool{
	"concept":   true,
	"active":    true,
	"paused":    true,
	"concluded": true,
}

/** AddProjectWithStatus is like AddProject but sets an explicit status
 * instead of the "active" default. status must be one of concept, active,
 * paused, or concluded.
 *
 * Parameters:
 *   name        (string) — unique project name.
 *   description (string) — short human-readable description.
 *   status      (string) — one of concept, active, paused, concluded.
 *
 * Returns:
 *   int64 — ID of the inserted or existing project. If the project already
 *           existed, its status is left unchanged (same no-op convention
 *           as AddProject).
 *   error — on database failure, if status is not one of the allowed values, or if name is blank.
 *
 * Example:
 *   id, err := kb.AddProjectWithStatus("harvey", "Terminal coding agent", "concept")
 */
func (kb *KnowledgeBase) AddProjectWithStatus(name, description, status string) (int64, error) {
	if !validProjectStatuses[status] {
		return 0, invalidf("knowledge: invalid project status %q (want concept, active, paused, or concluded)", status)
	}
	name, err := CleanName("project", name)
	if err != nil {
		return 0, err
	}
	return kb.addProject(name, description, status)
}

func (kb *KnowledgeBase) addProject(name, description, status string) (int64, error) {
	u, err := uuid.NewV7()
	if err != nil {
		return 0, fmt.Errorf("knowledge: generate uuid: %w", err)
	}
	host, _ := os.Hostname()
	var id int64
	err = kb.db.QueryRow(
		`INSERT INTO projects (name, description, status, uuid, origin_host) VALUES (?, ?, ?, ?, ?)
		 ON CONFLICT(name) DO UPDATE SET updated_at = CURRENT_TIMESTAMP
		 RETURNING id`,
		name, description, status, u.String(), host,
	).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("knowledge: add project: %w", err)
	}
	kb.refreshProjectFTS(id, name, description)
	return id, nil
}

// refreshProjectFTS replaces the project's kb_fts row so search reflects the
// current name and description. Delete-then-insert rather than update, since
// kb_fts is an external-content-free FTS5 table with no unique key to upsert
// against; skipping the delete would leave a second row behind and let bm25
// count the same project twice. A no-op when FTS5 is not compiled in, and
// deliberately silent on failure — search is an index over the real tables,
// so a failed reindex must not fail the write that already succeeded.
func (kb *KnowledgeBase) refreshProjectFTS(id int64, name, description string) {
	if !kb.ftsAvailable {
		return
	}
	_, _ = kb.db.Exec(
		`DELETE FROM kb_fts WHERE source_type = 'project' AND source_id = ?`, id)
	_, _ = kb.db.Exec(
		`INSERT INTO kb_fts(body, kind, label, descr, source_type, source_id, project_id)
		 VALUES (?, 'project', ?, ?, 'project', ?, ?)`,
		name+" "+description, name, description, id, id)
}

/** SetProjectStatus updates an existing project's status. status must be
 * one of concept, active, paused, or concluded.
 *
 * Parameters:
 *   name   (string) — the project's unique name.
 *   status (string) — one of concept, active, paused, concluded.
 *
 * Returns:
 *   error — if status is invalid, the project does not exist, or on
 *           database failure.
 *
 * Example:
 *   err := kb.SetProjectStatus("harvey", "paused")
 */
func (kb *KnowledgeBase) SetProjectStatus(name, status string) error {
	if !validProjectStatuses[status] {
		return invalidf("knowledge: invalid project status %q (want concept, active, paused, or concluded)", status)
	}
	res, err := kb.db.Exec(
		`UPDATE projects SET status = ?, updated_at = CURRENT_TIMESTAMP WHERE name = ?`,
		status, name,
	)
	if err != nil {
		return fmt.Errorf("knowledge: set project status: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("knowledge: set project status: %w", err)
	}
	if n == 0 {
		return notFoundf("knowledge: project %q not found", name)
	}
	return nil
}

/** SetProjectDescription replaces an existing project's description and
 * reindexes it for search. A description is grounding context — it is what
 * ProjectByName reports and what Search returns as a snippet — so this is
 * how a description that has gone stale gets corrected without hand-written
 * SQL against the database.
 *
 * An empty description is honoured rather than rejected: clearing one here is
 * explicit, unlike on AddConcept, where an omitted description is far more
 * likely to be an accident than an instruction.
 *
 * updated_at is touched. Nothing reads it across machines yet — MergeKnowledgeBases
 * and ImportJSONL both resolve a conflict in favour of the row already present,
 * without consulting it — but recording it now is what makes a later
 * last-writer-wins reconciliation possible at all.
 *
 * Parameters:
 *   name        (string) — the project's unique name.
 *   description (string) — the replacement description; "" clears it.
 *
 * Returns:
 *   error — if the project does not exist, or on database failure.
 *
 * Example:
 *   err := kb.SetProjectDescription("dev-process", "names DESIGN_REVIEW_PLAN_IMPLEMENT.md")
 */
func (kb *KnowledgeBase) SetProjectDescription(name, description string) error {
	var id int64
	err := kb.db.QueryRow(
		`UPDATE projects SET description = ?, updated_at = CURRENT_TIMESTAMP
		 WHERE name = ?
		 RETURNING id`,
		description, name,
	).Scan(&id)
	if err == sql.ErrNoRows {
		return notFoundf("knowledge: project %q not found", name)
	}
	if err != nil {
		return fmt.Errorf("knowledge: set project description: %w", err)
	}
	kb.refreshProjectFTS(id, name, description)
	return nil
}

/** RenameProject changes a project's name, refreshing its kb_fts row via the
 * same refreshProjectFTS a description correction already uses. Refuses
 * outright when the project owns any records: a decision record's project:
 * frontmatter has to match projects.name, and kb ingest resolves that field
 * by name on every run, so a rename with no corresponding rewrite of the
 * corpus's files makes the next ingest mint a phantom project under the old
 * name and duplicate every record under it — reproduced and recorded in
 * DR-0024. Rewriting a corpus automatically is out of scope here; refusing
 * is the safe default until that lands.
 *
 * Parameters:
 *   old (string) — the project's current name.
 *   new (string) — the replacement name.
 *
 * Returns:
 *   error — if old does not exist, new is blank or already names another project, the
 *           project owns any records, or on database failure.
 *
 * Example:
 *   err := kb.RenameProject("caltechcampuspubs_static", "ep3StaticSite")
 */
func (kb *KnowledgeBase) RenameProject(old, new string) error {
	new, err := CleanName("project", new)
	if err != nil {
		return err
	}
	id, description, err := kb.resolveProjectRename(old, new)
	if err != nil {
		return err
	}
	var records int
	if err := kb.db.QueryRow(`SELECT COUNT(*) FROM records WHERE project_id = ?`, id).Scan(&records); err != nil {
		return fmt.Errorf("knowledge: rename project: %w", err)
	}
	if records > 0 {
		return conflictf(
			"knowledge: project %q owns %d record(s); renaming would desync its corpus's project: frontmatter from the database on the next ingest — rewrite the corpus's frontmatter and re-ingest first",
			old, records)
	}
	return kb.renameProjectRow(id, new, description)
}

/** RenameProjectRow renames a project's row and refreshes its kb_fts entry,
 * exactly like RenameProject, but skips the records-owning guard. It exists
 * for a caller that has already rewritten every owned record's project:
 * frontmatter on disk itself — cmd/kb's `kb project rename` orchestration,
 * per DR-0026 — and must therefore run only after that corpus rewrite is
 * confirmed complete, never on its own against a project with records whose
 * files have not been touched: that is exactly the corruption RenameProject
 * refuses to cause.
 *
 * Parameters:
 *   old (string) — the project's current name.
 *   new (string) — the replacement name.
 *
 * Returns:
 *   error — if old does not exist, new is blank or already names another project, or on
 *           database failure.
 *
 * Example:
 *   err := kb.RenameProjectRow("caltechcampuspubs_static", "ep3StaticSite")
 */
func (kb *KnowledgeBase) RenameProjectRow(old, new string) error {
	new, err := CleanName("project", new)
	if err != nil {
		return err
	}
	id, description, err := kb.resolveProjectRename(old, new)
	if err != nil {
		return err
	}
	return kb.renameProjectRow(id, new, description)
}

func (kb *KnowledgeBase) resolveProjectRename(old, new string) (int64, string, error) {
	var id int64
	var description string
	err := kb.db.QueryRow(`SELECT id, description FROM projects WHERE name = ?`, old).Scan(&id, &description)
	if err == sql.ErrNoRows {
		return 0, "", notFoundf("knowledge: project %q not found", old)
	}
	if err != nil {
		return 0, "", fmt.Errorf("knowledge: rename project: %w", err)
	}
	var taken int
	if err := kb.db.QueryRow(`SELECT COUNT(*) FROM projects WHERE name = ?`, new).Scan(&taken); err != nil {
		return 0, "", fmt.Errorf("knowledge: rename project: %w", err)
	}
	if taken > 0 {
		return 0, "", conflictf("knowledge: project %q already exists", new)
	}
	return id, description, nil
}

func (kb *KnowledgeBase) renameProjectRow(id int64, new, description string) error {
	if _, err := kb.db.Exec(`UPDATE projects SET name = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`, new, id); err != nil {
		return fmt.Errorf("knowledge: rename project: %w", err)
	}
	kb.refreshProjectFTS(id, new, description)
	return nil
}

/** Projects returns all projects in alphabetical order of name, ignoring case.
 *
 * Returns:
 *   []Project — slice of all project rows; empty (not nil) if none exist.
 *   error     — on database failure.
 *
 * Example:
 *   projects, err := kb.Projects()
 *   for _, p := range projects {
 *       fmt.Println(p.Name, p.Status)
 *   }
 */
func (kb *KnowledgeBase) Projects() ([]Project, error) {
	rows, err := kb.db.Query(
		`SELECT id, name, description, status, created_at FROM projects ORDER BY name COLLATE NOCASE, name`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Project
	for rows.Next() {
		var p Project
		var ts string
		if err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.Status, &ts); err != nil {
			return nil, err
		}
		p.CreatedAt = parseTimestamp(ts)
		out = append(out, p)
	}
	if out == nil {
		out = []Project{}
	}
	return out, rows.Err()
}

// ─── Observations ────────────────────────────────────────────────────────────

// ValidObservationKinds lists the accepted values for Observation.Kind.
var ValidObservationKinds = []string{"note", "finding", "decision", "question", "hypothesis"}

/** AddObservation inserts a new observation for a project and returns its ID.
 * It is equivalent to calling AddObservationWithSource with sourceDOI = "".
 *
 * Parameters:
 *   projectID (int64)  — ID of the owning project.
 *   kind      (string) — one of: note, finding, decision, question, hypothesis.
 *   body      (string) — the observation text.
 *
 * Returns:
 *   int64 — ID of the new observation.
 *   error — if kind is invalid, body is blank, or the insert fails.
 *
 * Example:
 *   id, err := kb.AddObservation(1, "finding", "WAL mode doubles write throughput")
 */
func (kb *KnowledgeBase) AddObservation(projectID int64, kind, body string) (int64, error) {
	return kb.AddObservationWithSource(projectID, kind, body, "")
}

/** AddObservationWithSource inserts a new observation for a project,
 * recording the normalized DOI of the paper it was extracted from, and
 * returns its ID.
 *
 * Parameters:
 *   projectID (int64)  — ID of the owning project.
 *   kind      (string) — one of: note, finding, decision, question, hypothesis.
 *   body      (string) — the observation text.
 *   sourceDOI (string) — normalized DOI of the source paper, or "" if none.
 *
 * Returns:
 *   int64 — ID of the new observation.
 *   error — if kind is invalid, body is blank, or the insert fails.
 *
 * Example:
 *   id, err := kb.AddObservationWithSource(1, "finding",
 *       "This paper found X", "https://doi.org/10.1234/abcd.5678")
 */
func (kb *KnowledgeBase) AddObservationWithSource(projectID int64, kind, body, sourceDOI string) (int64, error) {
	return kb.insertObservation(projectID, kind, body, sourceDOI, "reviewed", "", nil)
}

// insertObservation is the one writer of the observations table. A reviewed
// row is indexed in kb_fts; a drafted one is not, and stays out of it until
// PromoteObservation (DR-0090).
func (kb *KnowledgeBase) insertObservation(projectID int64, kind, body, sourceDOI, status, by string, confidence *float64) (int64, error) {
	if !IsValidKind(kind) {
		return 0, invalidf("knowledge: invalid kind %q; must be one of: %s",
			kind, strings.Join(ValidObservationKinds, ", "))
	}
	// Only a blank body is refused; a real one is stored exactly as given.
	if strings.TrimSpace(body) == "" {
		return 0, invalidf("knowledge: observation body must not be empty")
	}
	// A DOI is a citation: it is found or made as a source and linked
	// (DR-0081 item 5), and observations.source_doi is no longer written. The
	// source is resolved first so a malformed DOI writes nothing.
	var sourceID int64
	if doi := normalizeDOI(sourceDOI); doi != "" {
		var err error
		if sourceID, err = kb.AddSource(Source{Title: doi, IdentifierType: "doi", IdentifierValue: doi}); err != nil {
			return 0, err
		}
	}
	u, err := uuid.NewV7()
	if err != nil {
		return 0, fmt.Errorf("knowledge: generate uuid: %w", err)
	}
	host, _ := os.Hostname()
	res, err := kb.db.Exec(
		`INSERT INTO observations (project_id, kind, body, uuid, origin_host, status, generated_by, confidence)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		projectID, kind, body, u.String(), host, status, by, confidence,
	)
	if err != nil {
		return 0, fmt.Errorf("knowledge: add observation: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	if sourceID != 0 {
		if err := kb.LinkObservationSource(id, sourceID, "cited"); err != nil {
			return 0, err
		}
	}
	if status == "reviewed" && kb.ftsAvailable {
		_, _ = kb.db.Exec(
			`INSERT INTO kb_fts(body, kind, label, descr, source_type, source_id, project_id)
			 VALUES (?, ?, '', '', 'observation', ?, ?)`,
			body, kind, id, projectID)
	}
	return id, nil
}

/** Observations returns all observations for a project, newest first.
 *
 * Parameters:
 *   projectID (int64) — ID of the project to query.
 *
 * Returns:
 *   []Observation — slice of matching rows; empty (not nil) if none exist.
 *   error         — on database failure.
 *
 * Example:
 *   obs, err := kb.Observations(1)
 *   for _, o := range obs {
 *       fmt.Printf("[%s] %s\n", o.Kind, o.Body)
 *   }
 */
func (kb *KnowledgeBase) Observations(projectID int64) ([]Observation, error) {
	rows, err := kb.db.Query(
		`SELECT id, project_id, kind, body, source_doi, created_at
		 FROM   observations
		 WHERE  project_id = ? AND status = 'reviewed'
		 ORDER  BY created_at DESC`,
		projectID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Observation
	for rows.Next() {
		var o Observation
		var ts string
		if err := rows.Scan(&o.ID, &o.ProjectID, &o.Kind, &o.Body, &o.SourceDOI, &ts); err != nil {
			return nil, err
		}
		o.CreatedAt = parseTimestamp(ts)
		out = append(out, o)
	}
	if out == nil {
		out = []Observation{}
	}
	return out, rows.Err()
}

/** ObservationByID returns a single observation by its id.
 *
 * Parameters:
 *   id (int64) — the observation's id.
 *
 * Returns:
 *   *Observation — the matching observation.
 *   error        — sql.ErrNoRows if no observation has that id, or on
 *                  database failure.
 *
 * Example:
 *   o, err := kb.ObservationByID(42)
 *   if err != nil {
 *       // not found or DB error
 *   }
 */
func (kb *KnowledgeBase) ObservationByID(id int64) (*Observation, error) {
	var o Observation
	var ts string
	var conf sql.NullFloat64
	err := kb.db.QueryRow(
		`SELECT id, project_id, kind, body, source_doi, created_at, status, generated_by, confidence
		 FROM   observations
		 WHERE  id = ?`,
		id,
	).Scan(&o.ID, &o.ProjectID, &o.Kind, &o.Body, &o.SourceDOI, &ts, &o.Status, &o.GeneratedBy, &conf)
	if err != nil {
		return nil, err
	}
	if conf.Valid {
		v := conf.Float64
		o.Confidence = &v
	}
	o.CreatedAt = parseTimestamp(ts)
	return &o, nil
}

// RelatedObservation is one relation touching an observation, described from
// that observation's point of view — mirrors RelatedRecord (records.go).
type RelatedObservation struct {
	ObservationID int64
	Relationship  string
}

/** AddObservationRelation stores one directed edge between two observations.
 * Adding the same edge twice is a no-op. Mirrors AddRecordRelation exactly,
 * one level down — see DR-0023: an observation is corrected by superseding
 * it with a new one, never by mutating its body, so the old row stays
 * exactly as originally recorded and the correction is just this edge plus
 * the new row's own timestamp.
 *
 * Parameters:
 *   fromID       (int64)  — the newer, correcting observation's primary key.
 *   toID         (int64)  — the older, corrected observation's primary key.
 *   relationship (string) — "supersedes"; the only relationship observations
 *                           carry today.
 *
 * Returns:
 *   error — when either observation is missing, or on database failure.
 *
 * Example:
 *   err := kb.AddObservationRelation(newerID, olderID, "supersedes")
 */
func (kb *KnowledgeBase) AddObservationRelation(fromID, toID int64, relationship string) error {
	for _, id := range []int64{fromID, toID} {
		var n int
		if err := kb.db.QueryRow(
			`SELECT COUNT(*) FROM observations WHERE id = ?`, id,
		).Scan(&n); err != nil {
			return err
		}
		if n == 0 {
			return notFoundf("knowledge: no observation with id %d", id)
		}
	}
	_, err := kb.db.Exec(
		`INSERT OR IGNORE INTO observation_relations (from_id, to_id, relationship)
		 VALUES (?, ?, ?)`,
		fromID, toID, relationship,
	)
	return err
}

/** ObservationRelationsFor returns every relation touching an observation,
 * described from that observation's point of view. Mirrors RelationsFor
 * (records.go): an edge where it is the source is reported as stored; an
 * edge where it is the target is inverted, so "supersedes" becomes
 * "superseded_by".
 *
 * Parameters:
 *   id (int64) — the observations table primary key.
 *
 * Returns:
 *   []RelatedObservation — matching relations; empty when the observation has none.
 *   error                — on database failure.
 *
 * Example:
 *   rels, err := kb.ObservationRelationsFor(id)
 *   for _, rel := range rels {
 *       fmt.Printf("%s %d\n", rel.Relationship, rel.ObservationID)
 *   }
 */
func (kb *KnowledgeBase) ObservationRelationsFor(id int64) ([]RelatedObservation, error) {
	rows, err := kb.db.Query(
		`SELECT other, rel FROM (
		     SELECT to_id AS other, relationship AS rel
		     FROM observation_relations WHERE from_id = ?
		     UNION ALL
		     SELECT from_id AS other,
		            CASE relationship WHEN 'supersedes' THEN 'superseded_by'
		                              ELSE relationship END AS rel
		     FROM observation_relations WHERE to_id = ?
		 ) ORDER BY other, rel`,
		id, id,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []RelatedObservation
	for rows.Next() {
		var rel RelatedObservation
		if err := rows.Scan(&rel.ObservationID, &rel.Relationship); err != nil {
			return nil, err
		}
		out = append(out, rel)
	}
	return out, rows.Err()
}

// ─── Concepts ────────────────────────────────────────────────────────────────

/** AddConcept inserts a new concept or, if a concept with the same name exists,
 * updates it and returns its existing ID. It is equivalent to calling
 * AddConceptWithIdentifier with identifierType = identifierValue = "", which
 * leaves any identifier already recorded for an existing concept untouched.
 *
 * Since names are unique, this doubles as the correction path for a concept's
 * description — there is no SetConceptDescription, unlike SetProjectDescription
 * on projects. An empty description preserves the stored one; see
 * AddConceptWithIdentifier.
 *
 * Parameters:
 *   name        (string) — unique concept name.
 *   description (string) — human-readable explanation of the concept; "" preserves
 *                          the stored description on an existing concept.
 *
 * Returns:
 *   int64 — ID of the inserted or existing concept.
 *   error — if name is blank, or on database failure.
 *
 * Example:
 *   id, err := kb.AddConcept("WAL mode", "SQLite write-ahead logging for concurrency")
 */
func (kb *KnowledgeBase) AddConcept(name, description string) (int64, error) {
	return kb.AddConceptWithIdentifier(name, description, "", "")
}

/** AddConceptWithIdentifier inserts a new concept, or updates an existing
 * concept with the same name, optionally recording a scholarly identifier
 * (e.g. a paper's DOI, a person's ORCID, an institution's ROR) that the
 * concept represents.
 *
 * On an update, an empty description, identifierType or identifierValue
 * preserves the stored value rather than clearing it. That matters most for
 * the description: calling this with a name alone is a legitimate way to
 * assert a concept exists, and clearing its description on the way would be
 * silent data loss. Pass a non-empty description to correct one.
 *
 * Parameters:
 *   name            (string) — unique concept name.
 *   description     (string) — human-readable explanation of the concept, or "" to
 *                              preserve the stored one.
 *   identifierType  (string) — one of the IdentifierType values (e.g. "doi", "orcid"), or "".
 *   identifierValue (string) — normalized (extended) identifier value, or "".
 *
 * Returns:
 *   int64 — ID of the inserted or existing concept.
 *   error — if name is blank, or on database failure.
 *
 * Example:
 *   id, err := kb.AddConceptWithIdentifier("Jane Doe", "paper author",
 *       string(IdentifierORCID), "0000-0003-0900-6903")
 */
func (kb *KnowledgeBase) AddConceptWithIdentifier(name, description, identifierType, identifierValue string) (int64, error) {
	name, err := CleanName("concept", name)
	if err != nil {
		return 0, err
	}
	u, err := uuid.NewV7()
	if err != nil {
		return 0, fmt.Errorf("knowledge: generate uuid: %w", err)
	}
	host, _ := os.Hostname()
	// The description is guarded the same way the identifier columns are: an
	// omitted one preserves what is stored rather than clearing it. Without the
	// guard, `kb concept add NAME` — a legitimate way to check for or re-assert
	// a concept — silently wiped the description of an existing row. RETURNING
	// then reports the description that actually landed, which is what kb_fts
	// has to be indexed on; the pre-conflict argument may not be it.
	var id int64
	var stored string
	err = kb.db.QueryRow(
		`INSERT INTO concepts (name, description, identifier_type, identifier_value, uuid, origin_host, updated_at) VALUES (?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP)
		 ON CONFLICT(name) DO UPDATE SET
		     description = CASE WHEN excluded.description = '' THEN concepts.description ELSE excluded.description END,
		     identifier_type = CASE WHEN excluded.identifier_type = '' THEN concepts.identifier_type ELSE excluded.identifier_type END,
		     identifier_value = CASE WHEN excluded.identifier_value = '' THEN concepts.identifier_value ELSE excluded.identifier_value END,
		     updated_at = CURRENT_TIMESTAMP
		 RETURNING id, description`,
		name, description, identifierType, identifierValue, u.String(), host,
	).Scan(&id, &stored)
	if err != nil {
		return 0, fmt.Errorf("knowledge: add concept: %w", err)
	}
	kb.refreshConceptFTS(id, name, stored)
	return id, nil
}

// refreshConceptFTS replaces the concept's kb_fts row so search reflects its
// current name and description. Delete-then-insert by source_id, mirroring
// refreshProjectFTS exactly, for the same reason: kb_fts is a contentless
// FTS5 table with no unique key to upsert against, and deleting by name
// rather than by the stable id would leave a stale row behind on rename.
// Factored out of AddConceptWithIdentifier's own inline version so
// RenameConcept (DR-0024) can reuse it.
func (kb *KnowledgeBase) refreshConceptFTS(id int64, name, description string) {
	if !kb.ftsAvailable {
		return
	}
	_, _ = kb.db.Exec(
		`DELETE FROM kb_fts WHERE source_type = 'concept' AND source_id = ?`, id)
	_, _ = kb.db.Exec(
		`INSERT INTO kb_fts(body, kind, label, descr, source_type, source_id, project_id)
		 VALUES (?, 'concept', ?, ?, 'concept', ?, 0)`,
		name+" "+description, name, description, id)
}

/** RenameConcept changes a concept's name, refreshing its kb_fts row via
 * refreshConceptFTS. Unlike RenameProject, nothing refuses this: every
 * reference to a concept (record_concepts, observation_concepts,
 * project_concepts, document_section_concepts) is a foreign key to
 * concepts.id, never a name matched from an external file, so a concept has
 * no corpus to desync — see DR-0024.
 *
 * Parameters:
 *   old (string) — the concept's current name.
 *   new (string) — the replacement name.
 *
 * Returns:
 *   error — if old does not exist, new is blank or already names another concept, or on
 *           database failure.
 *
 * Example:
 *   err := kb.RenameConcept("wal-mdoe", "wal-mode")
 */
func (kb *KnowledgeBase) RenameConcept(old, new string) error {
	new, err := CleanName("concept", new)
	if err != nil {
		return err
	}
	var id int64
	var description string
	err = kb.db.QueryRow(`SELECT id, description FROM concepts WHERE name = ?`, old).Scan(&id, &description)
	if err == sql.ErrNoRows {
		return notFoundf("knowledge: concept %q not found", old)
	}
	if err != nil {
		return fmt.Errorf("knowledge: rename concept: %w", err)
	}
	var taken int
	if err := kb.db.QueryRow(`SELECT COUNT(*) FROM concepts WHERE name = ?`, new).Scan(&taken); err != nil {
		return fmt.Errorf("knowledge: rename concept: %w", err)
	}
	if taken > 0 {
		return conflictf("knowledge: concept %q already exists", new)
	}
	if _, err := kb.db.Exec(`UPDATE concepts SET name = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`, new, id); err != nil {
		return fmt.Errorf("knowledge: rename concept: %w", err)
	}
	kb.refreshConceptFTS(id, new, description)
	return nil
}

/** Concepts returns all concepts ordered by name.
 *
 * Returns:
 *   []Concept — all concept rows; empty (not nil) if none exist.
 *   error     — on database failure.
 *
 * Example:
 *   concepts, err := kb.Concepts()
 *   for _, c := range concepts {
 *       fmt.Println(c.Name)
 *   }
 */
func (kb *KnowledgeBase) Concepts() ([]Concept, error) {
	rows, err := kb.db.Query(`SELECT id, name, description, identifier_type, identifier_value, kind FROM concepts ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Concept
	for rows.Next() {
		var c Concept
		if err := rows.Scan(&c.ID, &c.Name, &c.Description, &c.IdentifierType, &c.IdentifierValue, &c.Kind); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	if out == nil {
		out = []Concept{}
	}
	return out, rows.Err()
}

// ─── Link helpers ─────────────────────────────────────────────────────────────

/** LinkObservationConcept associates an observation with a concept. Duplicate
 * links are silently ignored.
 *
 * Parameters:
 *   observationID (int64) — ID of the observation.
 *   conceptID     (int64) — ID of the concept.
 *
 * Returns:
 *   error — ErrNotFound for an observation or concept that does not exist, or on database failure.
 *
 * Example:
 *   err := kb.LinkObservationConcept(obsID, conceptID)
 */
func (kb *KnowledgeBase) LinkObservationConcept(observationID, conceptID int64) error {
	if err := kb.requireRow("observations", observationID, "observation"); err != nil {
		return err
	}
	if err := kb.requireRow("concepts", conceptID, "concept"); err != nil {
		return err
	}
	_, err := kb.db.Exec(
		`INSERT OR IGNORE INTO observation_concepts (observation_id, concept_id) VALUES (?, ?)`,
		observationID, conceptID,
	)
	return err
}

// requireRow returns an ErrNotFound error unless table has a row with the given
// id. table is always a literal from this package, never caller input. It exists
// so a link to an id that is not there says so, instead of failing with the
// database's raw foreign-key error.
func (kb *KnowledgeBase) requireRow(table string, id int64, what string) error {
	var n int
	if err := kb.db.QueryRow(`SELECT COUNT(*) FROM `+table+` WHERE id = ?`, id).Scan(&n); err != nil {
		return err
	}
	if n == 0 {
		return notFoundf("knowledge: no %s with id %d", what, id)
	}
	return nil
}

/** LinkProjectConcept associates a project with a concept. Duplicate links are
 * silently ignored.
 *
 * Parameters:
 *   projectID (int64) — ID of the project.
 *   conceptID (int64) — ID of the concept.
 *
 * Returns:
 *   error — ErrNotFound for a project or concept that does not exist, or on database failure.
 *
 * Example:
 *   err := kb.LinkProjectConcept(projectID, conceptID)
 */
func (kb *KnowledgeBase) LinkProjectConcept(projectID, conceptID int64) error {
	if err := kb.requireRow("projects", projectID, "project"); err != nil {
		return err
	}
	if err := kb.requireRow("concepts", conceptID, "concept"); err != nil {
		return err
	}
	_, err := kb.db.Exec(
		`INSERT OR IGNORE INTO project_concepts (project_id, concept_id) VALUES (?, ?)`,
		projectID, conceptID,
	)
	return err
}

/** LinkRecordConcept associates a record with a concept. Duplicate links are
 * silently ignored.
 *
 * Parameters:
 *   recordID  (int64) — internal database id of the record (Record.ID, not RecordID).
 *   conceptID (int64) — ID of the concept.
 *
 * Returns:
 *   error — on database failure.
 *
 * Example:
 *   err := kb.LinkRecordConcept(recordID, conceptID)
 */
func (kb *KnowledgeBase) LinkRecordConcept(recordID, conceptID int64) error {
	_, err := kb.db.Exec(
		`INSERT OR IGNORE INTO record_concepts (record_id, concept_id) VALUES (?, ?)`,
		recordID, conceptID,
	)
	return err
}

/** ClearRecordConcepts deletes every concept link a record carries, without
 * deleting the concepts themselves — another record or observation may still
 * reference one. Ingest calls this before re-linking a record's current
 * wikilinks and tags on every run, so a tag dropped from a file is actually
 * dropped from the database: without it, record_concepts only ever grew,
 * exactly as record_relations did before ClearRecordRelationsFrom.
 *
 * Parameters:
 *   recordID (int64) — internal database id of the record (Record.ID, not RecordID).
 *
 * Returns:
 *   error — on database failure.
 *
 * Example:
 *   err := kb.ClearRecordConcepts(recordID)
 */
func (kb *KnowledgeBase) ClearRecordConcepts(recordID int64) error {
	_, err := kb.db.Exec(`DELETE FROM record_concepts WHERE record_id = ?`, recordID)
	return err
}

/** ResolveConceptName finds an existing concept whose name matches name
 * case-insensitively, or creates one with name exactly as given when none
 * exists. Intended for concept names extracted from free text (inline
 * [[wikilink]] tags, frontmatter Tags lists), where capitalization is often
 * an artifact of sentence position rather than a deliberate distinction —
 * unlike AddConcept/kb concept add, which stays exact-match since a human
 * typing a concept name at the CLI is a deliberate act. The casing of
 * whichever mention is resolved first becomes canonical for every later
 * case-variant.
 *
 * Parameters:
 *   name (string) — concept name as encountered in text.
 *
 * Returns:
 *   int64 — ID of the matching or newly created concept.
 *   error — if name is blank, or on database failure.
 *
 * Example:
 *   id, err := kb.ResolveConceptName("computer")
 */
func (kb *KnowledgeBase) ResolveConceptName(name string) (int64, error) {
	name, err := CleanName("concept", name)
	if err != nil {
		return 0, err
	}
	var id int64
	err = kb.db.QueryRow(
		`SELECT id FROM concepts WHERE name = ?1 COLLATE NOCASE LIMIT 1`, name,
	).Scan(&id)
	if err == nil {
		return id, nil
	}
	if err != sql.ErrNoRows {
		return 0, fmt.Errorf("knowledge: resolve concept name: %w", err)
	}
	return kb.AddConcept(name, "")
}

/** RecordConcepts returns all concepts linked to the given record id, ordered
 * by concept id.
 *
 * Parameters:
 *   recordID (int64) — internal database id of the record (Record.ID, not RecordID).
 *
 * Returns:
 *   []Concept — linked concepts; nil when none.
 *   error     — on database failure.
 *
 * Example:
 *   concepts, err := kb.RecordConcepts(recID)
 */
func (kb *KnowledgeBase) RecordConcepts(recordID int64) ([]Concept, error) {
	rows, err := kb.db.Query(
		`SELECT c.id, c.name, c.description, c.identifier_type, c.identifier_value, c.kind
		 FROM concepts c
		 JOIN record_concepts rc ON rc.concept_id = c.id
		 WHERE rc.record_id = ?
		 ORDER BY c.id`,
		recordID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Concept
	for rows.Next() {
		var c Concept
		if err := rows.Scan(&c.ID, &c.Name, &c.Description, &c.IdentifierType, &c.IdentifierValue, &c.Kind); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

/** ObservationConcepts returns the concepts linked to one observation, in id
 * order. An observation with no links, or one that does not exist, gives an
 * empty list.
 *
 * Parameters:
 *   observationID (int64) — the observation's id.
 *
 * Returns:
 *   []Concept — the linked concepts.
 *   error     — on database failure.
 *
 * Example:
 *   cs, err := kb.ObservationConcepts(7)
 */
func (kb *KnowledgeBase) ObservationConcepts(observationID int64) ([]Concept, error) {
	rows, err := kb.db.Query(
		`SELECT c.id, c.name, c.description, c.identifier_type, c.identifier_value, c.kind
		 FROM concepts c
		 JOIN observation_concepts oc ON oc.concept_id = c.id
		 WHERE oc.observation_id = ?
		 ORDER BY c.id`,
		observationID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Concept
	for rows.Next() {
		var c Concept
		if err := rows.Scan(&c.ID, &c.Name, &c.Description, &c.IdentifierType, &c.IdentifierValue, &c.Kind); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// ─── Summary ──────────────────────────────────────────────────────────────────

/** Summary returns a human-readable text summary of all projects and their
 * recent observations, suitable for printing in the Harvey REPL.
 *
 * Returns:
 *   string — formatted multi-line summary.
 *   error  — on database failure.
 *
 * Example:
 *   s, err := kb.Summary()
 *   fmt.Print(s)
 */
func (kb *KnowledgeBase) Summary() (string, error) {
	rows, err := kb.db.Query(
		`SELECT id, name, status, description, COALESCE(concepts,'') FROM project_summary ORDER BY id`,
	)
	if err != nil {
		return "", err
	}

	// Drain all project rows before closing — a second Query inside
	// recentObservations would deadlock with MaxOpenConns(1) if rows is
	// still open.
	type projectRow struct {
		id       int64
		name     string
		status   string
		desc     string
		concepts string
	}
	var projects []projectRow
	for rows.Next() {
		var p projectRow
		if err := rows.Scan(&p.id, &p.name, &p.status, &p.desc, &p.concepts); err != nil {
			rows.Close()
			return "", err
		}
		projects = append(projects, p)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return "", err
	}
	rows.Close()

	var b strings.Builder
	for _, p := range projects {
		fmt.Fprintf(&b, "  [%d] %s  (%s)\n", p.id, p.name, p.status)
		if p.desc != "" {
			fmt.Fprintf(&b, "      %s\n", p.desc)
		}
		if p.concepts != "" {
			fmt.Fprintf(&b, "      concepts: %s\n", p.concepts)
		}
		obs, err := kb.recentObservations(p.id, 3)
		if err != nil {
			return "", err
		}
		for _, o := range obs {
			fmt.Fprintf(&b, "      [%s] %s\n", o.Kind, o.Body)
		}
		fmt.Fprintln(&b)
	}
	if b.Len() == 0 {
		b.WriteString("  (no projects — use /kb project add <name> to create one)\n")
	}
	return b.String(), nil
}

// recentObservations returns the n most recent observations for a project.
func (kb *KnowledgeBase) recentObservations(projectID int64, n int) ([]Observation, error) {
	rows, err := kb.db.Query(
		`SELECT id, project_id, kind, body, source_doi, created_at
		 FROM   observations
		 WHERE  project_id = ? AND status = 'reviewed'
		 ORDER  BY created_at DESC
		 LIMIT  ?`,
		projectID, n,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Observation
	for rows.Next() {
		var o Observation
		var ts string
		if err := rows.Scan(&o.ID, &o.ProjectID, &o.Kind, &o.Body, &o.SourceDOI, &ts); err != nil {
			return nil, err
		}
		o.CreatedAt = parseTimestamp(ts)
		out = append(out, o)
	}
	return out, rows.Err()
}

// parseTimestamp parses a created_at value read back from a DATETIME
// column. The glebarez/go-sqlite driver returns these as RFC3339
// ("2026-07-27T21:28:19Z"), not the "2006-01-02 15:04:05" layout the raw
// stored TEXT value uses (visible via the sqlite3 CLI) -- RFC3339 is
// tried first since it's what every read through this driver actually
// produces; the space-separated layout is a fallback for robustness, not
// something normally hit. Errors are not surfaced: a bad timestamp isn't
// worth failing an otherwise-successful read over, matching this
// package's existing behavior of silently zero-valuing CreatedAt on
// parse failure -- callers that need to know should check IsZero().
func parseTimestamp(ts string) time.Time {
	if t, err := time.Parse(time.RFC3339, ts); err == nil {
		return t
	}
	t, _ := time.Parse("2006-01-02 15:04:05", ts)
	return t
}

/** IsValidKind reports whether kind is one of ValidObservationKinds.
 *
 * Parameters:
 *   kind (string) — the observation kind to check.
 *
 * Returns:
 *   bool — true if kind is a recognized observation kind.
 *
 * Example:
 *   if !knowledge.IsValidKind(kind) {
 *       kind = "note"
 *   }
 */
func IsValidKind(kind string) bool {
	for _, v := range ValidObservationKinds {
		if v == kind {
			return true
		}
	}
	return false
}

// ─── FTS5 helpers ─────────────────────────────────────────────────────────────

// sourceFTSSelect is the row a source contributes to kb_fts (DR-0080 item 2):
// its title, authors, publisher and identifier are the searchable text, the
// label is the title, and the description is the identifier or the publisher.
// A source belongs to no one project, so its project id is 0. Retraction is not
// text and is not indexed; a hit reports it from the sources table instead.
const sourceFTSSelect = `
	SELECT title || char(10) || authors || char(10) || publisher || char(10) || identifier_value,
	       'source', title,
	       CASE WHEN identifier_value != '' THEN identifier_type || ':' || identifier_value ELSE publisher END,
	       'source', id, 0
	FROM sources`

// documentFTSSelect is the one row a document contributes to kb_fts whatever
// its review state (DR-0091 item 4 as corrected by DR-0092): the title, the
// front-matter description and the section headings in document order. All of
// it is the author's own text; a drafted summary and a raw section body are
// never part of it (design decision 8, DR-0070). source_id is the document's
// id, not a section's.
const documentFTSSelect = `
	SELECT d.title || char(10) || d.description || char(10) ||
	       IFNULL((SELECT group_concat(heading, char(10)) FROM
	                 (SELECT heading FROM document_sections
	                   WHERE document_id = d.id AND level = 'section' AND heading != ''
	                   ORDER BY seq, id)), ''),
	       'document', d.title, d.description, 'document', d.id, IFNULL(d.project_id, 0)
	FROM documents d`

// indexDocumentFTS (re)writes one document's entry in kb_fts, the same
// delete-then-insert shape every other writer uses. Ingest calls it once the
// document's sections are in place.
func (kb *KnowledgeBase) indexDocumentFTS(documentID int64) {
	if !kb.ftsAvailable {
		return
	}
	_, _ = kb.db.Exec(`DELETE FROM kb_fts WHERE source_type = 'document' AND source_id = ?`, documentID)
	_, _ = kb.db.Exec(`INSERT INTO kb_fts(body, kind, label, descr, source_type, source_id, project_id)`+
		documentFTSSelect+` WHERE d.id = ?`, documentID)
}

// rebuildDocumentFTS writes every document's entry afresh. Import and the
// open-time backfill use it: a merge, an import or a database made before the
// entry existed holds documents the index knows nothing of. It is idempotent.
func (kb *KnowledgeBase) rebuildDocumentFTS() {
	if !kb.ftsAvailable {
		return
	}
	_, _ = kb.db.Exec(`DELETE FROM kb_fts WHERE source_type = 'document'`)
	_, _ = kb.db.Exec(`INSERT INTO kb_fts(body, kind, label, descr, source_type, source_id, project_id)` + documentFTSSelect)
}

// backfillDocumentFTS builds the entries when the index holds fewer of them
// than there are documents, as backfillDocumentSummaryFTS does for summaries.
func (kb *KnowledgeBase) backfillDocumentFTS() {
	var nDocs, nIndexed int
	if kb.db.QueryRow(`SELECT COUNT(*) FROM documents`).Scan(&nDocs) != nil || nDocs == 0 {
		return
	}
	if kb.db.QueryRow(`SELECT COUNT(*) FROM kb_fts WHERE source_type = 'document'`).Scan(&nIndexed) != nil || nIndexed >= nDocs {
		return
	}
	kb.rebuildDocumentFTS()
}

// documentSummaryFTSSelect is the row a reviewed document summary contributes to
// kb_fts, the same shape indexDocumentSummaryFTS writes when a summary is
// promoted. A raw section body is never indexed (design decision 8).
const documentSummaryFTSSelect = `
	SELECT s.summary_body, s.level,
	       CASE WHEN s.heading != '' THEN d.title || ' — ' || s.heading ELSE d.title END,
	       s.heading, 'document_summary', s.id, IFNULL(d.project_id, 0)
	FROM document_sections s JOIN documents d ON d.id = s.document_id
	WHERE s.summary_status = 'reviewed'`

// backfillDocumentSummaryFTS indexes every reviewed summary when the index holds
// fewer summary rows than there are reviewed summaries: a database made by a
// merge, whose rebuild did not index them, or one that kb_fts lost rows of. It
// is idempotent, as backfillSourceFTS is.
func (kb *KnowledgeBase) backfillDocumentSummaryFTS() {
	var nReviewed, nIndexed int
	if kb.db.QueryRow(`SELECT COUNT(*) FROM document_sections WHERE summary_status = 'reviewed'`).Scan(&nReviewed) != nil || nReviewed == 0 {
		return
	}
	if kb.db.QueryRow(`SELECT COUNT(*) FROM kb_fts WHERE source_type = 'document_summary'`).Scan(&nIndexed) != nil || nIndexed >= nReviewed {
		return
	}
	_, _ = kb.db.Exec(`DELETE FROM kb_fts WHERE source_type = 'document_summary'`)
	_, _ = kb.db.Exec(`INSERT INTO kb_fts(body, kind, label, descr, source_type, source_id, project_id)` + documentSummaryFTSSelect)
}

// indexSourceFTS (re)writes one source's row in kb_fts.
func (kb *KnowledgeBase) indexSourceFTS(id int64) {
	if !kb.ftsAvailable {
		return
	}
	_, _ = kb.db.Exec(`DELETE FROM kb_fts WHERE source_type = 'source' AND source_id = ?`, id)
	_, _ = kb.db.Exec(`INSERT INTO kb_fts(body, kind, label, descr, source_type, source_id, project_id)`+
		sourceFTSSelect+` WHERE id = ?`, id)
}

// backfillSourceFTS indexes every source when the index holds fewer source rows
// than the table holds sources: a database made before sources were searchable,
// or one that kb_fts lost rows of. The rows are written afresh, so it is
// idempotent.
func (kb *KnowledgeBase) backfillSourceFTS() {
	var nSources, nIndexed int
	if kb.db.QueryRow(`SELECT COUNT(*) FROM sources`).Scan(&nSources) != nil || nSources == 0 {
		return
	}
	if kb.db.QueryRow(`SELECT COUNT(*) FROM kb_fts WHERE source_type = 'source'`).Scan(&nIndexed) != nil || nIndexed >= nSources {
		return
	}
	_, _ = kb.db.Exec(`DELETE FROM kb_fts WHERE source_type = 'source'`)
	_, _ = kb.db.Exec(`INSERT INTO kb_fts(body, kind, label, descr, source_type, source_id, project_id)` + sourceFTSSelect)
}

// rebuildFTSIfNeeded populates kb_fts from the source tables when the FTS
// index is empty but the source tables contain data. This handles databases
// created before FTS5 support was added.
func (kb *KnowledgeBase) rebuildFTSIfNeeded() error {
	var ftsCount int
	if err := kb.db.QueryRow(`SELECT COUNT(*) FROM kb_fts`).Scan(&ftsCount); err != nil {
		return err
	}
	if ftsCount > 0 {
		return nil
	}
	var total int
	kb.db.QueryRow(`SELECT COUNT(*) FROM observations`).Scan(&total)
	kb.db.QueryRow(`SELECT COUNT(*) + ? FROM projects`, total).Scan(&total)
	kb.db.QueryRow(`SELECT COUNT(*) + ? FROM concepts`, total).Scan(&total)
	// records counts towards the total as well as being indexed below, so a
	// database holding only records still triggers the rebuild. A merged
	// knowledge base can be exactly that.
	kb.db.QueryRow(`SELECT COUNT(*) + ? FROM records`, total).Scan(&total)
	kb.db.QueryRow(`SELECT COUNT(*) + ? FROM sources`, total).Scan(&total)
	kb.db.QueryRow(`SELECT COUNT(*) + ? FROM document_sections WHERE summary_status = 'reviewed'`, total).Scan(&total)
	kb.db.QueryRow(`SELECT COUNT(*) + ? FROM documents`, total).Scan(&total)
	if total == 0 {
		return nil
	}
	if _, err := kb.db.Exec(`
		INSERT INTO kb_fts(body, kind, label, descr, source_type, source_id, project_id)
		SELECT body, kind, '', '', 'observation', id, project_id FROM observations WHERE status = 'reviewed'`); err != nil {
		return fmt.Errorf("fts rebuild observations: %w", err)
	}
	if _, err := kb.db.Exec(`
		INSERT INTO kb_fts(body, kind, label, descr, source_type, source_id, project_id)
		SELECT name || ' ' || description, 'project', name, description, 'project', id, id
		FROM projects`); err != nil {
		return fmt.Errorf("fts rebuild projects: %w", err)
	}
	if _, err := kb.db.Exec(`
		INSERT INTO kb_fts(body, kind, label, descr, source_type, source_id, project_id)
		SELECT name || ' ' || description, 'concept', name, description, 'concept', id, 0
		FROM concepts`); err != nil {
		return fmt.Errorf("fts rebuild concepts: %w", err)
	}
	// The column shape here must match indexRecordFTS exactly, or a record
	// found by merge would read differently from the same record found by
	// ingest. char(10) is the newline that separates title from body there.
	// A merge relies on this rebuild entirely: it writes rows straight into
	// the merged database and kb_fts has no triggers to notice (DR-0013).
	if _, err := kb.db.Exec(`
		INSERT INTO kb_fts(body, kind, label, descr, source_type, source_id, project_id)
		SELECT title || char(10) || body, kind, 'DR-' || record_id, title,
		       'record', id, IFNULL(project_id, 0)
		FROM records`); err != nil {
		return fmt.Errorf("fts rebuild records: %w", err)
	}
	// Sources are indexed too (DR-0080, amending DR-0013, which had left them
	// out as a gap unrelated to records): a merged database finds a source by
	// its title as it finds a record.
	if _, err := kb.db.Exec(`INSERT INTO kb_fts(body, kind, label, descr, source_type, source_id, project_id)` + sourceFTSSelect); err != nil {
		return fmt.Errorf("fts rebuild sources: %w", err)
	}
	// Reviewed document summaries too: a merge writes sections straight into the
	// merged database, and promotion is the only other thing that indexes them.
	if _, err := kb.db.Exec(`INSERT INTO kb_fts(body, kind, label, descr, source_type, source_id, project_id)` + documentSummaryFTSSelect); err != nil {
		return fmt.Errorf("fts rebuild document summaries: %w", err)
	}
	// And the title, description and headings entry of every document.
	if _, err := kb.db.Exec(`INSERT INTO kb_fts(body, kind, label, descr, source_type, source_id, project_id)` + documentFTSSelect); err != nil {
		return fmt.Errorf("fts rebuild documents: %w", err)
	}
	return nil
}

// ─── Search ───────────────────────────────────────────────────────────────────

/** KBSearchResult holds one row returned by Search.
 *
 * Fields:
 *   Kind       (string) — observation kind ("note", "finding", etc.), a record's
 *                        own kind ("decision", "correction"), or "project" / "concept".
 *   Label      (string) — project name for observations; "DR-NNNN" for records;
 *                        entity name for projects and concepts.
 *   Snippet    (string) — observation body; title for records; description for
 *                        projects and concepts.
 *   SourceType (string) — which table the hit came from: "observation",
 *                        "project", "concept", "record" or "document_summary".
 *                        Kind alone cannot say, since a record's kind is its
 *                        own vocabulary.
 *   SourceID   (int64)  — the row's id in its own table; 0 when unknown.
 *   ProjectID  (int64)  — the owning project's id; 0 for a concept or a workspace-tier record.
 *   Ref        (string) — a record's qualified reference, "harvey/DR-0004" or
 *                        "workspace/DR-0003"; "" for every other kind.
 *   Status     (string) — a record's status; "" for every other kind.
 *   Passage    (string) — the passage that matched, with the matched words
 *                        between « and »; "" for a concept or project, or when
 *                        only the label matched.
 *   Section    (string) — for a record, the bold label of the part the match is
 *                        in ("Decision"), or "title" when the title matched
 *                        and the body did not; "" otherwise.
 *
 * Example:
 *   results, _ := kb.Search("WAL mode")
 *   for _, r := range results {
 *       fmt.Printf("[%s] %s — %s\n", r.Kind, r.Label, r.Snippet)
 *   }
 */
type KBSearchResult struct {
	Kind       string
	Label      string
	Snippet    string
	SourceType string
	SourceID   int64  // the row's id in its own table, as the index stores it; 0 when unknown
	ProjectID  int64  // the owning project's id; 0 for a concept or a workspace-tier record
	Ref        string // a record's qualified reference ("harvey/DR-0004", "workspace/DR-0003"); "" for other kinds
	Status     string // a record's status; "" for other kinds
	Passage    string // the part of an observation, record or document summary that matched, the matched words between « and »; "" when only the label matched
	Section    string // for a record, the bold label ("Decision") of the part that matched, or "title"; for a text hit, its section heading; "" otherwise

	// Trust and UnreviewedExcerpt label verbatim file text that no person has
	// reviewed: set on a "text" hit, whose Snippet and Passage stay empty.
	Trust             string `json:",omitempty"`
	UnreviewedExcerpt string `json:",omitempty"`

	// HitProvenance is what supports the hit: the works its row cites, the file
	// it came from and whether any cited work is retracted (DR-0080).
	HitProvenance
}

/** Search performs a full-text search across observations, projects, and concepts
 * using the FTS5 index. Results are ranked by relevance (best match first).
 * Returns an error wrapping ErrFTSUnavailable when the FTS index is not present.
 *
 * The term uses standard FTS5 query syntax: multiple words are ANDed, phrases
 * can be quoted ("WAL mode"), and prefix search is supported (docker*). A term
 * that is not valid query syntax (a hyphenated name like map-reduce, a version
 * like v0.0.11, an unbalanced quote) is searched as a literal phrase instead of
 * failing.
 *
 * Parameters:
 *   term (string) — FTS5 query term.
 *
 * Returns:
 *   []KBSearchResult — ranked results; nil if none found.
 *   error            — on query failure or when FTS is unavailable.
 *
 * Example:
 *   results, err := kb.Search("docker")
 *   for _, r := range results {
 *       fmt.Printf("[%-10s] %s — %s\n", r.Kind, r.Label, r.Snippet)
 *   }
 */
func (kb *KnowledgeBase) Search(term string) ([]KBSearchResult, error) {
	if !kb.ftsAvailable {
		return nil, fmt.Errorf("full-text search is not available (FTS5 not compiled in)")
	}
	out, err := kb.runSearch(term)
	if err != nil {
		// The raw term isn't a valid FTS5 query. FTS5 has a family of such
		// errors, and characters that are common in real terms trigger
		// different members of it: a bare "." in a version string gives "fts5:
		// syntax error", a hyphen (`map-reduce`, read as `map` minus column
		// `reduce`) or a colon gives "no such column", an unbalanced quote
		// gives "unterminated string". v0.0.11 retried on the first only, so
		// dots worked and hyphens, which concept names are full of, did not
		// (found 2026-09-24). Whoever typed such a term meant a literal
		// string, so retry once as a quoted phrase, on any failure of the raw
		// term rather than a list of messages that would miss the next one. A
		// term that parses is never touched, so the documented syntax (AND,
		// NOT, "phrases", prefix*) keeps its meaning. If the phrase fails too,
		// that error is what the caller gets.
		out, err = kb.runSearch(quotedPhrase(term))
	}
	if err != nil {
		return nil, fmt.Errorf("knowledge: search %q: %w", term, err)
	}
	return out, nil
}

// quotedPhrase turns term into a single FTS5 phrase, escaping embedded quotes.
// A trailing "*" stays outside the quotes so it still means prefix on the last
// token: `map-red*` becomes `"map-red"*`, not the literal phrase `"map-red*"`,
// which would only match the exact token "red".
func quotedPhrase(term string) string {
	prefix := strings.HasSuffix(term, "*")
	body := strings.TrimSuffix(term, "*")
	q := `"` + strings.ReplaceAll(body, `"`, `""`) + `"`
	if prefix {
		q += "*"
	}
	return q
}

// runSearch runs the kb_fts MATCH query with the given raw term, so Search
// can retry it once with a different term when FTS5 rejects the first as
// invalid query syntax. The FTS5 driver used here surfaces a MATCH parse
// error while stepping through rows, not from Query itself, so the error
// must be observed via rows.Err() before Search can decide whether to retry.
func (kb *KnowledgeBase) runSearch(term string) ([]KBSearchResult, error) {
	rows, err := kb.db.Query(`
		SELECT `+searchColumns+pidExpr+`
		FROM   kb_fts`+searchJoins+`
		WHERE  kb_fts MATCH ?
		ORDER  BY bm25(kb_fts)
		LIMIT  50
	`, term)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []KBSearchResult
	for rows.Next() {
		var r KBSearchResult
		if err := rows.Scan(&r.Kind, &r.Label, &r.Snippet, &r.SourceType, &r.SourceID,
			&r.Passage, &r.Status, &r.Ref, &r.ProjectID); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()
	for i := range out {
		kb.finishHit(&out[i])
	}
	if err := kb.fillHitProvenance(out); err != nil {
		return nil, err
	}
	return out, nil
}

// ─── Lookup helpers ───────────────────────────────────────────────────────────

/** ProjectByName returns the project with the given name, or nil if not found.
 *
 * Parameters:
 *   name (string) — exact project name.
 *
 * Returns:
 *   *Project — the matching project, or nil.
 *   error    — on database failure.
 *
 * Example:
 *   p, err := kb.ProjectByName("harvey")
 */
func (kb *KnowledgeBase) ProjectByName(name string) (*Project, error) {
	var p Project
	var ts string
	err := kb.db.QueryRow(
		`SELECT id, name, description, status, created_at FROM projects WHERE name = ?`, name,
	).Scan(&p.ID, &p.Name, &p.Description, &p.Status, &ts)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("knowledge: project by name: %w", err)
	}
	p.CreatedAt = parseTimestamp(ts)
	return &p, nil
}

// projectByID returns the project with the given ID, or nil if not found.
func (kb *KnowledgeBase) projectByID(id int64) (*Project, error) {
	var p Project
	var ts string
	err := kb.db.QueryRow(
		`SELECT id, name, description, status, created_at FROM projects WHERE id = ?`, id,
	).Scan(&p.ID, &p.Name, &p.Description, &p.Status, &ts)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("knowledge: project by id: %w", err)
	}
	p.CreatedAt = parseTimestamp(ts)
	return &p, nil
}

/** ProjectConcepts returns all concepts linked to a project, ordered by name.
 *
 * Parameters:
 *   projectID (int64) — ID of the project.
 *
 * Returns:
 *   []Concept — linked concepts; empty (not nil) if none.
 *   error     — on database failure.
 *
 * Example:
 *   concepts, err := kb.ProjectConcepts(1)
 */
func (kb *KnowledgeBase) ProjectConcepts(projectID int64) ([]Concept, error) {
	rows, err := kb.db.Query(`
		SELECT c.id, c.name, c.description, c.identifier_type, c.identifier_value, c.kind
		FROM   concepts c
		JOIN   project_concepts pc ON pc.concept_id = c.id
		WHERE  pc.project_id = ?
		ORDER  BY c.name
	`, projectID)
	if err != nil {
		return nil, fmt.Errorf("knowledge: project concepts: %w", err)
	}
	defer rows.Close()
	var out []Concept
	for rows.Next() {
		var c Concept
		if err := rows.Scan(&c.ID, &c.Name, &c.Description, &c.IdentifierType, &c.IdentifierValue, &c.Kind); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	if out == nil {
		out = []Concept{}
	}
	return out, rows.Err()
}

// ─── Markdown export ──────────────────────────────────────────────────────────

/** FormatMarkdown returns the knowledge base contents as Markdown, suitable for
 * injecting into a conversation as context. When projectID > 0 only that project
 * is included; when projectID == 0 all projects are included. Each project gets
 * a ## heading, and observations are listed with their kind in bold.
 *
 * Parameters:
 *   projectID (int64) — project to export; 0 = all projects.
 *
 * Returns:
 *   string — Markdown-formatted knowledge base contents; "" if no data.
 *   error  — on database failure.
 *
 * Example:
 *   md, err := kb.FormatMarkdown(0) // all projects
 *   md, err := kb.FormatMarkdown(1) // project id=1 only
 */
func (kb *KnowledgeBase) FormatMarkdown(projectID int64) (string, error) {
	var projects []Project
	if projectID > 0 {
		p, err := kb.projectByID(projectID)
		if err != nil {
			return "", err
		}
		if p == nil {
			return "", nil
		}
		projects = []Project{*p}
	} else {
		var err error
		projects, err = kb.Projects()
		if err != nil {
			return "", err
		}
	}
	if len(projects) == 0 {
		return "", nil
	}

	var b strings.Builder
	b.WriteString("# Knowledge Base\n")

	for _, p := range projects {
		fmt.Fprintf(&b, "\n## Project: %s\n\n", p.Name)
		if p.Description != "" {
			fmt.Fprintf(&b, "%s\n\n", p.Description)
		}

		concepts, err := kb.ProjectConcepts(p.ID)
		if err != nil {
			return "", err
		}
		if len(concepts) > 0 {
			names := make([]string, len(concepts))
			for i, c := range concepts {
				names[i] = c.Name
			}
			fmt.Fprintf(&b, "**Concepts:** %s\n\n", strings.Join(names, ", "))
		}

		obs, err := kb.Observations(p.ID)
		if err != nil {
			return "", err
		}
		if len(obs) == 0 {
			b.WriteString("_No observations recorded._\n")
		} else {
			for _, o := range obs {
				fmt.Fprintf(&b, "**[%s]** %s\n\n", o.Kind, o.Body)
			}
		}
	}

	return b.String(), nil
}

// ─── Sources ─────────────────────────────────────────────────────────────────

/** Source is a row in the sources authority table. Each source represents a
 * citable document or resource that may be linked to observations.
 *
 * Fields:
 *   ID              (int64)  — auto-assigned primary key.
 *   Title           (string) — human-readable title.
 *   IdentifierType  (string) — "doi", "url", "isbn", "issn", "arxiv", "urn", or "".
 *   IdentifierValue (string) — the identifier string, e.g. "10.1234/example".
 *   Authors         (string) — comma-separated author names.
 *   PublishedDate   (string) — publication date, YYYY-MM-DD format.
 *   Publisher       (string) — publisher name.
 *   Rights          (string) — licence or rights statement.
 *   Version         (string) — edition or version.
 *   Retracted       (bool)   — true when the source has been retracted.
 *   RetractionNote  (string) — free-text note about the retraction.
 *
 * Example:
 *   s := Source{Title: "SPARQL 1.1", IdentifierType: "doi", IdentifierValue: "10.1234/sparql"}
 *   id, err := kb.AddSource(s)
 */
type Source struct {
	ID              int64
	Title           string
	IdentifierType  string
	IdentifierValue string
	Authors         string
	PublishedDate   string
	Publisher       string
	Rights          string
	Version         string
	Retracted       bool
	RetractionNote  string
}

/** AddSource inserts a new source row and returns its auto-assigned ID.
 * When identifier_type and identifier_value are both non-empty, an existing
 * row with the same (type, value) pair is returned instead of creating a
 * duplicate.
 *
 * The title is trimmed and must not be blank. published_date, when set, must be
 * YYYY, YYYY-MM or YYYY-MM-DD. A "url" identifier must be an absolute URL and a
 * "doi" identifier a bare 10.NNNN/suffix DOI; other identifier types are not
 * checked. Nothing is rewritten beyond trimming whitespace. The JSONL importer
 * does not call AddSource and is not held to these checks.
 *
 * Parameters:
 *   s (Source) — source metadata; ID field is ignored.
 *
 * Returns:
 *   int64 — the ID of the inserted or existing row.
 *   error — for a blank title or a malformed date, url or doi (nothing is
 *           inserted), or on database failure.
 *
 * Example:
 *   id, err := kb.AddSource(Source{Title: "SPARQL 1.1", IdentifierType: "doi", IdentifierValue: "10.1234/sparql"})
 */
func (kb *KnowledgeBase) AddSource(s Source) (int64, error) {
	s, err := cleanSource(s)
	if err != nil {
		return 0, err
	}
	if s.IdentifierType != "" && s.IdentifierValue != "" {
		var id int64
		err := kb.db.QueryRow(
			`SELECT id FROM sources WHERE identifier_type = ? AND identifier_value = ?`,
			s.IdentifierType, s.IdentifierValue,
		).Scan(&id)
		if err == nil {
			return id, nil
		}
	}
	u, err := uuid.NewV7()
	if err != nil {
		return 0, fmt.Errorf("knowledge: generate uuid: %w", err)
	}
	host, _ := os.Hostname()
	res, err := kb.db.Exec(
		`INSERT INTO sources (title, identifier_type, identifier_value, authors, published_date, publisher, rights, version, uuid, origin_host)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		s.Title, s.IdentifierType, s.IdentifierValue,
		s.Authors, s.PublishedDate, s.Publisher, s.Rights, s.Version, u.String(), host,
	)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	kb.indexSourceFTS(id)
	return id, nil
}

/** ListSources returns all rows in the sources table, ordered by id.
 *
 * Returns:
 *   []Source — all sources; empty slice when none exist.
 *   error    — on database failure.
 *
 * Example:
 *   sources, err := kb.ListSources()
 */
func (kb *KnowledgeBase) ListSources() ([]Source, error) {
	rows, err := kb.db.Query(
		`SELECT id, title, identifier_type, identifier_value, retracted, retraction_note
		 FROM sources ORDER BY id`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Source
	for rows.Next() {
		var s Source
		var retracted int
		if err := rows.Scan(&s.ID, &s.Title, &s.IdentifierType, &s.IdentifierValue, &retracted, &s.RetractionNote); err != nil {
			return nil, err
		}
		s.Retracted = retracted != 0
		out = append(out, s)
	}
	return out, rows.Err()
}

/** ShowSource returns the full source row for the given id, or an error if
 * not found.
 *
 * Parameters:
 *   id (int64) — source primary key.
 *
 * Returns:
 *   *Source — the source row.
 *   error   — sql.ErrNoRows when not found; other errors on db failure.
 *
 * Example:
 *   s, err := kb.ShowSource(1)
 */
func (kb *KnowledgeBase) ShowSource(id int64) (*Source, error) {
	var s Source
	var retracted int
	err := kb.db.QueryRow(
		`SELECT id, title, identifier_type, identifier_value, authors, published_date,
		        publisher, rights, version, retracted, retraction_note
		 FROM sources WHERE id = ?`, id,
	).Scan(&s.ID, &s.Title, &s.IdentifierType, &s.IdentifierValue,
		&s.Authors, &s.PublishedDate, &s.Publisher, &s.Rights, &s.Version,
		&retracted, &s.RetractionNote)
	if err != nil {
		return nil, err
	}
	s.Retracted = retracted != 0
	return &s, nil
}

/** RemoveSource deletes the source with the given id. Returns an error if the
 * source is linked to any observations.
 *
 * Parameters:
 *   id (int64) — source primary key.
 *
 * Returns:
 *   error — ErrInUse if the source is linked, ErrNotFound if there is no such source.
 *
 * Example:
 *   err := kb.RemoveSource(1) // fails if linked
 */
func (kb *KnowledgeBase) RemoveSource(id int64) error {
	c, err := kb.SourceCitations(id)
	if err != nil {
		return err
	}
	if c.Total() > 0 {
		return inUsef("source %d is cited by %s; unlink first", id, c)
	}
	res, err := kb.db.Exec(`DELETE FROM sources WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return notFoundf("source %d not found", id)
	}
	if kb.ftsAvailable {
		_, _ = kb.db.Exec(`DELETE FROM kb_fts WHERE source_type = 'source' AND source_id = ?`, id)
	}
	return nil
}

/** SourceObservationCount returns how many observations are linked to a source,
 * which is what stops RemoveSource: a caller can say so before asking for a
 * delete.
 *
 * Parameters:
 *   id (int64) — source primary key.
 *
 * Returns:
 *   int   — the number of observation_sources rows for the source.
 *   error — on database failure.
 *
 * Example:
 *   n, err := kb.SourceObservationCount(1)
 */
func (kb *KnowledgeBase) SourceObservationCount(id int64) (int, error) {
	var n int
	err := kb.db.QueryRow(`SELECT COUNT(*) FROM observation_sources WHERE source_id = ?`, id).Scan(&n)
	return n, err
}

/** RetractSource sets retracted=1 and records a retraction note on the source
 * with the given id.
 *
 * Parameters:
 *   id   (int64)  — source primary key.
 *   note (string) — free-text retraction note.
 *
 * Returns:
 *   error — ErrNotFound if there is no such source, or on database failure.
 *
 * Example:
 *   err := kb.RetractSource(1, "Retracted 2026-07-01 by publisher")
 */
func (kb *KnowledgeBase) RetractSource(id int64, note string) error {
	res, err := kb.db.Exec(
		`UPDATE sources SET retracted = 1, retraction_note = ? WHERE id = ?`,
		note, id,
	)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return notFoundf("source %d not found", id)
	}
	return nil
}

/** LinkObservationSource creates an observation_sources row linking an
 * observation to a source. Duplicate links are silently ignored.
 *
 * Parameters:
 *   observationID (int64)  — observation primary key.
 *   sourceID      (int64)  — source primary key.
 *   relationship  (string) — label, e.g. "cited" or "retrieved".
 *
 * Returns:
 *   error — ErrNotFound for an observation or source that does not exist, or on database failure.
 *
 * Example:
 *   err := kb.LinkObservationSource(42, 1, "retrieved")
 */
func (kb *KnowledgeBase) LinkObservationSource(observationID, sourceID int64, relationship string) error {
	return kb.LinkObservationSourceAt(observationID, sourceID, relationship, "", "")
}

/** ObservationSources returns all sources linked to the given observation id,
 * including retraction state, ordered by source id.
 *
 * Parameters:
 *   observationID (int64) — observation primary key.
 *
 * Returns:
 *   []Source — linked sources; empty slice when none.
 *   error    — on database failure.
 *
 * Example:
 *   sources, err := kb.ObservationSources(42)
 */
func (kb *KnowledgeBase) ObservationSources(observationID int64) ([]Source, error) {
	rows, err := kb.db.Query(
		`SELECT s.id, s.title, s.identifier_type, s.identifier_value,
		        s.retracted, s.retraction_note
		 FROM sources s
		 JOIN observation_sources os ON os.source_id = s.id
		 WHERE os.observation_id = ?
		 ORDER BY s.id`,
		observationID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Source
	for rows.Next() {
		var s Source
		var retracted int
		if err := rows.Scan(&s.ID, &s.Title, &s.IdentifierType, &s.IdentifierValue,
			&retracted, &s.RetractionNote); err != nil {
			return nil, err
		}
		s.Retracted = retracted != 0
		out = append(out, s)
	}
	return out, rows.Err()
}

/** FindOrCreateSource upserts a source by identifier when one is provided, or
 * inserts a new source with the given title when no identifier is known.
 *
 * Parameters:
 *   title           (string) — human-readable title or file path.
 *   identifierType  (string) — "doi", "url", etc.; empty = no identifier.
 *   identifierValue (string) — the identifier value; empty = no identifier.
 *
 * Returns:
 *   int64 — the ID of the found or created source.
 *   error — on database failure.
 *
 * Example:
 *   id, err := kb.FindOrCreateSource("spec.md", "doi", "10.1234/example")
 */
func (kb *KnowledgeBase) FindOrCreateSource(title, identifierType, identifierValue string) (int64, error) {
	return kb.AddSource(Source{
		Title:           title,
		IdentifierType:  identifierType,
		IdentifierValue: identifierValue,
	})
}

/** RetractionCheckError reports that CheckRetractions checked every source it
 * could but some could not be checked: the lookup failed, or a retraction it
 * found could not be recorded. A source that could not be checked is not "not
 * retracted", so the caller must not read silence as reassurance. The counts
 * CheckRetractions returned alongside it are valid. Unwrap reaches the first
 * failure, so errors.Is and errors.As see its cause.
 *
 * Fields:
 *   Checked (int)   — sources that got an answer.
 *   Failed  (int)   — sources that could not be checked.
 *   First   (error) — the first failure.
 *
 * Example:
 *   var ce *knowledge.RetractionCheckError
 *   if errors.As(err, &ce) { fmt.Println(ce.Failed, "could not be checked") }
 */
type RetractionCheckError struct {
	Checked int
	Failed  int
	First   error
}

func (e *RetractionCheckError) Error() string {
	return fmt.Sprintf("check retractions: %d source(s) could not be checked; first failure: %v", e.Failed, e.First)
}

func (e *RetractionCheckError) Unwrap() error { return e.First }

/** CheckRetractions queries checker for every non-retracted source with
 * identifier_type = "doi" and marks any hits as retracted. It sets
 * last_checked_at for every source the checker answered for, and only those: a
 * source whose lookup failed has not been checked. Every source is tried even
 * after a failure. Progress is written to out.
 *
 * Parameters:
 *   checker (func(doi string) (bool, string, error)) — returns (retracted,
 *             note, err) for a given DOI. Use CheckDOIRetraction for production.
 *   out     (io.Writer) — destination for per-source status lines.
 *
 * Returns:
 *   checked (int)   — number of DOI sources the checker gave an answer for.
 *   updated (int)   — number of sources newly marked as retracted.
 *   error           — a *RetractionCheckError when some sources could not be
 *                     checked (the rest still were, and the counts are valid),
 *                     or another error on database failure.
 *
 * Example:
 *   checked, updated, err := kb.CheckRetractions(
 *       func(doi string) (bool, string, error) {
 *           return CheckDOIRetraction(doi, DefaultRetractionWatchURL)
 *       }, os.Stdout)
 */
func (kb *KnowledgeBase) CheckRetractions(
	checker func(doi string) (retracted bool, note string, err error),
	out io.Writer,
) (checked, updated int, err error) {
	rows, err := kb.db.Query(
		`SELECT id, title, identifier_value FROM sources
		 WHERE identifier_type = 'doi' AND retracted = 0`,
	)
	if err != nil {
		return 0, 0, fmt.Errorf("check retractions: query sources: %w", err)
	}
	defer rows.Close()

	type doiSource struct {
		id    int64
		title string
		doi   string
	}
	var sources []doiSource
	for rows.Next() {
		var s doiSource
		if err := rows.Scan(&s.id, &s.title, &s.doi); err != nil {
			return 0, 0, fmt.Errorf("check retractions: scan: %w", err)
		}
		sources = append(sources, s)
	}
	if err := rows.Err(); err != nil {
		return 0, 0, fmt.Errorf("check retractions: rows: %w", err)
	}

	now := time.Now().UTC().Format("2006-01-02T15:04:05Z")
	var failed int
	var first error
	fail := func(err error) {
		failed++
		if first == nil {
			first = err
		}
	}
	for _, s := range sources {
		retracted, note, cerr := checker(s.doi)
		if cerr != nil {
			fmt.Fprintf(out, "  [skip] %s (%s): %v\n", s.doi, s.title, cerr)
			fail(cerr)
			continue
		}
		checked++

		// The lookup got an answer, so the source has been checked.
		_, _ = kb.db.Exec(
			`UPDATE sources SET last_checked_at = ? WHERE id = ?`, now, s.id,
		)

		if retracted {
			if rerr := kb.RetractSource(s.id, note); rerr != nil {
				fmt.Fprintf(out, "  [error] could not retract %s: %v\n", s.doi, rerr)
				fail(rerr)
				continue
			}
			updated++
			fmt.Fprintf(out, "  [RETRACTED] %s — %s: %s\n", s.doi, s.title, note)
		} else {
			fmt.Fprintf(out, "  [ok] %s — %s\n", s.doi, s.title)
		}
	}
	if first != nil {
		return checked, updated, &RetractionCheckError{Checked: checked, Failed: failed, First: first}
	}
	return checked, updated, nil
}
