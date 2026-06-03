package parser_test

import (
	"testing"

	"github.com/rarrifano/gorg/parser"
)

// --- helpers ---

func slugs(links []parser.TaskLink) []string {
	out := make([]string, len(links))
	for i, l := range links {
		out[i] = l.Slug
	}
	return out
}

func containsSlug(links []parser.TaskLink, slug string) bool {
	for _, l := range links {
		if l.Slug == slug {
			return true
		}
	}
	return false
}

// --- standalone tasks ---

func TestParse_StandaloneUntaggedTODO(t *testing.T) {
	tasks, _ := parser.Parse("TODO Buy milk\n")
	if len(tasks) != 1 {
		t.Fatalf("expected 1 task, got %d", len(tasks))
	}
	if tasks[0].Status != "TODO" {
		t.Errorf("status = %q, want TODO", tasks[0].Status)
	}
	if tasks[0].Text != "Buy milk" {
		t.Errorf("text = %q, want 'Buy milk'", tasks[0].Text)
	}
	if len(tasks[0].Links) != 0 {
		t.Errorf("expected no links, got %v", tasks[0].Links)
	}
}

func TestParse_ListItemTODO(t *testing.T) {
	tasks, _ := parser.Parse("- TODO Call dentist\n")
	if len(tasks) != 1 {
		t.Fatalf("expected 1 task, got %d", len(tasks))
	}
	if tasks[0].Text != "Call dentist" {
		t.Errorf("text = %q", tasks[0].Text)
	}
}

func TestParse_AllStatuses(t *testing.T) {
	input := "TODO Alpha\nDONE Beta\nWAIT Gamma\n"
	tasks, _ := parser.Parse(input)
	if len(tasks) != 3 {
		t.Fatalf("expected 3 tasks, got %d", len(tasks))
	}
	if tasks[0].Status != "TODO" || tasks[1].Status != "DONE" || tasks[2].Status != "WAIT" {
		t.Errorf("statuses: %v", []string{tasks[0].Status, tasks[1].Status, tasks[2].Status})
	}
}

// --- due / scheduled extraction ---

func TestParse_DueDate(t *testing.T) {
	tasks, _ := parser.Parse("TODO Call dentist [due: 2026-06-04]\n")
	if tasks[0].Due != "2026-06-04" {
		t.Errorf("due = %q, want 2026-06-04", tasks[0].Due)
	}
	if tasks[0].Text != "Call dentist" {
		t.Errorf("text = %q, want 'Call dentist'", tasks[0].Text)
	}
}

func TestParse_ScheduledDate(t *testing.T) {
	tasks, _ := parser.Parse("TODO Write module [scheduled: 2026-06-03]\n")
	if tasks[0].Scheduled != "2026-06-03" {
		t.Errorf("scheduled = %q, want 2026-06-03", tasks[0].Scheduled)
	}
	if tasks[0].Text != "Write module" {
		t.Errorf("text = %q, want 'Write module'", tasks[0].Text)
	}
}

func TestParse_BothDates(t *testing.T) {
	tasks, _ := parser.Parse("TODO Write module [scheduled: 2026-06-03] [due: 2026-06-07]\n")
	if tasks[0].Scheduled != "2026-06-03" {
		t.Errorf("scheduled = %q", tasks[0].Scheduled)
	}
	if tasks[0].Due != "2026-06-07" {
		t.Errorf("due = %q", tasks[0].Due)
	}
	if tasks[0].Text != "Write module" {
		t.Errorf("text = %q, want 'Write module'", tasks[0].Text)
	}
}

// --- inline wikilinks ---

func TestParse_InlineWikilink(t *testing.T) {
	tasks, _ := parser.Parse("TODO Fix bug [[project-x]]\n")
	if !containsSlug(tasks[0].Links, "project-x") {
		t.Errorf("expected project-x in links, got %v", slugs(tasks[0].Links))
	}
	if tasks[0].Text != "Fix bug" {
		t.Errorf("text = %q, want 'Fix bug'", tasks[0].Text)
	}
}

func TestParse_WikilinkSlugNormalized(t *testing.T) {
	tasks, _ := parser.Parse("TODO Fix bug [[Project X]]\n")
	if !containsSlug(tasks[0].Links, "project-x") {
		t.Errorf("expected 'project-x' after normalization, got %v", slugs(tasks[0].Links))
	}
}

// --- scope header + inheritance ---

func TestParse_ScopeHeader_NotATask(t *testing.T) {
	input := "- TODO [[project-x]]\n  - TODO Child task\n"
	tasks, _ := parser.Parse(input)
	// Only child should be a task, not the scope header.
	if len(tasks) != 1 {
		t.Fatalf("expected 1 task, got %d: %v", len(tasks), tasks)
	}
	if tasks[0].Text != "Child task" {
		t.Errorf("text = %q, want 'Child task'", tasks[0].Text)
	}
}

func TestParse_ScopeInheritance(t *testing.T) {
	input := "- TODO [[project-x]]\n  - TODO Child task\n"
	tasks, _ := parser.Parse(input)
	if !containsSlug(tasks[0].Links, "project-x") {
		t.Errorf("child should inherit project-x, got %v", slugs(tasks[0].Links))
	}
}

func TestParse_ScopeInheritance_Unlimited_Depth(t *testing.T) {
	input := "- TODO [[project-x]]\n  - TODO Depth1\n    - TODO Depth2\n      - TODO Depth3\n"
	tasks, _ := parser.Parse(input)
	if len(tasks) != 3 {
		t.Fatalf("expected 3 tasks, got %d", len(tasks))
	}
	for _, task := range tasks {
		if !containsSlug(task.Links, "project-x") {
			t.Errorf("task %q missing project-x inheritance", task.Text)
		}
	}
}

func TestParse_ScopeCloses_OnDedent(t *testing.T) {
	input := "- TODO [[project-x]]\n  - TODO Inside scope\n- TODO Outside scope\n"
	tasks, _ := parser.Parse(input)
	if len(tasks) != 2 {
		t.Fatalf("expected 2 tasks, got %d", len(tasks))
	}
	// First task inherits scope.
	if !containsSlug(tasks[0].Links, "project-x") {
		t.Errorf("first task should have project-x")
	}
	// Second task is outside scope.
	if containsSlug(tasks[1].Links, "project-x") {
		t.Errorf("second task should NOT have project-x")
	}
}

func TestParse_AdditiveLinks(t *testing.T) {
	// Task inside a scope AND with its own inline wikilink.
	input := "- TODO [[project-x]]\n  - TODO Do thing [[project-y]]\n"
	tasks, _ := parser.Parse(input)
	if !containsSlug(tasks[0].Links, "project-x") {
		t.Errorf("missing inherited project-x")
	}
	if !containsSlug(tasks[0].Links, "project-y") {
		t.Errorf("missing explicit project-y")
	}
}

func TestParse_RegularTaskWithWikilink_PropagatesSlugToChildren(t *testing.T) {
	// A task with extra text beyond the wikilink is NOT a scope header,
	// but it must still propagate its slug to deeper-indented children.
	input := "- TODO Some [[proj]]\n  - TODO Some Other\n"
	tasks, _ := parser.Parse(input)
	if len(tasks) != 2 {
		t.Fatalf("expected 2 tasks, got %d", len(tasks))
	}
	if tasks[0].Text != "Some" {
		t.Errorf("parent text = %q, want 'Some'", tasks[0].Text)
	}
	if !containsSlug(tasks[1].Links, "proj") {
		t.Errorf("child should inherit proj from parent task, got %v", slugs(tasks[1].Links))
	}
}

func TestParse_RegularTaskWithWikilink_ChildOutsideScopeGetsNothing(t *testing.T) {
	// After dedent, the scope must close — sibling at same indent should NOT inherit.
	input := "- TODO Some [[proj]]\n  - TODO Child\n- TODO Sibling\n"
	tasks, _ := parser.Parse(input)
	if len(tasks) != 3 {
		t.Fatalf("expected 3 tasks, got %d", len(tasks))
	}
	if !containsSlug(tasks[1].Links, "proj") {
		t.Errorf("child should inherit proj, got %v", slugs(tasks[1].Links))
	}
	if containsSlug(tasks[2].Links, "proj") {
		t.Errorf("sibling at same indent must NOT inherit proj")
	}
}

func TestParse_MultipleScopes(t *testing.T) {
	input := "- TODO [[alpha]]\n  - TODO Task A\n- TODO [[beta]]\n  - TODO Task B\n"
	tasks, _ := parser.Parse(input)
	if len(tasks) != 2 {
		t.Fatalf("expected 2 tasks, got %d", len(tasks))
	}
	if !containsSlug(tasks[0].Links, "alpha") || containsSlug(tasks[0].Links, "beta") {
		t.Errorf("Task A should only have alpha: %v", slugs(tasks[0].Links))
	}
	if !containsSlug(tasks[1].Links, "beta") || containsSlug(tasks[1].Links, "alpha") {
		t.Errorf("Task B should only have beta: %v", slugs(tasks[1].Links))
	}
}

// --- wikilinks (note-level) ---

func TestParse_WikilinksInNonTaskLines(t *testing.T) {
	input := "Worked on [[project-x]] today.\nAlso touched [[project-y]].\n"
	_, wikilinks := parser.Parse(input)
	found := make(map[string]bool)
	for _, w := range wikilinks {
		found[w] = true
	}
	if !found["project-x"] {
		t.Error("expected project-x in wikilinks")
	}
	if !found["project-y"] {
		t.Error("expected project-y in wikilinks")
	}
}

func TestParse_WikilinksDeduped(t *testing.T) {
	input := "See [[project-x]] and also [[project-x]] again.\n"
	_, wikilinks := parser.Parse(input)
	count := 0
	for _, w := range wikilinks {
		if w == "project-x" {
			count++
		}
	}
	if count != 1 {
		t.Errorf("expected project-x once, got %d", count)
	}
}

// --- edge cases ---

func TestParse_EmptyInput(t *testing.T) {
	tasks, wikilinks := parser.Parse("")
	if len(tasks) != 0 {
		t.Errorf("expected no tasks, got %d", len(tasks))
	}
	if len(wikilinks) != 0 {
		t.Errorf("expected no wikilinks, got %d", len(wikilinks))
	}
}

func TestParse_NonTaskLines_Ignored(t *testing.T) {
	input := "# 2026-06-02\n\nJust a regular paragraph.\n\n- a list item without keyword\n"
	tasks, _ := parser.Parse(input)
	if len(tasks) != 0 {
		t.Errorf("expected no tasks, got %d", len(tasks))
	}
}

func TestParse_TextStrippedClean(t *testing.T) {
	// Text field must not contain wikilinks or date brackets.
	tasks, _ := parser.Parse("TODO Write module [[project-x]] [scheduled: 2026-06-03] [due: 2026-06-07]\n")
	want := "Write module"
	if tasks[0].Text != want {
		t.Errorf("text = %q, want %q", tasks[0].Text, want)
	}
}

// --- NOW status ---

func TestParse_NOWStatus(t *testing.T) {
	tasks, _ := parser.Parse("NOW Fix the auth module\n")
	if len(tasks) != 1 {
		t.Fatalf("expected 1 task, got %d", len(tasks))
	}
	if tasks[0].Status != "NOW" {
		t.Errorf("status = %q, want NOW", tasks[0].Status)
	}
	if tasks[0].Text != "Fix the auth module" {
		t.Errorf("text = %q", tasks[0].Text)
	}
}

func TestParse_NOWAsListItem(t *testing.T) {
	tasks, _ := parser.Parse("- NOW Fix the auth module\n")
	if len(tasks) != 1 {
		t.Fatalf("expected 1 task, got %d", len(tasks))
	}
	if tasks[0].Status != "NOW" {
		t.Errorf("status = %q, want NOW", tasks[0].Status)
	}
}

func TestParse_NOWInheritsScope(t *testing.T) {
	input := "- TODO [[project-x]]\n  - NOW Fix the auth module\n"
	tasks, _ := parser.Parse(input)
	if len(tasks) != 1 {
		t.Fatalf("expected 1 task, got %d", len(tasks))
	}
	if tasks[0].Status != "NOW" {
		t.Errorf("status = %q, want NOW", tasks[0].Status)
	}
	if !containsSlug(tasks[0].Links, "project-x") {
		t.Errorf("NOW task should inherit scope slug")
	}
}

func TestParse_NOWWithDueDate(t *testing.T) {
	tasks, _ := parser.Parse("NOW Fix auth [due: 2026-06-07]\n")
	if tasks[0].Due != "2026-06-07" {
		t.Errorf("due = %q", tasks[0].Due)
	}
	if tasks[0].Text != "Fix auth" {
		t.Errorf("text = %q", tasks[0].Text)
	}
}

// --- line_number, [started:], [duration:] ---

func TestParse_LineNumberCaptured(t *testing.T) {
	input := "# 2026-06-02\n\nTODO Buy milk\nTODO Call dentist\n"
	tasks, _ := parser.Parse(input)
	if len(tasks) != 2 {
		t.Fatalf("expected 2 tasks, got %d", len(tasks))
	}
	// "TODO Buy milk" is on line 3 (0-indexed: 2), "TODO Call dentist" on line 4 (0-indexed: 3)
	if tasks[0].LineNumber != 2 {
		t.Errorf("LineNumber = %d, want 2", tasks[0].LineNumber)
	}
	if tasks[1].LineNumber != 3 {
		t.Errorf("LineNumber = %d, want 3", tasks[1].LineNumber)
	}
}

func TestParse_StartedAt(t *testing.T) {
	tasks, _ := parser.Parse("NOW Fix auth [started: 2026-06-02T14:30]\n")
	if tasks[0].StartedAt != "2026-06-02T14:30" {
		t.Errorf("StartedAt = %q", tasks[0].StartedAt)
	}
	if tasks[0].Text != "Fix auth" {
		t.Errorf("text = %q, want 'Fix auth'", tasks[0].Text)
	}
}

func TestParse_Duration(t *testing.T) {
	tasks, _ := parser.Parse("DONE Fix auth [duration: 1h23m]\n")
	if tasks[0].Duration != "1h23m" {
		t.Errorf("Duration = %q", tasks[0].Duration)
	}
	if tasks[0].Text != "Fix auth" {
		t.Errorf("text = %q, want 'Fix auth'", tasks[0].Text)
	}
}

func TestParse_StartedAtStrippedFromText(t *testing.T) {
	tasks, _ := parser.Parse("NOW Fix auth [[project-x]] [started: 2026-06-02T14:30] [due: 2026-06-07]\n")
	want := "Fix auth"
	if tasks[0].Text != want {
		t.Errorf("text = %q, want %q", tasks[0].Text, want)
	}
	if tasks[0].StartedAt != "2026-06-02T14:30" {
		t.Errorf("StartedAt = %q", tasks[0].StartedAt)
	}
	if tasks[0].Due != "2026-06-07" {
		t.Errorf("Due = %q", tasks[0].Due)
	}
}

func TestParse_DurationStrippedFromText(t *testing.T) {
	tasks, _ := parser.Parse("DONE Fix auth [duration: 2h05m] [[project-x]]\n")
	want := "Fix auth"
	if tasks[0].Text != want {
		t.Errorf("text = %q, want %q", tasks[0].Text, want)
	}
	if tasks[0].Duration != "2h05m" {
		t.Errorf("Duration = %q", tasks[0].Duration)
	}
}
