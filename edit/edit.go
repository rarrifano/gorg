package edit

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// ErrLineDrifted is returned when the task line no longer contains the
// expected status keyword — the file was edited externally since last sync.
var ErrLineDrifted = errors.New("task line has drifted since last sync, run 'gorg sync' first")

var (
	reDue       = regexp.MustCompile(`\[due:\s*[^\]]+\]`)
	reScheduled = regexp.MustCompile(`\[scheduled:\s*[^\]]+\]`)
	reStarted   = regexp.MustCompile(`\[started:\s*[^\]]+\]`)
	reDuration  = regexp.MustCompile(`\[duration:\s*[^\]]+\]`)
	reDoneAt    = regexp.MustCompile(`\[done:\s*[^\]]+\]`)
	reStatus    = regexp.MustCompile(`\b(NOW|TODO|DONE|WAIT)\b`)
)

// SetStatus rewrites the status keyword on lineNum (0-indexed) of path.
// Returns ErrLineDrifted if the line no longer contains expectedStatus.
// When transitioning TO DONE, appends [done: YYYY-MM-DD].
// When transitioning FROM DONE (to another status), strips [done:].
func SetStatus(path string, lineNum int, expectedStatus, newStatus string) error {
	return rewriteLine(path, lineNum, func(line string) (string, error) {
		if !strings.Contains(line, expectedStatus) {
			return "", fmt.Errorf("%w: expected %q on line %d", ErrLineDrifted, expectedStatus, lineNum)
		}
		line = reStatus.ReplaceAllStringFunc(line, func(s string) string {
			if s == expectedStatus {
				return newStatus
			}
			return s
		})
		// Transitioning away from DONE — strip [done:] and [duration:].
		if expectedStatus == "DONE" && newStatus != "DONE" {
			line = reDoneAt.ReplaceAllString(line, "")
			line = reDuration.ReplaceAllString(line, "")
			line = cleanLine(line)
		}
		// Transitioning to DONE — strip any stale [done:] then append fresh one.
		if newStatus == "DONE" && expectedStatus != "DONE" {
			today := time.Now().Format("2006-01-02")
			line = reDoneAt.ReplaceAllString(line, "")
			line = cleanLine(line)
			line += " [done: " + today + "]"
		}
		return line, nil
	})
}

// SetDue adds or replaces [due: YYYY-MM-DD] on lineNum.
func SetDue(path string, lineNum int, date string) error {
	return rewriteLine(path, lineNum, func(line string) (string, error) {
		replacement := "[due: " + date + "]"
		if reDue.MatchString(line) {
			return reDue.ReplaceAllString(line, replacement), nil
		}
		return strings.TrimRight(line, " ") + " " + replacement, nil
	})
}

// SetScheduled adds or replaces [scheduled: YYYY-MM-DD] on lineNum.
func SetScheduled(path string, lineNum int, date string) error {
	return rewriteLine(path, lineNum, func(line string) (string, error) {
		replacement := "[scheduled: " + date + "]"
		if reScheduled.MatchString(line) {
			return reScheduled.ReplaceAllString(line, replacement), nil
		}
		return strings.TrimRight(line, " ") + " " + replacement, nil
	})
}

// RemoveDates strips [due:] and [scheduled:] from lineNum.
func RemoveDates(path string, lineNum int) error {
	return rewriteLine(path, lineNum, func(line string) (string, error) {
		line = reDue.ReplaceAllString(line, "")
		line = reScheduled.ReplaceAllString(line, "")
		return cleanLine(line), nil
	})
}

// MarkNow appends [started: datetime] to lineNum when a task enters NOW.
func MarkNow(path string, lineNum int) error {
	now := time.Now().Format("2006-01-02T15:04")
	return rewriteLine(path, lineNum, func(line string) (string, error) {
		// Remove any existing started marker first.
		line = reStarted.ReplaceAllString(line, "")
		line = cleanLine(line)
		return line + " [started: " + now + "]", nil
	})
}

// FinishNow transitions a NOW task to DONE: removes [started:], computes
// elapsed time, appends [duration:], and sets status to DONE.
// expectedStatus is checked for drift guard ("NOW").
func FinishNow(path string, lineNum int, expectedStatus, startedAt string) error {
	elapsed := formatDuration(startedAt)
	return rewriteLine(path, lineNum, func(line string) (string, error) {
		if !strings.Contains(line, expectedStatus) {
			return "", fmt.Errorf("%w: expected %q on line %d", ErrLineDrifted, expectedStatus, lineNum)
		}
		// Set status to DONE.
		line = reStatus.ReplaceAllStringFunc(line, func(s string) string {
			if s == expectedStatus {
				return "DONE"
			}
			return s
		})
		// Remove [started:] and any stale [duration:]/[done:] before writing fresh ones.
		line = reStarted.ReplaceAllString(line, "")
		line = reDuration.ReplaceAllString(line, "")
		line = reDoneAt.ReplaceAllString(line, "")
		line = cleanLine(line)
		// Append [duration:] and [done:].
		today := time.Now().Format("2006-01-02")
		return line + " [duration: " + elapsed + "] [done: " + today + "]", nil
	})
}

// ClearNowMarkers removes [started:] from lineNum (used when leaving NOW
// without completing — e.g. reverting to TODO/WAIT).
func ClearNowMarkers(path string, lineNum int) error {
	return rewriteLine(path, lineNum, func(line string) (string, error) {
		line = reStarted.ReplaceAllString(line, "")
		return cleanLine(line), nil
	})
}

// --- internals ---

// rewriteLine reads path, applies transform to lines[lineNum], and writes
// back atomically (write tmp + rename).
func rewriteLine(path string, lineNum int, transform func(string) (string, error)) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	lines := strings.Split(string(data), "\n")
	if lineNum < 0 || lineNum >= len(lines) {
		return fmt.Errorf("line %d out of range (file has %d lines)", lineNum, len(lines))
	}

	newLine, err := transform(lines[lineNum])
	if err != nil {
		return err
	}
	lines[lineNum] = newLine

	return writeAtomic(path, strings.Join(lines, "\n"))
}

// writeAtomic writes content to a temp file in the same directory, then renames.
func writeAtomic(path, content string) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".gorg-edit-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()

	if _, err := tmp.WriteString(content); err != nil {
		tmp.Close()
		os.Remove(tmpPath)
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpPath)
		return err
	}
	return os.Rename(tmpPath, path)
}

// cleanLine collapses internal whitespace runs and trims trailing spaces,
// but preserves leading indentation.
func cleanLine(s string) string {
	trimmed := strings.TrimLeft(s, " \t")
	leading := s[:len(s)-len(trimmed)]
	return leading + strings.TrimRight(strings.Join(strings.Fields(trimmed), " "), " ")
}
// human-readable elapsed duration from then until now.
func formatDuration(startedAt string) string {
	t, err := time.ParseInLocation("2006-01-02T15:04", startedAt, time.Local)
	if err != nil {
		return "?"
	}
	d := time.Since(t).Round(time.Minute)
	if d < time.Minute {
		d = time.Minute // floor at 1m
	}
	h := int(d.Hours())
	m := int(d.Minutes()) % 60
	if h == 0 {
		return fmt.Sprintf("%dm", m)
	}
	if m == 0 {
		return fmt.Sprintf("%dh", h)
	}
	return fmt.Sprintf("%dh%02dm", h, m)
}
