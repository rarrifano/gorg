package cmd

import (
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/rarrifano/gorg/query"
	"github.com/rarrifano/gorg/render"
)

var calCmd = &cobra.Command{
	Use:   "cal [project-slug]",
	Short: "Show tasks with due or scheduled dates",
	Long: `List all tasks that have a due or scheduled date, sorted chronologically.

Overdue tasks (due date in the past, not DONE) are shown first in red.
Upcoming tasks follow in date order. Due date takes priority over scheduled
date when both are present.

Pass an optional project slug to restrict output to that project:

  gorg cal project-x`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		s, _, err := autoSync()
		if err != nil {
			return err
		}
		defer s.Close()

		slug := ""
		if len(args) == 1 {
			slug = args[0]
		}

		today := time.Now()
		todayStr := today.Format("2006-01-02")

		overdue, err := query.GetOverdue(s.DB(), slug, todayStr)
		if err != nil {
			return fmt.Errorf("query overdue: %w", err)
		}

		tasks, err := query.GetCalData(s.DB(), slug, todayStr, "9999-12-31")
		if err != nil {
			return fmt.Errorf("query cal: %w", err)
		}

		render.Cal(os.Stdout, today, tasks, overdue)
		return nil
	},
}
