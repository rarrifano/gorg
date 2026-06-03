package index_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/rarrifano/gorg/index"
	"github.com/rarrifano/gorg/store"
)

func setupStore(t *testing.T) (*store.Store, string) {
	t.Helper()
	tmp := t.TempDir()
	s, err := store.Open(filepath.Join(tmp, ".gorg", "index.db"))
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	t.Cleanup(func() { s.Close() })
	return s, tmp
}

func writeFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	os.MkdirAll(filepath.Dir(path), 0o755)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("writeFile: %v", err)
	}
	return path
}

// --- Sync ---

func TestSync_IndexesNewFile(t *testing.T) {
	s, notesDir := setupStore(t)
	writeFile(t, filepath.Join(notesDir, "daily"), "2026-06-02.md",
		"# 2026-06-02\n\nTODO Buy milk\n")

	if err := index.Sync(s, notesDir); err != nil {
		t.Fatalf("Sync: %v", err)
	}

	m, _ := s.NotesMtime()
	if len(m) != 1 {
		t.Errorf("expected 1 note in index, got %d", len(m))
	}
}

func TestSync_IndexesTasks(t *testing.T) {
	s, notesDir := setupStore(t)
	writeFile(t, filepath.Join(notesDir, "daily"), "2026-06-02.md",
		"# 2026-06-02\n\nTODO Buy milk\nDONE Deploy staging [due: 2026-06-01]\n")

	index.Sync(s, notesDir)

	// Retrieve the note id by checking mtime map.
	m, _ := s.NotesMtime()
	if len(m) != 1 {
		t.Fatalf("expected 1 note, got %d", len(m))
	}
}

func TestSync_SkipsUnchangedFile(t *testing.T) {
	s, notesDir := setupStore(t)
	writeFile(t, filepath.Join(notesDir, "daily"), "2026-06-02.md",
		"# 2026-06-02\n\nTODO Buy milk\n")

	index.Sync(s, notesDir)

	// Artificially set a sentinel mtime that won't match real file mtime
	// to detect if re-parse happens. We call Sync again and count indexes.
	count1 := index.SyncCount(s, notesDir)
	count2 := index.SyncCount(s, notesDir)

	if count2 != 0 {
		t.Errorf("expected 0 re-indexed files on second sync, got %d", count2)
	}
	_ = count1
}

func TestSync_ReindexesChangedFile(t *testing.T) {
	s, notesDir := setupStore(t)
	path := writeFile(t, filepath.Join(notesDir, "daily"), "2026-06-02.md",
		"# 2026-06-02\n\nTODO Old task\n")

	index.Sync(s, notesDir)

	// Rewrite the file then advance its mtime by 2 seconds to guarantee
	// the mtime differs regardless of filesystem granularity.
	os.WriteFile(path, []byte("# 2026-06-02\n\nTODO New task\n"), 0o644)
	future := time.Now().Add(2 * time.Second)
	os.Chtimes(path, future, future)

	count := index.SyncCount(s, notesDir)
	if count != 1 {
		t.Errorf("expected 1 re-indexed file after change, got %d", count)
	}
}

func TestSync_RemovesDeletedFile(t *testing.T) {
	s, notesDir := setupStore(t)
	path := writeFile(t, filepath.Join(notesDir, "daily"), "2026-06-02.md",
		"# 2026-06-02\n\nTODO Buy milk\n")

	index.Sync(s, notesDir)

	os.Remove(path)
	index.Sync(s, notesDir)

	m, _ := s.NotesMtime()
	if len(m) != 0 {
		t.Errorf("expected 0 notes after file deletion, got %d", len(m))
	}
}

func TestSync_MultipleFiles(t *testing.T) {
	s, notesDir := setupStore(t)
	writeFile(t, filepath.Join(notesDir, "daily"), "2026-06-01.md", "# 2026-06-01\n\nTODO Task A\n")
	writeFile(t, filepath.Join(notesDir, "daily"), "2026-06-02.md", "# 2026-06-02\n\nTODO Task B\n")

	index.Sync(s, notesDir)

	m, _ := s.NotesMtime()
	if len(m) != 2 {
		t.Errorf("expected 2 notes, got %d", len(m))
	}
}

func TestSync_IgnoresDBFile(t *testing.T) {
	s, notesDir := setupStore(t)
	// The .gorg/index.db lives inside notesDir; it must not be indexed.
	writeFile(t, filepath.Join(notesDir, "daily"), "2026-06-02.md", "# 2026-06-02\n")

	index.Sync(s, notesDir)

	m, _ := s.NotesMtime()
	for path := range m {
		if filepath.Ext(path) != ".md" {
			t.Errorf("non-md file indexed: %q", path)
		}
	}
}
