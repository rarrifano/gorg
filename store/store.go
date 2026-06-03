package store

import (
	"database/sql"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

// Store wraps the SQLite connection and exposes persistence operations.
type Store struct {
	db *sql.DB
}

// Task is a lightweight row returned by TasksForNote.
type Task struct {
	ID         int64
	NoteID     int64
	Status     string
	Text       string
	Scheduled  string
	Due        string
	LineNumber int
	StartedAt  string
	Duration   string
	DoneAt     string
}

// TaskInput holds all fields needed to insert a task row.
type TaskInput struct {
	Status     string
	Text       string
	Scheduled  string
	Due        string
	LineNumber int
	StartedAt  string
	Duration   string
	DoneAt     string
}

// Open opens (or creates) the SQLite database at dbPath, creating parent
// directories as needed, and runs schema migrations.
func Open(dbPath string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		return nil, err
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}

	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

// Close closes the underlying database connection.
func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) migrate() error {
	// Base schema — idempotent.
	_, err := s.db.Exec(`
		PRAGMA journal_mode=WAL;
		PRAGMA foreign_keys=ON;

		CREATE TABLE IF NOT EXISTS notes (
			id    INTEGER PRIMARY KEY,
			path  TEXT UNIQUE NOT NULL,
			title TEXT,
			mtime INTEGER NOT NULL
		);

		CREATE TABLE IF NOT EXISTS tasks (
			id          INTEGER PRIMARY KEY,
			note_id     INTEGER NOT NULL REFERENCES notes(id) ON DELETE CASCADE,
			status      TEXT NOT NULL,
			text        TEXT NOT NULL,
			scheduled   TEXT,
			due         TEXT,
		line_number INTEGER,
		started_at  TEXT,
		duration    TEXT,
		done_at     TEXT
	);

		CREATE TABLE IF NOT EXISTS task_links (
			task_id INTEGER NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
			slug    TEXT NOT NULL
		);

		CREATE TABLE IF NOT EXISTS wikilinks (
			source_id INTEGER NOT NULL REFERENCES notes(id) ON DELETE CASCADE,
			target    TEXT NOT NULL
		);
	`)
	if err != nil {
		return err
	}

	// Additive migrations for existing databases — each is a no-op if the
	// column already exists (SQLite returns an error we intentionally ignore).
	for _, col := range []string{
		`ALTER TABLE tasks ADD COLUMN line_number INTEGER`,
		`ALTER TABLE tasks ADD COLUMN started_at  TEXT`,
		`ALTER TABLE tasks ADD COLUMN duration    TEXT`,
		`ALTER TABLE tasks ADD COLUMN done_at     TEXT`,
	} {
		s.db.Exec(col) // nolint: ignore "duplicate column" errors
	}

	return nil
}

// UpsertNote inserts or updates a note row by path, returning its id.
func (s *Store) UpsertNote(path, title string, mtime int64) (int64, error) {
	_, err := s.db.Exec(`
		INSERT INTO notes (path, title, mtime) VALUES (?, ?, ?)
		ON CONFLICT(path) DO UPDATE SET title=excluded.title, mtime=excluded.mtime
	`, path, title, mtime)
	if err != nil {
		return 0, err
	}

	var id int64
	err = s.db.QueryRow(`SELECT id FROM notes WHERE path = ?`, path).Scan(&id)
	return id, err
}

// NotesMtime returns a map of path → mtime for all known notes.
func (s *Store) NotesMtime() (map[string]int64, error) {
	rows, err := s.db.Query(`SELECT path, mtime FROM notes`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	m := make(map[string]int64)
	for rows.Next() {
		var path string
		var mtime int64
		if err := rows.Scan(&path, &mtime); err != nil {
			return nil, err
		}
		m[path] = mtime
	}
	return m, rows.Err()
}

// DeleteNote removes a note and all its tasks/links via cascade.
func (s *Store) DeleteNote(path string) error {
	_, err := s.db.Exec(`DELETE FROM notes WHERE path = ?`, path)
	return err
}

// ClearNote deletes all tasks (and their links) for a note id,
// used before re-indexing a changed file.
func (s *Store) ClearNote(noteID int64) error {
	_, err := s.db.Exec(`DELETE FROM tasks WHERE note_id = ?`, noteID)
	return err
}

// InsertTask inserts a task row and returns its id.
func (s *Store) InsertTask(noteID int64, in TaskInput) (int64, error) {
	res, err := s.db.Exec(`
		INSERT INTO tasks
			(note_id, status, text, scheduled, due, line_number, started_at, duration, done_at)
		VALUES
			(?, ?, ?, NULLIF(?, ''), NULLIF(?, ''), ?, NULLIF(?, ''), NULLIF(?, ''), NULLIF(?, ''))
	`, noteID, in.Status, in.Text, in.Scheduled, in.Due, in.LineNumber, in.StartedAt, in.Duration, in.DoneAt)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// InsertTaskLink associates a task with a project slug.
func (s *Store) InsertTaskLink(taskID int64, slug string) error {
	_, err := s.db.Exec(`INSERT INTO task_links (task_id, slug) VALUES (?, ?)`, taskID, slug)
	return err
}

// InsertWikilink records a wikilink from a note to a target slug.
func (s *Store) InsertWikilink(noteID int64, target string) error {
	_, err := s.db.Exec(`INSERT INTO wikilinks (source_id, target) VALUES (?, ?)`, noteID, target)
	return err
}

// TasksForNote returns all tasks belonging to a note id.
func (s *Store) TasksForNote(noteID int64) ([]Task, error) {
	rows, err := s.db.Query(`
		SELECT id, note_id, status, text,
		       COALESCE(scheduled,''), COALESCE(due,''),
		       COALESCE(line_number,0), COALESCE(started_at,''), COALESCE(duration,''),
		       COALESCE(done_at,'')
		FROM tasks WHERE note_id = ?
	`, noteID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []Task
	for rows.Next() {
		var t Task
		if err := rows.Scan(&t.ID, &t.NoteID, &t.Status, &t.Text,
			&t.Scheduled, &t.Due, &t.LineNumber, &t.StartedAt, &t.Duration, &t.DoneAt); err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}
	return tasks, rows.Err()
}

// DB returns the raw *sql.DB for use by the query package.
func (s *Store) DB() *sql.DB {
	return s.db
}
