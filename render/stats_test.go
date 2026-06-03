package render_test

import (
	"strings"
	"testing"

	"github.com/rarrifano/gorg/query"
	"github.com/rarrifano/gorg/render"
)

func captureStats(stats query.ProjectStats) string {
	var b strings.Builder
	render.ProjectStatsBar(&b, stats)
	return stripANSI(b.String())
}

func TestProjectStatsBar_ShowsSlug(t *testing.T) {
	stats := query.ProjectStats{Slug: "project-x", Todo: 2, Done: 8, Total: 10}
	out := captureStats(stats)
	if !strings.Contains(out, "project-x") {
		t.Errorf("missing slug: %q", out)
	}
}

func TestProjectStatsBar_ShowsPercent(t *testing.T) {
	stats := query.ProjectStats{Slug: "project-x", Todo: 2, Done: 8, Total: 10}
	out := captureStats(stats)
	if !strings.Contains(out, "80%") {
		t.Errorf("missing percent: %q", out)
	}
}

func TestProjectStatsBar_ShowsCounts(t *testing.T) {
	stats := query.ProjectStats{Slug: "p", Now: 1, Todo: 2, Wait: 1, Done: 4, Total: 8}
	out := captureStats(stats)
	for _, want := range []string{"1 now", "2 todo", "1 wait", "4 done"} {
		if !strings.Contains(strings.ToLower(out), want) {
			t.Errorf("missing %q in: %q", want, out)
		}
	}
}

func TestProjectStatsBar_ProgressBarFilled(t *testing.T) {
	stats := query.ProjectStats{Slug: "p", Done: 10, Total: 10}
	out := captureStats(stats)
	if !strings.Contains(out, "100%") {
		t.Errorf("expected 100%%: %q", out)
	}
	if !strings.Contains(out, "█") {
		t.Errorf("expected filled bar: %q", out)
	}
}

func TestProjectStatsBar_EmptyProject(t *testing.T) {
	stats := query.ProjectStats{Slug: "p", Total: 0}
	out := captureStats(stats)
	if !strings.Contains(out, "0%") {
		t.Errorf("expected 0%%: %q", out)
	}
}
