package query_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/rarrifano/gorg/index"
	"github.com/rarrifano/gorg/query"
	"github.com/rarrifano/gorg/store"
)

// setupIndexed creates a temp notes dir, writes files, runs Sync, and returns
// a ready store. Caller must not close the store (cleanup registered via t).
func setupIndexed(t *testing.T, files map[string]string) (*store.Store, string) {
	t.Helper()
	tmp := t.TempDir()
	s, err := store.Open(filepath.Join(tmp, ".gorg", "index.db"))
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	t.Cleanup(func() { s.Close() })

	for name, content := range files {
		full := filepath.Join(tmp, name)
		os.MkdirAll(filepath.Dir(full), 0o755)
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}

	if err := index.Sync(s, tmp); err != nil {
		t.Fatalf("index.Sync: %v", err)
	}
	return s, tmp
}

// --- GetTasks sort order (GTD) ---

func TestGetTasks_Sort_TODOBeforeWAIT(t *testing.T) {
	s, _ := setupIndexed(t, map[string]string{
		"daily/2026-06-02.md": "# 2026-06-02\n\nWAIT Blocked task\nTODO Actionable task\n",
	})
	tasks, err := query.GetTasks(s.DB(), "", "2026-06-02", "", "", query.FilterDefault)
	if err != nil {
		t.Fatalf("GetTasks: %v", err)
	}
	if len(tasks) != 2 {
		t.Fatalf("expected 2 tasks, got %d", len(tasks))
	}
	if tasks[0].Status != "TODO" {
		t.Errorf("expected TODO first, got %q", tasks[0].Status)
	}
}

func TestGetTasks_Sort_OverdueFirst(t *testing.T) {
	s, _ := setupIndexed(t, map[string]string{
		"daily/2026-06-02.md": "# 2026-06-02\n\n" +
			"TODO No date task\n" +
			"TODO Future task [due: 2099-01-01]\n" +
			"TODO Overdue task [due: 2020-01-01]\n",
	})
	tasks, err := query.GetTasks(s.DB(), "", "2026-06-02", "", "", query.FilterDefault)
	if err != nil {
		t.Fatalf("GetTasks: %v", err)
	}
	if len(tasks) != 3 {
		t.Fatalf("expected 3 tasks, got %d", len(tasks))
	}
	if tasks[0].Text != "Overdue task" {
		t.Errorf("expected overdue first, got %q", tasks[0].Text)
	}
}

func TestGetTasks_Sort_DueSoonBeforeNoDue(t *testing.T) {
	s, _ := setupIndexed(t, map[string]string{
		"daily/2026-06-02.md": "# 2026-06-02\n\n" +
			"TODO No date task\n" +
			"TODO Due soon [due: 2099-06-10]\n",
	})
	tasks, err := query.GetTasks(s.DB(), "", "2026-06-02", "", "", query.FilterDefault)
	if err != nil {
		t.Fatalf("GetTasks: %v", err)
	}
	if len(tasks) != 2 {
		t.Fatalf("expected 2 tasks, got %d", len(tasks))
	}
	if tasks[0].Text != "Due soon" {
		t.Errorf("expected due-date task first, got %q", tasks[0].Text)
	}
}

func TestGetTasks_Sort_ScheduledBeforeNoDue(t *testing.T) {
	s, _ := setupIndexed(t, map[string]string{
		"daily/2026-06-02.md": "# 2026-06-02\n\n" +
			"TODO No date task\n" +
			"TODO Scheduled task [scheduled: 2099-06-03]\n",
	})
	tasks, err := query.GetTasks(s.DB(), "", "2026-06-02", "", "", query.FilterDefault)
	if err != nil {
		t.Fatalf("GetTasks: %v", err)
	}
	if len(tasks) != 2 {
		t.Fatalf("expected 2 tasks, got %d", len(tasks))
	}
	if tasks[0].Text != "Scheduled task" {
		t.Errorf("expected scheduled task first, got %q", tasks[0].Text)
	}
}

func TestGetTasks_Sort_DoneAlwaysLast(t *testing.T) {
	s, _ := setupIndexed(t, map[string]string{
		"daily/2026-06-02.md": "# 2026-06-02\n\n" +
			"DONE Completed task [done: 2026-06-02]\n" +
			"WAIT Waiting task\n" +
			"TODO Active task\n",
	})
	tasks, err := query.GetTasks(s.DB(), "", "2026-06-02", "", "", query.FilterDefault)
	if err != nil {
		t.Fatalf("GetTasks: %v", err)
	}
	if len(tasks) != 3 {
		t.Fatalf("expected 3 tasks, got %d", len(tasks))
	}
	if tasks[len(tasks)-1].Status != "DONE" {
		t.Errorf("expected DONE last, got %q", tasks[len(tasks)-1].Status)
	}
}

func TestGetTasks_Sort_DueDateAscendingWithinStatus(t *testing.T) {
	s, _ := setupIndexed(t, map[string]string{
		"daily/2026-06-02.md": "# 2026-06-02\n\n" +
			"TODO Later task [due: 2099-06-20]\n" +
			"TODO Earlier task [due: 2099-06-10]\n",
	})
	tasks, err := query.GetTasks(s.DB(), "", "2026-06-02", "", "", query.FilterDefault)
	if err != nil {
		t.Fatalf("GetTasks: %v", err)
	}
	if len(tasks) != 2 {
		t.Fatalf("expected 2 tasks, got %d", len(tasks))
	}
	if tasks[0].Text != "Earlier task" {
		t.Errorf("expected earlier due date first, got %q", tasks[0].Text)
	}
}

func TestGetTasks_Sort_WAITGroupedAfterTODO(t *testing.T) {
	s, _ := setupIndexed(t, map[string]string{
		"daily/2026-06-02.md": "# 2026-06-02\n\n" +
			"WAIT Blocked with due [due: 2020-01-01]\n" +
			"TODO Active no date\n",
	})
	tasks, err := query.GetTasks(s.DB(), "", "2026-06-02", "", "", query.FilterDefault)
	if err != nil {
		t.Fatalf("GetTasks: %v", err)
	}
	if len(tasks) != 2 {
		t.Fatalf("expected 2 tasks, got %d", len(tasks))
	}
	// TODO with no date must come before WAIT even when WAIT is overdue.
	if tasks[0].Status != "TODO" {
		t.Errorf("TODO should precede WAIT regardless of dates, got %q first", tasks[0].Status)
	}
}

// --- GetTasks DONE scoping ---

func TestGetTasks_Default_ShowsDoneTodayOnly(t *testing.T) {
	// Default (includeDone=false): DONE task with done_at=today appears;
	// DONE task with done_at=yesterday or no done_at does NOT appear.
	today := "2026-06-02"
	s, _ := setupIndexed(t, map[string]string{
		"daily/2026-06-01.md": "# 2026-06-01\n\nDONE Old task [done: 2026-06-01]\n",
		"daily/2026-06-02.md": "# 2026-06-02\n\nDONE Today task [done: 2026-06-02]\nTODO Active\n",
	})
	tasks, err := query.GetTasks(s.DB(), "", today, "", "", query.FilterDefault)
	if err != nil {
		t.Fatalf("GetTasks: %v", err)
	}
	var doneTexts []string
	for _, task := range tasks {
		if task.Status == "DONE" {
			doneTexts = append(doneTexts, task.Text)
		}
	}
	if len(doneTexts) != 1 || doneTexts[0] != "Today task" {
		t.Errorf("expected only today's DONE task, got %v", doneTexts)
	}
}

func TestGetTasks_Default_HidesDoneWithNoDoneAt(t *testing.T) {
	// DONE tasks without [done:] marker (done_at=NULL) must not appear in default view.
	s, _ := setupIndexed(t, map[string]string{
		"daily/2026-06-01.md": "# 2026-06-01\n\nDONE Some old task\n",
	})
	tasks, err := query.GetTasks(s.DB(), "", "2026-06-02", "", "", query.FilterDefault)
	if err != nil {
		t.Fatalf("GetTasks: %v", err)
	}
	for _, task := range tasks {
		if task.Status == "DONE" {
			t.Errorf("DONE task without done_at should not appear in default view: %q", task.Text)
		}
	}
}

func TestGetTasks_IncludeDone_ShowsAllTime(t *testing.T) {
	// FilterDone (--done flag): all DONE tasks in a wide date range appear.
	s, _ := setupIndexed(t, map[string]string{
		"daily/2026-06-01.md": "# 2026-06-01\n\nDONE Old task [done: 2026-06-01]\n",
		"daily/2026-06-02.md": "# 2026-06-02\n\nDONE New task [done: 2026-06-02]\nTODO Active\n",
	})
	tasks, err := query.GetTasks(s.DB(), "", "2026-06-02", "0001-01-01", "9999-12-31", query.FilterDone)
	if err != nil {
		t.Fatalf("GetTasks: %v", err)
	}
	var doneCount int
	for _, task := range tasks {
		if task.Status == "DONE" {
			doneCount++
		}
	}
	if doneCount != 2 {
		t.Errorf("expected 2 DONE tasks with FilterDone all-time, got %d", doneCount)
	}
}

func TestGetTasks_Done_WithSlug_AllTime(t *testing.T) {
	// FilterDone with project slug: DONE tasks for that project regardless of date.
	s, _ := setupIndexed(t, map[string]string{
		"daily/2026-06-01.md": "# 2026-06-01\n\nDONE Old done task [[project-x]] [done: 2026-06-01]\n",
		"daily/2026-06-02.md": "# 2026-06-02\n\nTODO Active [[project-x]]\n",
	})
	tasks, err := query.GetTasks(s.DB(), "project-x", "2026-06-02", "0001-01-01", "9999-12-31", query.FilterDone)
	if err != nil {
		t.Fatalf("GetTasks: %v", err)
	}
	var doneCount int
	for _, task := range tasks {
		if task.Status == "DONE" {
			doneCount++
		}
	}
	if doneCount != 1 {
		t.Errorf("expected 1 DONE task from all time when slug given, got %d", doneCount)
	}
}

// --- GetTasks ---

func TestGetTasks_ReturnsAllOpenTasks(t *testing.T) {
	s, _ := setupIndexed(t, map[string]string{
		"daily/2026-06-02.md": "# 2026-06-02\n\nTODO Buy milk\nWAIT Call dentist\nDONE Old thing\n",
	})

	tasks, err := query.GetTasks(s.DB(), "", "2026-06-02", "", "", query.FilterDefault)
	if err != nil {
		t.Fatalf("GetTasks: %v", err)
	}
	if len(tasks) != 2 {
		t.Errorf("expected 2 open tasks (TODO+WAIT), got %d", len(tasks))
	}
}

func TestGetTasks_IncludeDone(t *testing.T) {
	s, _ := setupIndexed(t, map[string]string{
		"daily/2026-06-02.md": "# 2026-06-02\n\nTODO Buy milk\nDONE Old thing [done: 2026-06-02]\n",
	})

	tasks, err := query.GetTasks(s.DB(), "", "2026-06-02", "", "", query.FilterDefault)
	if err != nil {
		t.Fatalf("GetTasks: %v", err)
	}
	if len(tasks) != 2 {
		t.Errorf("expected 2 tasks with done_at=today, got %d", len(tasks))
	}
}

func TestGetTasks_FilterBySlug(t *testing.T) {
	s, _ := setupIndexed(t, map[string]string{
		"daily/2026-06-02.md": "# 2026-06-02\n\nTODO Fix bug [[project-x]]\nTODO Buy milk\n",
	})

	tasks, err := query.GetTasks(s.DB(), "project-x", "2026-06-02", "", "", query.FilterDefault)
	if err != nil {
		t.Fatalf("GetTasks: %v", err)
	}
	if len(tasks) != 1 {
		t.Errorf("expected 1 task for project-x, got %d", len(tasks))
	}
	if tasks[0].Text != "Fix bug" {
		t.Errorf("text = %q, want 'Fix bug'", tasks[0].Text)
	}
}

func TestGetTasks_InheritedScope(t *testing.T) {
	s, _ := setupIndexed(t, map[string]string{
		"daily/2026-06-02.md": "# 2026-06-02\n\n- TODO [[project-x]]\n  - TODO Start project\n  - WAIT Get approval\n",
	})

	tasks, err := query.GetTasks(s.DB(), "project-x", "2026-06-02", "", "", query.FilterDefault)
	if err != nil {
		t.Fatalf("GetTasks: %v", err)
	}
	if len(tasks) != 2 {
		t.Errorf("expected 2 tasks via inherited scope, got %d", len(tasks))
	}
}

func TestGetTasks_HasDatesInResult(t *testing.T) {
	s, _ := setupIndexed(t, map[string]string{
		"daily/2026-06-02.md": "# 2026-06-02\n\nTODO Write module [scheduled: 2026-06-03] [due: 2026-06-07] [[project-x]]\n",
	})

	tasks, err := query.GetTasks(s.DB(), "", "2026-06-02", "", "", query.FilterDefault)
	if err != nil {
		t.Fatalf("GetTasks: %v", err)
	}
	if len(tasks) != 1 {
		t.Fatalf("expected 1 task, got %d", len(tasks))
	}
	if tasks[0].Scheduled != "2026-06-03" {
		t.Errorf("scheduled = %q", tasks[0].Scheduled)
	}
	if tasks[0].Due != "2026-06-07" {
		t.Errorf("due = %q", tasks[0].Due)
	}
}

func TestGetTasks_HasNotePath(t *testing.T) {
	s, _ := setupIndexed(t, map[string]string{
		"daily/2026-06-02.md": "# 2026-06-02\n\nTODO Buy milk\n",
	})

	tasks, err := query.GetTasks(s.DB(), "", "2026-06-02", "", "", query.FilterDefault)
	if err != nil {
		t.Fatalf("GetTasks: %v", err)
	}
	if tasks[0].NotePath != "daily/2026-06-02.md" {
		t.Errorf("NotePath = %q", tasks[0].NotePath)
	}
}

func TestGetTasks_HasSlugs(t *testing.T) {
	s, _ := setupIndexed(t, map[string]string{
		"daily/2026-06-02.md": "# 2026-06-02\n\nTODO Fix bug [[project-x]]\n",
	})

	tasks, err := query.GetTasks(s.DB(), "", "2026-06-02", "", "", query.FilterDefault)
	if err != nil {
		t.Fatalf("GetTasks: %v", err)
	}
	if len(tasks[0].Slugs) == 0 || tasks[0].Slugs[0] != "project-x" {
		t.Errorf("Slugs = %v", tasks[0].Slugs)
	}
}

// --- GetLog ---

func TestGetLog_ReturnsNotesWithSlug(t *testing.T) {
	s, _ := setupIndexed(t, map[string]string{
		"daily/2026-06-01.md": "# 2026-06-01\n\nWorked on [[project-x]] today.\n",
		"daily/2026-06-02.md": "# 2026-06-02\n\nNothing related to project-x.\n",
	})

	entries, err := query.GetLog(s.DB(), "project-x", "", "")
	if err != nil {
		t.Fatalf("GetLog: %v", err)
	}
	if len(entries) != 1 {
		t.Errorf("expected 1 log entry, got %d", len(entries))
	}
	if entries[0].Path != "daily/2026-06-01.md" {
		t.Errorf("path = %q", entries[0].Path)
	}
}

func TestGetLog_ChronologicalOrder(t *testing.T) {
	s, _ := setupIndexed(t, map[string]string{
		"daily/2026-06-03.md": "# 2026-06-03\n\nSee [[project-x]].\n",
		"daily/2026-06-01.md": "# 2026-06-01\n\nSee [[project-x]].\n",
		"daily/2026-06-02.md": "# 2026-06-02\n\nSee [[project-x]].\n",
	})

	entries, err := query.GetLog(s.DB(), "project-x", "", "")
	if err != nil {
		t.Fatalf("GetLog: %v", err)
	}
	if len(entries) != 3 {
		t.Fatalf("expected 3 entries, got %d", len(entries))
	}
	if entries[0].Path > entries[1].Path || entries[1].Path > entries[2].Path {
		t.Errorf("not in chronological order: %v", []string{entries[0].Path, entries[1].Path, entries[2].Path})
	}
}

func TestGetLog_EmptyWhenNoMatch(t *testing.T) {
	s, _ := setupIndexed(t, map[string]string{
		"daily/2026-06-01.md": "# 2026-06-01\n\nNothing here.\n",
	})

	entries, err := query.GetLog(s.DB(), "project-x", "", "")
	if err != nil {
		t.Fatalf("GetLog: %v", err)
	}
	if len(entries) != 0 {
		t.Errorf("expected 0 entries, got %d", len(entries))
	}
}

// --- GetCalData ---

func TestGetCalData_ReturnsTasksInRange(t *testing.T) {
	s, _ := setupIndexed(t, map[string]string{
		"daily/2026-06-02.md": "# 2026-06-02\n\nTODO Call dentist [due: 2026-06-04]\nTODO Far future [due: 2026-12-01]\n",
	})

	tasks, err := query.GetCalData(s.DB(), "", "2026-06-01", "2026-06-07")
	if err != nil {
		t.Fatalf("GetCalData: %v", err)
	}
	if len(tasks) != 1 {
		t.Errorf("expected 1 task in range, got %d", len(tasks))
	}
	if tasks[0].Due != "2026-06-04" {
		t.Errorf("due = %q", tasks[0].Due)
	}
}

func TestGetCalData_IncludesScheduled(t *testing.T) {
	s, _ := setupIndexed(t, map[string]string{
		"daily/2026-06-02.md": "# 2026-06-02\n\nTODO Write module [scheduled: 2026-06-03] [due: 2026-06-10]\n",
	})

	tasks, err := query.GetCalData(s.DB(), "", "2026-06-01", "2026-06-07")
	if err != nil {
		t.Fatalf("GetCalData: %v", err)
	}
	// Task has scheduled within range — should appear.
	if len(tasks) != 1 {
		t.Errorf("expected 1 task (scheduled in range), got %d", len(tasks))
	}
}

func TestGetCalData_OverdueTasks(t *testing.T) {
	s, _ := setupIndexed(t, map[string]string{
		"daily/2026-05-01.md": "# 2026-05-01\n\nTODO Overdue task [due: 2026-05-15]\n",
	})

	// Query for overdue: from="" to=today means no upper bound applied —
	// use GetOverdue instead.
	tasks, err := query.GetOverdue(s.DB(), "", "2026-06-02")
	if err != nil {
		t.Fatalf("GetOverdue: %v", err)
	}
	if len(tasks) != 1 {
		t.Errorf("expected 1 overdue task, got %d", len(tasks))
	}
}

// --- NOW status ---

func TestGetTasks_NOWAppearsInResults(t *testing.T) {
	s, _ := setupIndexed(t, map[string]string{
		"daily/2026-06-02.md": "# 2026-06-02\n\nNOW Fix the auth module\nTODO Buy milk\n",
	})
	tasks, err := query.GetTasks(s.DB(), "", "2026-06-02", "", "", query.FilterDefault)
	if err != nil {
		t.Fatalf("GetTasks: %v", err)
	}
	if len(tasks) != 2 {
		t.Fatalf("expected 2 tasks, got %d", len(tasks))
	}
}

func TestGetTasks_Sort_NOWFirst(t *testing.T) {
	s, _ := setupIndexed(t, map[string]string{
		"daily/2026-06-02.md": "# 2026-06-02\n\n" +
			"TODO Overdue task [due: 2020-01-01]\n" +
			"WAIT Blocked task\n" +
			"NOW  Active task\n",
	})
	tasks, err := query.GetTasks(s.DB(), "", "2026-06-02", "", "", query.FilterDefault)
	if err != nil {
		t.Fatalf("GetTasks: %v", err)
	}
	if len(tasks) != 3 {
		t.Fatalf("expected 3 tasks, got %d", len(tasks))
	}
	if tasks[0].Status != "NOW" {
		t.Errorf("NOW must be first, got %q", tasks[0].Status)
	}
}

func TestGetTasks_Sort_NOWBeforeOverdue(t *testing.T) {
	s, _ := setupIndexed(t, map[string]string{
		"daily/2026-06-02.md": "# 2026-06-02\n\n" +
			"TODO Overdue task [due: 2020-01-01]\n" +
			"NOW  Active task\n",
	})
	tasks, err := query.GetTasks(s.DB(), "", "2026-06-02", "", "", query.FilterDefault)
	if err != nil {
		t.Fatalf("GetTasks: %v", err)
	}
	if tasks[0].Status != "NOW" {
		t.Errorf("NOW must beat overdue TODO, got %q first", tasks[0].Status)
	}
}

func TestGetTasks_Sort_MultipleNOWSortedByDate(t *testing.T) {
	s, _ := setupIndexed(t, map[string]string{
		"daily/2026-06-02.md": "# 2026-06-02\n\n" +
			"NOW Later NOW [due: 2099-06-20]\n" +
			"NOW Earlier NOW [due: 2099-06-10]\n",
	})
	tasks, err := query.GetTasks(s.DB(), "", "2026-06-02", "", "", query.FilterDefault)
	if err != nil {
		t.Fatalf("GetTasks: %v", err)
	}
	if tasks[0].Text != "Earlier NOW" {
		t.Errorf("earlier due date should come first within NOW, got %q", tasks[0].Text)
	}
}

func TestGetTasks_Sort_NOWBeforeWAITAndDONE(t *testing.T) {
	s, _ := setupIndexed(t, map[string]string{
		"daily/2026-06-02.md": "# 2026-06-02\n\n" +
			"WAIT Blocked\n" +
			"NOW  Active\n" +
			"DONE Completed [done: 2026-06-02]\n",
	})
	tasks, err := query.GetTasks(s.DB(), "", "2026-06-02", "", "", query.FilterDefault)
	if err != nil {
		t.Fatalf("GetTasks: %v", err)
	}
	if tasks[0].Status != "NOW" {
		t.Errorf("NOW must be first, got %q", tasks[0].Status)
	}
	if tasks[len(tasks)-1].Status != "DONE" {
		t.Errorf("DONE must be last, got %q", tasks[len(tasks)-1].Status)
	}
}

// --- --now flag ---

func TestGetTasks_NowFlag_OnlyNOWTasks(t *testing.T) {
	s, _ := setupIndexed(t, map[string]string{
		"daily/2026-06-02.md": "# 2026-06-02\n\nNOW Fix auth\nTODO Buy milk\nWAIT Blocked\n",
	})
	tasks, err := query.GetTasks(s.DB(), "", "2026-06-02", "", "", query.FilterNow)
	if err != nil {
		t.Fatalf("GetTasks: %v", err)
	}
	for _, task := range tasks {
		if task.Status != "NOW" {
			t.Errorf("--now should only return NOW tasks, got %q", task.Status)
		}
	}
	if len(tasks) != 1 {
		t.Errorf("expected 1 NOW task, got %d", len(tasks))
	}
}

func TestGetTasks_NowFlag_EmptyWhenNoNOW(t *testing.T) {
	s, _ := setupIndexed(t, map[string]string{
		"daily/2026-06-02.md": "# 2026-06-02\n\nTODO Buy milk\nWAIT Blocked\n",
	})
	tasks, err := query.GetTasks(s.DB(), "", "2026-06-02", "", "", query.FilterNow)
	if err != nil {
		t.Fatalf("GetTasks: %v", err)
	}
	if len(tasks) != 0 {
		t.Errorf("expected 0 tasks, got %d", len(tasks))
	}
}

func TestGetTasks_NowFlag_WithSlug(t *testing.T) {
	s, _ := setupIndexed(t, map[string]string{
		"daily/2026-06-02.md": "# 2026-06-02\n\nNOW Fix auth [[project-x]]\nNOW Unrelated\n",
	})
	tasks, err := query.GetTasks(s.DB(), "project-x", "2026-06-02", "", "", query.FilterNow)
	if err != nil {
		t.Fatalf("GetTasks: %v", err)
	}
	if len(tasks) != 1 {
		t.Errorf("expected 1 NOW task for project-x, got %d", len(tasks))
	}
	if tasks[0].Text != "Fix auth" {
		t.Errorf("text = %q", tasks[0].Text)
	}
}

func TestGetTasks_DefaultFilter_IncludesNOW(t *testing.T) {
	s, _ := setupIndexed(t, map[string]string{
		"daily/2026-06-02.md": "# 2026-06-02\n\nNOW Fix auth\nTODO Buy milk\n",
	})
	tasks, err := query.GetTasks(s.DB(), "", "2026-06-02", "", "", query.FilterDefault)
	if err != nil {
		t.Fatalf("GetTasks: %v", err)
	}
	if len(tasks) != 2 {
		t.Errorf("expected 2 tasks with default filter, got %d", len(tasks))
	}
}

// --- GetProjectStats ---

func TestGetProjectStats_Counts(t *testing.T) {
	s, _ := setupIndexed(t, map[string]string{
		"daily/2026-06-01.md": "# 2026-06-01\n\n" +
			"NOW  Fix auth [[project-x]]\n" +
			"TODO Write tests [[project-x]]\n" +
			"WAIT Get approval [[project-x]]\n" +
			"DONE Deploy [[project-x]]\n" +
			"DONE Setup repo [[project-x]]\n",
	})
	stats, err := query.GetProjectStats(s.DB(), "project-x")
	if err != nil {
		t.Fatalf("GetProjectStats: %v", err)
	}
	if stats.Now != 1 {
		t.Errorf("Now = %d, want 1", stats.Now)
	}
	if stats.Todo != 1 {
		t.Errorf("Todo = %d, want 1", stats.Todo)
	}
	if stats.Wait != 1 {
		t.Errorf("Wait = %d, want 1", stats.Wait)
	}
	if stats.Done != 2 {
		t.Errorf("Done = %d, want 2", stats.Done)
	}
	if stats.Total != 5 {
		t.Errorf("Total = %d, want 5", stats.Total)
	}
}

func TestGetProjectStats_PercentComplete(t *testing.T) {
	s, _ := setupIndexed(t, map[string]string{
		"daily/2026-06-01.md": "# 2026-06-01\n\n" +
			"TODO Alpha [[project-x]]\n" +
			"TODO Beta [[project-x]]\n" +
			"DONE Gamma [[project-x]]\n" +
			"DONE Delta [[project-x]]\n",
	})
	stats, err := query.GetProjectStats(s.DB(), "project-x")
	if err != nil {
		t.Fatalf("GetProjectStats: %v", err)
	}
	if stats.Percent() != 50 {
		t.Errorf("Percent = %d, want 50", stats.Percent())
	}
}

func TestGetProjectStats_EmptyProject(t *testing.T) {
	s, _ := setupIndexed(t, map[string]string{
		"daily/2026-06-01.md": "# 2026-06-01\n\nTODO Unrelated\n",
	})
	stats, err := query.GetProjectStats(s.DB(), "project-x")
	if err != nil {
		t.Fatalf("GetProjectStats: %v", err)
	}
	if stats.Total != 0 {
		t.Errorf("Total = %d, want 0", stats.Total)
	}
	if stats.Percent() != 0 {
		t.Errorf("Percent = %d, want 0", stats.Percent())
	}
}

// --- TaskRow new fields ---

func TestGetTasks_LineNumberInResult(t *testing.T) {
	s, _ := setupIndexed(t, map[string]string{
		"daily/2026-06-02.md": "# 2026-06-02\n\nTODO Buy milk\n",
	})
	tasks, err := query.GetTasks(s.DB(), "", "2026-06-02", "", "", query.FilterDefault)
	if err != nil {
		t.Fatalf("GetTasks: %v", err)
	}
	if tasks[0].LineNumber == 0 {
		t.Errorf("expected non-zero LineNumber")
	}
}

func TestGetTasks_StartedAtInResult(t *testing.T) {
	s, _ := setupIndexed(t, map[string]string{
		"daily/2026-06-02.md": "# 2026-06-02\n\nNOW Fix auth [started: 2026-06-02T14:30]\n",
	})
	tasks, err := query.GetTasks(s.DB(), "", "2026-06-02", "", "", query.FilterDefault)
	if err != nil {
		t.Fatalf("GetTasks: %v", err)
	}
	if tasks[0].StartedAt != "2026-06-02T14:30" {
		t.Errorf("StartedAt = %q", tasks[0].StartedAt)
	}
}

func TestGetTasks_DurationInResult(t *testing.T) {
	s, _ := setupIndexed(t, map[string]string{
		"daily/2026-06-02.md": "# 2026-06-02\n\nDONE Fix auth [duration: 1h23m] [done: 2026-06-02]\n",
	})
	tasks, err := query.GetTasks(s.DB(), "", "2026-06-02", "", "", query.FilterDefault)
	if err != nil {
		t.Fatalf("GetTasks: %v", err)
	}
	if tasks[0].Duration != "1h23m" {
		t.Errorf("Duration = %q", tasks[0].Duration)
	}
}
