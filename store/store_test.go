package store_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/rarrifano/gorg/store"
)

func openTestDB(t *testing.T) *store.Store {
	t.Helper()
	tmp := t.TempDir()
	dbPath := filepath.Join(tmp, "index.db")
	s, err := store.Open(dbPath)
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

// --- Open & Migrate ---

func TestOpen_CreatesDBFile(t *testing.T) {
	tmp := t.TempDir()
	dbPath := filepath.Join(tmp, "index.db")

	s, err := store.Open(dbPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	s.Close()

	if _, err := os.Stat(dbPath); err != nil {
		t.Errorf("expected db file to exist at %q", dbPath)
	}
}

func TestOpen_CreatesParentDirs(t *testing.T) {
	tmp := t.TempDir()
	dbPath := filepath.Join(tmp, ".gorg", "index.db")

	s, err := store.Open(dbPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	s.Close()

	if _, err := os.Stat(dbPath); err != nil {
		t.Errorf("expected db file to exist at %q", dbPath)
	}
}

func TestOpen_IdempotentMigration(t *testing.T) {
	tmp := t.TempDir()
	dbPath := filepath.Join(tmp, "index.db")

	// Open twice — second open should not error on existing schema.
	s1, err := store.Open(dbPath)
	if err != nil {
		t.Fatalf("first open: %v", err)
	}
	s1.Close()

	s2, err := store.Open(dbPath)
	if err != nil {
		t.Fatalf("second open: %v", err)
	}
	s2.Close()
}

// --- UpsertNote ---

func TestUpsertNote_Insert(t *testing.T) {
	s := openTestDB(t)

	id, err := s.UpsertNote("daily/2026-06-02.md", "2026-06-02", 1234567890)
	if err != nil {
		t.Fatalf("UpsertNote: %v", err)
	}
	if id <= 0 {
		t.Errorf("expected positive id, got %d", id)
	}
}

func TestUpsertNote_UpdateMtime(t *testing.T) {
	s := openTestDB(t)

	id1, _ := s.UpsertNote("daily/2026-06-02.md", "2026-06-02", 1000)
	id2, err := s.UpsertNote("daily/2026-06-02.md", "2026-06-02", 2000)
	if err != nil {
		t.Fatalf("UpsertNote second call: %v", err)
	}
	if id1 != id2 {
		t.Errorf("expected same id on upsert, got %d then %d", id1, id2)
	}
}

// --- NotesMtime ---

func TestNotesMtime_Empty(t *testing.T) {
	s := openTestDB(t)
	m, err := s.NotesMtime()
	if err != nil {
		t.Fatalf("NotesMtime: %v", err)
	}
	if len(m) != 0 {
		t.Errorf("expected empty map, got %v", m)
	}
}

func TestNotesMtime_ReturnsInserted(t *testing.T) {
	s := openTestDB(t)

	s.UpsertNote("daily/2026-06-01.md", "2026-06-01", 111)
	s.UpsertNote("daily/2026-06-02.md", "2026-06-02", 222)

	m, err := s.NotesMtime()
	if err != nil {
		t.Fatalf("NotesMtime: %v", err)
	}
	if m["daily/2026-06-01.md"] != 111 {
		t.Errorf("mtime mismatch for 06-01: %d", m["daily/2026-06-01.md"])
	}
	if m["daily/2026-06-02.md"] != 222 {
		t.Errorf("mtime mismatch for 06-02: %d", m["daily/2026-06-02.md"])
	}
}

// --- DeleteNote ---

func TestDeleteNote_RemovesNote(t *testing.T) {
	s := openTestDB(t)

	s.UpsertNote("daily/2026-06-02.md", "2026-06-02", 111)
	if err := s.DeleteNote("daily/2026-06-02.md"); err != nil {
		t.Fatalf("DeleteNote: %v", err)
	}

	m, _ := s.NotesMtime()
	if _, ok := m["daily/2026-06-02.md"]; ok {
		t.Error("expected note to be deleted")
	}
}

// --- InsertTask + cascade delete ---

func TestInsertTask_Basic(t *testing.T) {
	s := openTestDB(t)

	noteID, _ := s.UpsertNote("daily/2026-06-02.md", "2026-06-02", 111)
	taskID, err := s.InsertTask(noteID, store.TaskInput{Status: "TODO", Text: "Write the auth module", Due: "2026-06-07"})
	if err != nil {
		t.Fatalf("InsertTask: %v", err)
	}
	if taskID <= 0 {
		t.Errorf("expected positive taskID, got %d", taskID)
	}
}

func TestInsertTask_WithSlug(t *testing.T) {
	s := openTestDB(t)

	noteID, _ := s.UpsertNote("daily/2026-06-02.md", "2026-06-02", 111)
	taskID, err := s.InsertTask(noteID, store.TaskInput{Status: "TODO", Text: "Write the auth module", Scheduled: "2026-06-03", Due: "2026-06-07"})
	if err != nil {
		t.Fatalf("InsertTask: %v", err)
	}

	if err := s.InsertTaskLink(taskID, "project-x"); err != nil {
		t.Fatalf("InsertTaskLink: %v", err)
	}
}

func TestDeleteNote_CascadesTasks(t *testing.T) {
	s := openTestDB(t)

	noteID, _ := s.UpsertNote("daily/2026-06-02.md", "2026-06-02", 111)
	s.InsertTask(noteID, store.TaskInput{Status: "TODO", Text: "Some task"})

	s.DeleteNote("daily/2026-06-02.md")

	// After cascade, querying tasks for this note should return nothing.
	tasks, err := s.TasksForNote(noteID)
	if err != nil {
		t.Fatalf("TasksForNote: %v", err)
	}
	if len(tasks) != 0 {
		t.Errorf("expected no tasks after cascade delete, got %d", len(tasks))
	}
}

func TestClearNote_RemovesOldTasks(t *testing.T) {
	s := openTestDB(t)

	noteID, _ := s.UpsertNote("daily/2026-06-02.md", "2026-06-02", 111)
	s.InsertTask(noteID, store.TaskInput{Status: "TODO", Text: "Old task"})

	if err := s.ClearNote(noteID); err != nil {
		t.Fatalf("ClearNote: %v", err)
	}

	tasks, _ := s.TasksForNote(noteID)
	if len(tasks) != 0 {
		t.Errorf("expected no tasks after ClearNote, got %d", len(tasks))
	}
}

// --- InsertWikilink ---

func TestInsertWikilink(t *testing.T) {
	s := openTestDB(t)

	noteID, _ := s.UpsertNote("daily/2026-06-02.md", "2026-06-02", 111)
	err := s.InsertWikilink(noteID, "project-x")
	if err != nil {
		t.Fatalf("InsertWikilink: %v", err)
	}
}

// --- new columns: line_number, started_at, duration ---

func TestInsertTask_WithLineNumber(t *testing.T) {
	s := openTestDB(t)
	noteID, _ := s.UpsertNote("daily/2026-06-02.md", "2026-06-02", 111)
	taskID, err := s.InsertTask(noteID, store.TaskInput{
		Status: "TODO", Text: "Buy milk", LineNumber: 5,
	})
	if err != nil {
		t.Fatalf("InsertTask: %v", err)
	}
	if taskID <= 0 {
		t.Errorf("expected positive taskID, got %d", taskID)
	}
}

func TestInsertTask_WithStartedAt(t *testing.T) {
	s := openTestDB(t)
	noteID, _ := s.UpsertNote("daily/2026-06-02.md", "2026-06-02", 111)
	_, err := s.InsertTask(noteID, store.TaskInput{
		Status: "NOW", Text: "Fix auth", LineNumber: 3,
		StartedAt: "2026-06-02T14:30",
	})
	if err != nil {
		t.Fatalf("InsertTask with started_at: %v", err)
	}
}

func TestInsertTask_WithDuration(t *testing.T) {
	s := openTestDB(t)
	noteID, _ := s.UpsertNote("daily/2026-06-02.md", "2026-06-02", 111)
	_, err := s.InsertTask(noteID, store.TaskInput{
		Status: "DONE", Text: "Fix auth", LineNumber: 3,
		Duration: "1h23m",
	})
	if err != nil {
		t.Fatalf("InsertTask with duration: %v", err)
	}
}

func TestMigrateIdempotent_WithNewColumns(t *testing.T) {
	// Open same DB twice — second open must not fail even though columns exist.
	tmp := t.TempDir()
	dbPath := filepath.Join(tmp, "index.db")
	s1, err := store.Open(dbPath)
	if err != nil {
		t.Fatalf("first open: %v", err)
	}
	s1.Close()
	s2, err := store.Open(dbPath)
	if err != nil {
		t.Fatalf("second open after new columns: %v", err)
	}
	s2.Close()
}
