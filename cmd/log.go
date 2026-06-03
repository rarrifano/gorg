package cmd

import (
	"fmt"
	"os"

	"github.com/fatih/color"
	"github.com/spf13/cobra"

	"github.com/rarrifano/gorg/query"
)

var logCmd = &cobra.Command{
	Use:   "log <project-slug>",
	Short: "List notes mentioning a project",
	Long:  "List daily notes that reference a project slug, in chronological order.",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		s, _, err := autoSync()
		if err != nil {
			return err
		}
		defer s.Close()

		slug := args[0]
		entries, err := query.GetLog(s.DB(), slug)
		if err != nil {
			return fmt.Errorf("query log: %w", err)
		}

		if len(entries) == 0 {
			fmt.Printf("No entries found for %q.\n", slug)
			return nil
		}

		titleColor := color.New(color.FgCyan, color.Bold)
		pathColor := color.New(color.FgHiBlack)

		for _, e := range entries {
			titleColor.Fprintf(os.Stdout, "  %s", e.Title)
			pathColor.Fprintf(os.Stdout, "  (%s)\n", e.Path)
		}
		return nil
	},
}
