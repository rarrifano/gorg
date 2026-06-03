package render_test

import (
	"strings"
	"testing"

	"github.com/rarrifano/gorg/query"
	"github.com/rarrifano/gorg/render"
)

// stripANSI removes ANSI escape codes so tests can assert on plain text.
func stripANSI(s string) string {
	var out strings.Builder
	i := 0
	for i < len(s) {
		if s[i] == '\x1b' && i+1 < len(s) && s[i+1] == '[' {
			i += 2
			for i < len(s) && s[i] != 'm' {
				i++
			}
			i++ // skip 'm'
			continue
		}
		out.WriteByte(s[i])
		i++
	}
	return out.String()
}

func captureTable(tasks []query.TaskRow) string {
	var b strings.Builder
	render.TaskTable(&b, tasks)
	return stripANSI(b.String())
}

// --- TaskTable ---

func TestTaskTable_Empty(t *testing.T) {
	out := captureTable(nil)
	if strings.TrimSpace(out) != "" {
		t.Errorf("expected empty output for nil tasks, got %q", out)
	}
}

func TestTaskTable_SingleUntaggedTask(t *testing.T) {
	tasks := []query.TaskRow{
		{Status: "TODO", Text: "Buy milk", NotePath: "daily/2026-06-02.md"},
	}
	out := captureTable(tasks)
	if !strings.Contains(out, "TODO") {
		t.Errorf("missing TODO in output: %q", out)
	}
	if !strings.Contains(out, "Buy milk") {
		t.Errorf("missing task text in output: %q", out)
	}
}

func TestTaskTable_ShowsNotePath(t *testing.T) {
	tasks := []query.TaskRow{
		{Status: "TODO", Text: "Buy milk", NotePath: "daily/2026-06-02.md"},
	}
	out := captureTable(tasks)
	// FILE column removed; path no longer shown in plain output.
	if strings.Contains(out, "daily/2026-06-02.md") {
		t.Errorf("file path should not appear in table output: %q", out)
	}
}

func TestTaskTable_ShowsDueDate(t *testing.T) {
	tasks := []query.TaskRow{
		{Status: "TODO", Text: "Call dentist", Due: "2026-06-04", NotePath: "daily/2026-06-02.md"},
	}
	out := captureTable(tasks)
	if !strings.Contains(out, "2026-06-04") {
		t.Errorf("missing due date in output: %q", out)
	}
}

func TestTaskTable_ShowsScheduledDate(t *testing.T) {
	tasks := []query.TaskRow{
		{Status: "TODO", Text: "Write module", Scheduled: "2026-06-03", NotePath: "daily/2026-06-02.md"},
	}
	out := captureTable(tasks)
	if !strings.Contains(out, "2026-06-03") {
		t.Errorf("missing scheduled date in output: %q", out)
	}
}

func TestTaskTable_ShowsSlugs(t *testing.T) {
	tasks := []query.TaskRow{
		{Status: "TODO", Text: "Fix bug", Slugs: []string{"project-x"}, NotePath: "daily/2026-06-02.md"},
	}
	out := captureTable(tasks)
	if !strings.Contains(out, "project-x") {
		t.Errorf("missing slug in output: %q", out)
	}
}

func TestTaskTable_MultipleSlugs(t *testing.T) {
	tasks := []query.TaskRow{
		{Status: "TODO", Text: "Fix bug", Slugs: []string{"project-x", "project-y"}, NotePath: "daily/2026-06-02.md"},
	}
	out := captureTable(tasks)
	if !strings.Contains(out, "project-x") || !strings.Contains(out, "project-y") {
		t.Errorf("missing slugs in output: %q", out)
	}
}

func TestTaskTable_AllStatuses(t *testing.T) {
	tasks := []query.TaskRow{
		{Status: "TODO", Text: "Alpha", NotePath: "daily/2026-06-02.md"},
		{Status: "WAIT", Text: "Beta", NotePath: "daily/2026-06-02.md"},
		{Status: "DONE", Text: "Gamma", NotePath: "daily/2026-06-02.md"},
	}
	out := captureTable(tasks)
	for _, s := range []string{"TODO", "WAIT", "DONE", "Alpha", "Beta", "Gamma"} {
		if !strings.Contains(out, s) {
			t.Errorf("missing %q in output", s)
		}
	}
}

func TestTaskTable_EachTaskOnOwnLine(t *testing.T) {
	tasks := []query.TaskRow{
		{Status: "TODO", Text: "Alpha", NotePath: "daily/2026-06-02.md"},
		{Status: "TODO", Text: "Beta", NotePath: "daily/2026-06-02.md"},
	}
	out := captureTable(tasks)
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) < 2 {
		t.Errorf("expected at least 2 lines, got %d: %q", len(lines), out)
	}
}

func TestTaskTable_NOWStatus(t *testing.T) {
	tasks := []query.TaskRow{
		{Status: "NOW", Text: "Fix the auth module", NotePath: "daily/2026-06-02.md"},
	}
	out := captureTable(tasks)
	if !strings.Contains(out, "NOW") {
		t.Errorf("missing NOW in output: %q", out)
	}
	if !strings.Contains(out, "Fix the auth module") {
		t.Errorf("missing task text: %q", out)
	}
}

// --- Duration column ---

func TestTaskTable_ShowsDuration(t *testing.T) {
	tasks := []query.TaskRow{
		{Status: "DONE", Text: "Fix auth", Duration: "1h23m", NotePath: "daily/2026-06-02.md"},
	}
	out := captureTable(tasks)
	if !strings.Contains(out, "1h23m") {
		t.Errorf("missing duration in output: %q", out)
	}
}

func TestTaskTable_NoDurationWhenEmpty(t *testing.T) {
	tasks := []query.TaskRow{
		{Status: "TODO", Text: "Buy milk", NotePath: "daily/2026-06-02.md"},
	}
	out := captureTable(tasks)
	// Should not print empty duration column noise
	if strings.Contains(out, "0s") || strings.Contains(out, "[]") {
		t.Errorf("unexpected duration placeholder: %q", out)
	}
}
