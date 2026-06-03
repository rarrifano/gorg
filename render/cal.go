package render

import (
	"fmt"
	"io"
	"time"

	"github.com/fatih/color"
	"github.com/rarrifano/gorg/query"
)

var (
	colorCalHeader  = color.New(color.FgHiBlack)
	colorCalToday   = color.New(color.FgCyan, color.Bold)
	colorCalOverdue = color.New(color.FgRed, color.Bold)
	colorCalDue     = color.New(color.FgYellow)
	colorCalSched   = color.New(color.FgHiBlack)
	colorCalDate    = color.New(color.FgWhite, color.Bold)
)

// Cal renders a flat chronological list of tasks that have a due or scheduled
// date. Overdue tasks are printed first (red), then upcoming tasks sorted by
// effective date (due preferred, else scheduled).
func Cal(w io.Writer, today time.Time, tasks []query.TaskRow, overdue []query.TaskRow) {
	todayStr := today.Format("2006-01-02")

	if len(overdue) > 0 {
		colorCalHeader.Fprintln(w, "overdue")
		for _, t := range overdue {
			printCalRow(w, t, t.Due, "due", todayStr)
		}
		fmt.Fprintln(w)
	}

	if len(tasks) > 0 {
		colorCalHeader.Fprintln(w, "upcoming")
		for _, t := range tasks {
			date, kind := effectiveCalDate(t)
			printCalRow(w, t, date, kind, todayStr)
		}
	}

	if len(overdue) == 0 && len(tasks) == 0 {
		colorCalHeader.Fprintln(w, "no upcoming tasks with dates")
	}
}

func printCalRow(w io.Writer, t query.TaskRow, date, kind, today string) {
	// Date column.
	if date == today {
		colorCalToday.Fprintf(w, "  %s", date)
	} else if date < today {
		colorCalOverdue.Fprintf(w, "  %s", date)
	} else {
		colorCalDate.Fprintf(w, "  %s", date)
	}

	// Date kind (due / sched).
	colorCalHeader.Fprintf(w, "  %-5s", kind)

	// Status.
	printCalStatus(w, t.Status)

	// Text.
	fmt.Fprintf(w, "  %s", t.Text)

	// Extra date info (the other date if both present).
	if kind == "due" && t.Scheduled != "" {
		colorCalSched.Fprintf(w, "  sched:%s", t.Scheduled)
	}

	// Slugs.
	for _, s := range t.Slugs {
		colorSlug.Fprintf(w, "  %s", s)
	}

	fmt.Fprintln(w)
}

func printCalStatus(w io.Writer, status string) {
	switch status {
	case "NOW":
		colorNOW.Fprintf(w, "  %-4s", status)
	case "TODO":
		colorTODO.Fprintf(w, "  %-4s", status)
	case "WAIT":
		colorWAIT.Fprintf(w, "  %-4s", status)
	default:
		fmt.Fprintf(w, "  %-4s", status)
	}
}

// effectiveCalDate returns the date and kind ("due"/"sched") to sort/display by.
// Due takes priority over scheduled.
func effectiveCalDate(t query.TaskRow) (string, string) {
	if t.Due != "" {
		return t.Due, "due"
	}
	return t.Scheduled, "sched"
}
