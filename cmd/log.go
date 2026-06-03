package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/fatih/color"
	"github.com/spf13/cobra"

	"github.com/rarrifano/gorg/parser"
	"github.com/rarrifano/gorg/query"
)

var logSince string
var logUntil string

var logCmd = &cobra.Command{
	Use:   "log [project-slug]",
	Short: "List notes mentioning a project, or all notes for the current week",
	Long: `Show daily notes in git-log style.

Without a slug: show all daily notes for the current week (Mon–Sun).
                --since / --until override the date range.
With a slug:    show all notes that mention that project (all time by default).
                --since / --until narrow the date range.`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		s, cfg, err := autoSync()
		if err != nil {
			return err
		}
		defer s.Close()

		today := time.Now().Format("2006-01-02")

		colorDate := color.New(color.FgYellow, color.Bold)
		colorStatus := map[string]*color.Color{
			"NOW":  color.New(color.FgGreen, color.Bold),
			"TODO": color.New(color.FgCyan, color.Bold),
			"WAIT": color.New(color.FgYellow, color.Bold),
			"DONE": color.New(color.FgHiBlack),
		}
		colorBody := color.New(color.FgHiBlack)
		colorSlug := color.New(color.FgHiBlack)

		var entries []query.LogEntry
		var filterSlug string

		if len(args) == 1 {
			// Slug mode: default all time; --since/--until narrow if given.
			filterSlug = args[0]
			entries, err = query.GetLog(s.DB(), filterSlug, logSince, logUntil)
			if err != nil {
				return fmt.Errorf("query log: %w", err)
			}
			if len(entries) == 0 {
				fmt.Printf("No entries found for %q.\n", filterSlug)
				return nil
			}
		} else {
			// All-notes mode: current week by default.
			from, to := currentWeek()
			if logSince != "" {
				from = logSince
			}
			if logUntil != "" {
				to = logUntil
			}
			entries, err = query.GetAllNotes(s.DB(), from, to)
			if err != nil {
				return fmt.Errorf("query notes: %w", err)
			}
			if len(entries) == 0 {
				fmt.Printf("No notes found between %s and %s.\n", from, to)
				return nil
			}
		}

		printLogEntries(os.Stdout, entries, cfg.NotesDir, filterSlug, today,
			colorDate, colorStatus, colorBody, colorSlug)
		return nil
	},
}

// statusOrder maps task status to GTD sort priority.
var statusOrder = map[string]int{"NOW": 0, "TODO": 1, "WAIT": 2, "DONE": 3}

// sortTasksGTD sorts tasks in GTD order: NOW→TODO→WAIT→DONE,
// within each group: overdue → has-due → has-scheduled → no dates (ascending).
func sortTasksGTD(tasks []parser.Task, today string) {
	sort.SliceStable(tasks, func(i, j int) bool {
		si := statusOrder[tasks[i].Status]
		sj := statusOrder[tasks[j].Status]
		if si != sj {
			return si < sj
		}
		// Within same status: sort by effective date.
		di := effectiveDate(tasks[i], today)
		dj := effectiveDate(tasks[j], today)
		if di == dj {
			return false
		}
		if di == "" {
			return false // no date sorts last
		}
		if dj == "" {
			return true
		}
		return di < dj
	})
}

// effectiveDate returns a sort key for a task: overdue dates sort first (prefix "0"),
// future due/scheduled sort next (prefix "1"), no date returns "".
func effectiveDate(t parser.Task, today string) string {
	d := t.Due
	if d == "" {
		d = t.Scheduled
	}
	if d == "" {
		return ""
	}
	if d < today {
		return "0" + d // overdue: sorts before future
	}
	return "1" + d
}

// printLogEntries renders entries in git-log style.
// filterSlug: if non-empty, only tasks with that slug are shown; if empty, all tasks shown
// and the first slug is printed inline after the task text.
func printLogEntries(
	w *os.File,
	entries []query.LogEntry,
	notesDir string,
	filterSlug string,
	today string,
	colorDate *color.Color,
	colorStatus map[string]*color.Color,
	colorBody *color.Color,
	colorSlug *color.Color,
) {
	for _, e := range entries {
		date := strings.TrimSuffix(filepath.Base(e.Path), ".md")

		raw, err := os.ReadFile(filepath.Join(notesDir, e.Path))
		if err != nil {
			continue
		}
		tasks, _ := parser.Parse(string(raw))

		// Filter tasks.
		var show []parser.Task
		for _, t := range tasks {
			if filterSlug != "" && !taskHasSlug(t, filterSlug) {
				continue
			}
			show = append(show, t)
		}
		if len(show) == 0 {
			continue
		}

		sortTasksGTD(show, today)

		colorDate.Fprintf(w, "%s\n", date)
		fmt.Fprintln(w)

		for _, t := range show {
			st := fmt.Sprintf("%-4s", t.Status)
			c, ok := colorStatus[t.Status]
			if ok {
				c.Fprintf(w, "    %s", st)
			} else {
				fmt.Fprintf(w, "    %s", st)
			}
			fmt.Fprintf(w, "  %s", t.Text)
			// In all-notes mode show first slug inline.
			if filterSlug == "" && len(t.Links) > 0 {
				colorSlug.Fprintf(w, "  · %s", t.Links[0].Slug)
			}
			fmt.Fprintln(w)
			for _, b := range t.Body {
				colorBody.Fprintf(w, "          %s\n", b)
			}
		}
		fmt.Fprintln(w)
	}
}

func taskHasSlug(t parser.Task, slug string) bool {
	for _, l := range t.Links {
		if l.Slug == slug {
			return true
		}
	}
	return false
}

func init() {
	logCmd.Flags().StringVar(&logSince, "since", "", "Start date (YYYY-MM-DD)")
	logCmd.Flags().StringVar(&logUntil, "until", "", "End date (YYYY-MM-DD)")
}
