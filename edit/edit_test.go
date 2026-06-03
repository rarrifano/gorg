package edit_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rarrifano/gorg/edit"
)

func writeNote(t *testing.T, content string) string {
	t.Helper()
	tmp := t.TempDir()
	p := filepath.Join(tmp, "note.md")
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func readNote(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// --- SetStatus ---

func TestSetStatus_TODOtoDONE(t *testing.T) {
	p := writeNote(t, "# 2026-06-02\n\nTODO Buy milk\n")
	if err := edit.SetStatus(p, 2, "TODO", "DONE"); err != nil {
		t.Fatalf("SetStatus: %v", err)
	}
	got := readNote(t, p)
	if !strings.Contains(got, "DONE Buy milk") {
		t.Errorf("expected DONE Buy milk, got:\n%s", got)
	}
}

func TestSetStatus_PreservesRestOfLine(t *testing.T) {
	p := writeNote(t, "# 2026-06-02\n\nTODO Fix auth [[project-x]] [due: 2026-06-07]\n")
	edit.SetStatus(p, 2, "TODO", "DONE")
	got := readNote(t, p)
	if !strings.Contains(got, "[[project-x]]") {
		t.Errorf("wikilink stripped: %s", got)
	}
	if !strings.Contains(got, "[due: 2026-06-07]") {
		t.Errorf("due date stripped: %s", got)
	}
}

func TestSetStatus_ListItemPreservesIndent(t *testing.T) {
	p := writeNote(t, "# 2026-06-02\n\n- TODO [[project-x]]\n  - TODO Child task\n")
	edit.SetStatus(p, 3, "TODO", "DONE")
	got := readNote(t, p)
	if !strings.Contains(got, "  - DONE Child task") {
		t.Errorf("indent or marker lost:\n%s", got)
	}
}

func TestSetStatus_DriftGuard(t *testing.T) {
	p := writeNote(t, "# 2026-06-02\n\nTODO Buy milk\n")
	err := edit.SetStatus(p, 2, "WAIT", "DONE") // wrong expectedStatus
	if err == nil {
		t.Error("expected error for drift, got nil")
	}
	if !strings.Contains(err.Error(), "drift") {
		t.Errorf("error should mention drift: %v", err)
	}
}

func TestSetStatus_FileNotFound(t *testing.T) {
	err := edit.SetStatus("/nonexistent/path.md", 0, "TODO", "DONE")
	if err == nil {
		t.Error("expected error for missing file")
	}
}

func TestSetStatus_Atomic(t *testing.T) {
	// File must not be left in partial state — check it's valid after write.
	p := writeNote(t, "# 2026-06-02\n\nTODO Buy milk\nTODO Call dentist\n")
	edit.SetStatus(p, 2, "TODO", "DONE")
	got := readNote(t, p)
	lines := strings.Split(strings.TrimRight(got, "\n"), "\n")
	if len(lines) != 4 {
		t.Errorf("expected 4 lines after edit, got %d:\n%s", len(lines), got)
	}
}

// --- SetDue ---

func TestSetDue_AddsNewDueDate(t *testing.T) {
	p := writeNote(t, "# 2026-06-02\n\nTODO Buy milk\n")
	if err := edit.SetDue(p, 2, "2026-06-10"); err != nil {
		t.Fatalf("SetDue: %v", err)
	}
	got := readNote(t, p)
	if !strings.Contains(got, "[due: 2026-06-10]") {
		t.Errorf("due date not added: %s", got)
	}
}

func TestSetDue_ReplacesExistingDueDate(t *testing.T) {
	p := writeNote(t, "# 2026-06-02\n\nTODO Buy milk [due: 2026-06-05]\n")
	edit.SetDue(p, 2, "2026-06-10")
	got := readNote(t, p)
	if strings.Contains(got, "2026-06-05") {
		t.Errorf("old due date not replaced: %s", got)
	}
	if !strings.Contains(got, "[due: 2026-06-10]") {
		t.Errorf("new due date not present: %s", got)
	}
}

// --- SetScheduled ---

func TestSetScheduled_AddsNewScheduledDate(t *testing.T) {
	p := writeNote(t, "# 2026-06-02\n\nTODO Buy milk\n")
	if err := edit.SetScheduled(p, 2, "2026-06-08"); err != nil {
		t.Fatalf("SetScheduled: %v", err)
	}
	got := readNote(t, p)
	if !strings.Contains(got, "[scheduled: 2026-06-08]") {
		t.Errorf("scheduled date not added: %s", got)
	}
}

func TestSetScheduled_ReplacesExisting(t *testing.T) {
	p := writeNote(t, "# 2026-06-02\n\nTODO Buy milk [scheduled: 2026-06-03]\n")
	edit.SetScheduled(p, 2, "2026-06-08")
	got := readNote(t, p)
	if strings.Contains(got, "2026-06-03") {
		t.Errorf("old scheduled date not replaced: %s", got)
	}
	if !strings.Contains(got, "[scheduled: 2026-06-08]") {
		t.Errorf("new scheduled date not present: %s", got)
	}
}

// --- MarkNow ---

func TestMarkNow_AddsStartedAt(t *testing.T) {
	p := writeNote(t, "# 2026-06-02\n\nTODO Fix auth\n")
	// SetStatus first so the line reads NOW
	edit.SetStatus(p, 2, "TODO", "NOW")
	if err := edit.MarkNow(p, 2); err != nil {
		t.Fatalf("MarkNow: %v", err)
	}
	got := readNote(t, p)
	if !strings.Contains(got, "[started:") {
		t.Errorf("started marker not added: %s", got)
	}
}

func TestMarkNow_StartedFormatIsDatetime(t *testing.T) {
	p := writeNote(t, "# 2026-06-02\n\nNOW Fix auth\n")
	edit.MarkNow(p, 2)
	got := readNote(t, p)
	// Format: [started: 2026-06-02T14:30] — at minimum has T separator
	if !strings.Contains(got, "T") {
		t.Errorf("started marker missing datetime format: %s", got)
	}
}

// --- FinishNow ---

func TestFinishNow_RemovesStartedAddsSetsDone(t *testing.T) {
	p := writeNote(t, "# 2026-06-02\n\nNOW Fix auth [started: 2026-06-02T14:00]\n")
	if err := edit.FinishNow(p, 2, "NOW", "2026-06-02T14:00"); err != nil {
		t.Fatalf("FinishNow: %v", err)
	}
	got := readNote(t, p)
	if strings.Contains(got, "[started:") {
		t.Errorf("[started:] should be removed: %s", got)
	}
	if !strings.Contains(got, "DONE") {
		t.Errorf("status should be DONE: %s", got)
	}
	if !strings.Contains(got, "[duration:") {
		t.Errorf("[duration:] should be added: %s", got)
	}
}

func TestFinishNow_DurationIsNonZero(t *testing.T) {
	p := writeNote(t, "# 2026-06-02\n\nNOW Fix auth [started: 2026-06-02T14:00]\n")
	edit.FinishNow(p, 2, "NOW", "2026-06-02T14:00")
	got := readNote(t, p)
	if strings.Contains(got, "[duration: 0s]") || strings.Contains(got, "[duration: ]") {
		t.Errorf("duration should be meaningful: %s", got)
	}
}

// --- RemoveDates ---

func TestRemoveDates_RemovesDue(t *testing.T) {
	p := writeNote(t, "# 2026-06-02\n\nTODO Buy milk [due: 2026-06-10]\n")
	if err := edit.RemoveDates(p, 2); err != nil {
		t.Fatalf("RemoveDates: %v", err)
	}
	got := readNote(t, p)
	if strings.Contains(got, "[due:") {
		t.Errorf("due date not removed: %s", got)
	}
}

func TestRemoveDates_RemovesScheduled(t *testing.T) {
	p := writeNote(t, "# 2026-06-02\n\nTODO Buy milk [scheduled: 2026-06-08]\n")
	edit.RemoveDates(p, 2)
	got := readNote(t, p)
	if strings.Contains(got, "[scheduled:") {
		t.Errorf("scheduled date not removed: %s", got)
	}
}

func TestRemoveDates_RemovesBoth(t *testing.T) {
	p := writeNote(t, "# 2026-06-02\n\nTODO Buy milk [scheduled: 2026-06-08] [due: 2026-06-10]\n")
	edit.RemoveDates(p, 2)
	got := readNote(t, p)
	if strings.Contains(got, "[scheduled:") || strings.Contains(got, "[due:") {
		t.Errorf("dates not fully removed: %s", got)
	}
}

// --- ClearNowMarkers ---

func TestClearNowMarkers_RemovesStarted(t *testing.T) {
	p := writeNote(t, "# 2026-06-02\n\nNOW Fix auth [started: 2026-06-02T14:00]\n")
	if err := edit.ClearNowMarkers(p, 2); err != nil {
		t.Fatalf("ClearNowMarkers: %v", err)
	}
	got := readNote(t, p)
	if strings.Contains(got, "[started:") {
		t.Errorf("[started:] should be removed: %s", got)
	}
}
