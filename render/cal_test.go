package render_test

import (
	"strings"
	"testing"
	"time"

	"github.com/rarrifano/gorg/query"
	"github.com/rarrifano/gorg/render"
)

func captureCal(today time.Time, tasks, overdue []query.TaskRow) string {
	var b strings.Builder
	render.Cal(&b, today, tasks, overdue)
	return stripANSI(b.String())
}

func TestCal_EmptyShowsNoUpcoming(t *testing.T) {
	today := time.Date(2026, 6, 2, 0, 0, 0, 0, time.UTC)
	out := captureCal(today, nil, nil)
	if !strings.Contains(out, "no upcoming") {
		t.Errorf("expected empty state message, got: %q", out)
	}
}

func TestCal_ShowsOverdueSectionFirst(t *testing.T) {
	today := time.Date(2026, 6, 2, 0, 0, 0, 0, time.UTC)
	overdue := []query.TaskRow{
		{Status: "TODO", Text: "Submit invoice", Due: "2026-05-30"},
	}
	tasks := []query.TaskRow{
		{Status: "TODO", Text: "Write tests", Due: "2026-06-05"},
	}
	out := captureCal(today, tasks, overdue)
	idxOverdue := strings.Index(out, "Submit invoice")
	idxUpcoming := strings.Index(out, "Write tests")
	if idxOverdue < 0 {
		t.Errorf("missing overdue task: %q", out)
	}
	if idxUpcoming < 0 {
		t.Errorf("missing upcoming task: %q", out)
	}
	if idxOverdue > idxUpcoming {
		t.Errorf("overdue should appear before upcoming tasks")
	}
}

func TestCal_TasksSortedChronologically(t *testing.T) {
	today := time.Date(2026, 6, 2, 0, 0, 0, 0, time.UTC)
	// GetCalData returns tasks already sorted by date from SQL; render preserves order.
	tasks := []query.TaskRow{
		{Status: "TODO", Text: "First task", Due: "2026-06-03"},
		{Status: "TODO", Text: "Second task", Due: "2026-06-10"},
	}
	out := captureCal(today, tasks, nil)
	idxFirst := strings.Index(out, "First task")
	idxSecond := strings.Index(out, "Second task")
	if idxFirst < 0 || idxSecond < 0 {
		t.Fatalf("missing tasks in output: %q", out)
	}
	if idxFirst > idxSecond {
		t.Errorf("tasks not in chronological order")
	}
}

func TestCal_ShowsDueDate(t *testing.T) {
	today := time.Date(2026, 6, 2, 0, 0, 0, 0, time.UTC)
	tasks := []query.TaskRow{
		{Status: "TODO", Text: "Call dentist", Due: "2026-06-05"},
	}
	out := captureCal(today, tasks, nil)
	if !strings.Contains(out, "2026-06-05") {
		t.Errorf("missing due date: %q", out)
	}
	if !strings.Contains(out, "due") {
		t.Errorf("missing 'due' kind label: %q", out)
	}
}

func TestCal_ShowsScheduledDate(t *testing.T) {
	today := time.Date(2026, 6, 2, 0, 0, 0, 0, time.UTC)
	tasks := []query.TaskRow{
		{Status: "TODO", Text: "Write module", Scheduled: "2026-06-04"},
	}
	out := captureCal(today, tasks, nil)
	if !strings.Contains(out, "2026-06-04") {
		t.Errorf("missing scheduled date: %q", out)
	}
	if !strings.Contains(out, "sched") {
		t.Errorf("missing 'sched' kind label: %q", out)
	}
}

func TestCal_DuePriorityOverScheduled(t *testing.T) {
	today := time.Date(2026, 6, 2, 0, 0, 0, 0, time.UTC)
	tasks := []query.TaskRow{
		{Status: "TODO", Text: "Both dates", Due: "2026-06-07", Scheduled: "2026-06-05"},
	}
	out := captureCal(today, tasks, nil)
	// Should be sorted by due (2026-06-07), and show sched as extra info.
	if !strings.Contains(out, "2026-06-07") {
		t.Errorf("missing due date: %q", out)
	}
	if !strings.Contains(out, "sched:2026-06-05") {
		t.Errorf("missing extra sched info: %q", out)
	}
}

func TestCal_OverdueHeader(t *testing.T) {
	today := time.Date(2026, 6, 2, 0, 0, 0, 0, time.UTC)
	overdue := []query.TaskRow{
		{Status: "WAIT", Text: "Old task", Due: "2026-05-01"},
	}
	out := captureCal(today, nil, overdue)
	if !strings.Contains(out, "overdue") {
		t.Errorf("missing 'overdue' header: %q", out)
	}
}

func TestCal_UpcomingHeader(t *testing.T) {
	today := time.Date(2026, 6, 2, 0, 0, 0, 0, time.UTC)
	tasks := []query.TaskRow{
		{Status: "TODO", Text: "Future task", Due: "2026-06-10"},
	}
	out := captureCal(today, tasks, nil)
	if !strings.Contains(out, "upcoming") {
		t.Errorf("missing 'upcoming' header: %q", out)
	}
}

func TestCal_ShowsSlugs(t *testing.T) {
	today := time.Date(2026, 6, 2, 0, 0, 0, 0, time.UTC)
	tasks := []query.TaskRow{
		{Status: "TODO", Text: "Ship it", Due: "2026-06-06", Slugs: []string{"project-x"}},
	}
	out := captureCal(today, tasks, nil)
	if !strings.Contains(out, "project-x") {
		t.Errorf("missing slug in cal output: %q", out)
	}
}
