package index

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/rarrifano/gorg/parser"
	"github.com/rarrifano/gorg/store"
)

// Sync walks notesDir, compares mtimes against the store, and re-parses only
// changed or new files. Deleted files are removed from the store.
func Sync(s *store.Store, notesDir string) error {
	_, err := sync(s, notesDir)
	return err
}

// SyncCount is like Sync but returns the number of files actually re-indexed.
// Used in tests to verify mtime diffing behaviour.
func SyncCount(s *store.Store, notesDir string) int {
	count, _ := sync(s, notesDir)
	return count
}

func sync(s *store.Store, notesDir string) (int, error) {
	// Load stored mtimes.
	known, err := s.NotesMtime()
	if err != nil {
		return 0, err
	}

	seen := make(map[string]bool)
	count := 0

	err = filepath.WalkDir(notesDir, func(abs string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		// Skip the .gorg directory entirely.
		if d.IsDir() && d.Name() == ".gorg" {
			return filepath.SkipDir
		}
		if d.IsDir() {
			return nil
		}
		if !strings.HasSuffix(d.Name(), ".md") {
			return nil
		}

		rel, err := filepath.Rel(notesDir, abs)
		if err != nil {
			return err
		}
		seen[rel] = true

		info, err := d.Info()
		if err != nil {
			return err
		}
		mtime := info.ModTime().Unix()

		if storedMtime, ok := known[rel]; ok && storedMtime == mtime {
			return nil // unchanged
		}

		// New or changed — parse and upsert.
		if err := indexFile(s, abs, rel, mtime); err != nil {
			return err
		}
		count++
		return nil
	})
	if err != nil {
		return count, err
	}

	// Remove notes that no longer exist on disk.
	for path := range known {
		if !seen[path] {
			if err := s.DeleteNote(path); err != nil {
				return count, err
			}
		}
	}

	return count, nil
}

func indexFile(s *store.Store, abs, rel string, mtime int64) error {
	data, err := os.ReadFile(abs)
	if err != nil {
		return err
	}

	title := extractTitle(string(data))
	noteID, err := s.UpsertNote(rel, title, mtime)
	if err != nil {
		return err
	}

	// Clear stale tasks before re-inserting.
	if err := s.ClearNote(noteID); err != nil {
		return err
	}

	tasks, wikilinks := parser.Parse(string(data))

	for _, t := range tasks {
		taskID, err := s.InsertTask(noteID, store.TaskInput{
			Status:     t.Status,
			Text:       t.Text,
			Scheduled:  t.Scheduled,
			Due:        t.Due,
			LineNumber: t.LineNumber,
			StartedAt:  t.StartedAt,
			Duration:   t.Duration,
			DoneAt:     t.DoneAt,
		})
		if err != nil {
			return err
		}
		for _, link := range t.Links {
			if err := s.InsertTaskLink(taskID, link.Slug); err != nil {
				return err
			}
		}
	}

	for _, slug := range wikilinks {
		if err := s.InsertWikilink(noteID, slug); err != nil {
			return err
		}
	}

	return nil
}

// extractTitle returns the first # heading in the file, or empty string.
func extractTitle(content string) string {
	for _, line := range strings.SplitN(content, "\n", 20) {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "# ") {
			return strings.TrimPrefix(line, "# ")
		}
	}
	return ""
}
