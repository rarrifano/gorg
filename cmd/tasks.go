package cmd

import (
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"

	"golang.org/x/term"

	"github.com/rarrifano/gorg/query"
	"github.com/rarrifano/gorg/render"
	"github.com/rarrifano/gorg/tui"
)

var flagDone bool
var flagNow bool
var flagEdit bool

var tasksCmd = &cobra.Command{
	Use:   "tasks [project-slug]",
	Short: "List tasks",
	Long: `List tasks sorted by GTD priority: NOW → TODO → WAIT → DONE.

Within each group tasks are ordered: overdue → has due date → has scheduled
date → undated (ascending by date within each tier).

Default view shows all open tasks (NOW, TODO, WAIT) plus tasks completed
today (DONE with done: = today). Pass a project slug to restrict output to
that project.

Flags:
  --now   Only NOW (active) tasks
  --done  Only DONE tasks completed this Mon–Sun week
  --edit  Open the interactive TUI picker (requires a TTY)

In the TUI: n=NOW  t=TODO  w=WAIT  d/Enter=DONE  s=scheduled  D=due
            r=remove dates  ?=help  q/Esc=quit`,
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if flagEdit && !term.IsTerminal(int(os.Stdout.Fd())) {
			return fmt.Errorf("--edit requires a terminal")
		}

		s, cfg, err := autoSync()
		if err != nil {
			return err
		}
		defer s.Close()

		slug := ""
		if len(args) == 1 {
			slug = args[0]
		}

		filter := query.FilterDefault
		doneFrom, doneTo := "", ""
		if flagNow {
			filter = query.FilterNow
		} else if flagDone {
			filter = query.FilterDone
			doneFrom, doneTo = currentWeek()
		}

		today := time.Now().Format("2006-01-02")
		tasks, err := query.GetTasks(s.DB(), slug, today, doneFrom, doneTo, filter)
		if err != nil {
			return fmt.Errorf("query tasks: %w", err)
		}

		if flagEdit {
			return tui.Run(tasks, cfg.NotesDir, today, os.Stderr)
		}

		if len(tasks) == 0 {
			fmt.Println("No tasks found.")
			return nil
		}
		render.TaskTable(os.Stdout, tasks)
		return nil
	},
}

func init() {
	tasksCmd.Flags().BoolVar(&flagDone, "done", false, "Show completed tasks for the current week")
	tasksCmd.Flags().BoolVar(&flagNow, "now", false, "Show only NOW (active) tasks")
	tasksCmd.Flags().BoolVar(&flagEdit, "edit", false, "Open interactive TUI (requires a terminal)")
}
