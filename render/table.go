package render

import (
	"fmt"
	"io"
	"strings"

	"github.com/fatih/color"
	"github.com/rarrifano/gorg/query"
)

var (
	colorNOW  = color.New(color.FgGreen, color.Bold)
	colorTODO = color.New(color.FgCyan, color.Bold)
	colorWAIT = color.New(color.FgYellow, color.Bold)
	colorDONE = color.New(color.FgHiBlack)
	colorPath = color.New(color.FgHiBlack)
	colorSlug = color.New(color.FgBlue)
	colorDate = color.New(color.FgGreen)
	colorSched = color.New(color.FgHiBlack)
)

// TaskTable writes a formatted, colored task list to w.
func TaskTable(w io.Writer, tasks []query.TaskRow) {
	if len(tasks) == 0 {
		return
	}

	// Measure dynamic column widths.
	maxText := 0
	maxSlugs := 0
	hasScheduled := false
	hasDue := false
	hasDuration := false
	for _, t := range tasks {
		if len(t.Text) > maxText {
			maxText = len(t.Text)
		}
		s := slugString(t.Slugs)
		if len(s) > maxSlugs {
			maxSlugs = len(s)
		}
		if t.Scheduled != "" {
			hasScheduled = true
		}
		if t.Due != "" {
			hasDue = true
		}
		if t.Duration != "" {
			hasDuration = true
		}
	}

	// Ensure column widths are at least as wide as their header labels.
	if maxText < 4 {
		maxText = 4
	}
	if maxSlugs > 0 && maxSlugs < 7 {
		maxSlugs = 7
	}

	// Header row — plain dim, same widths as data columns.
	colorPath.Fprintf(w, "%-4s", "ST")
	colorPath.Fprintf(w, "  %-*s", maxText, "TASK")
	if maxSlugs > 0 {
		colorPath.Fprintf(w, "  %-*s", maxSlugs, "PROJECT")
	}
	if hasScheduled {
		colorPath.Fprintf(w, "  %-10s", "SCHED")
	}
	if hasDue {
		colorPath.Fprintf(w, "  %-10s", "DUE")
	}
	if hasDuration {
		colorPath.Fprintf(w, "  %-8s", "DURATION")
	}
	fmt.Fprintln(w)

	for _, t := range tasks {
		// Status.
		statusStr := fmt.Sprintf("%-4s", t.Status)
		switch t.Status {
		case "NOW":
			colorNOW.Fprint(w, statusStr)
		case "TODO":
			colorTODO.Fprint(w, statusStr)
		case "WAIT":
			colorWAIT.Fprint(w, statusStr)
		case "DONE":
			colorDONE.Fprint(w, statusStr)
		default:
			fmt.Fprint(w, statusStr)
		}

		// Text.
		textStr := fmt.Sprintf("  %-*s", maxText, t.Text)
		if t.Status == "DONE" {
			colorDONE.Fprint(w, textStr)
		} else {
			fmt.Fprint(w, textStr)
		}

		// Slugs.
		if maxSlugs > 0 {
			s := slugString(t.Slugs)
			colorSlug.Fprintf(w, "  %-*s", maxSlugs, s)
		}

		// Scheduled.
		if hasScheduled {
			if t.Scheduled != "" {
				colorSched.Fprintf(w, "  %-10s", t.Scheduled)
			} else {
				fmt.Fprintf(w, "  %-10s", "")
			}
		}

		// Due.
		if hasDue {
			if t.Due != "" {
				colorDate.Fprintf(w, "  %-10s", t.Due)
			} else {
				fmt.Fprintf(w, "  %-10s", "")
			}
		}

		// Duration.
		if hasDuration {
			if t.Duration != "" {
				colorSched.Fprintf(w, "  %-8s", t.Duration)
			} else {
				fmt.Fprintf(w, "  %-8s", "")
			}
		}

		// Path.
		fmt.Fprintln(w)
	}
}

func slugString(slugs []string) string {
	if len(slugs) == 0 {
		return ""
	}
	return strings.Join(slugs, " ")
}
