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
	Use:   "cal",
	Short: "Show tasks with due or scheduled dates",
	Long:  "List all tasks that have a due or scheduled date, sorted chronologically.\nOverdue tasks are shown first in red; upcoming tasks follow in date order.",
	RunE: func(cmd *cobra.Command, args []string) error {
		s, _, err := autoSync()
		if err != nil {
			return err
		}
		defer s.Close()

		today := time.Now()
		todayStr := today.Format("2006-01-02")

		overdue, err := query.GetOverdue(s.DB(), todayStr)
		if err != nil {
			return fmt.Errorf("query overdue: %w", err)
		}

		// Fetch all tasks with any date, no window restriction.
		tasks, err := query.GetCalData(s.DB(), todayStr, "9999-12-31")
		if err != nil {
			return fmt.Errorf("query cal: %w", err)
		}

		render.Cal(os.Stdout, today, tasks, overdue)
		return nil
	},
}
