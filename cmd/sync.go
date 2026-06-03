package cmd

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/rarrifano/gorg/config"
	"github.com/rarrifano/gorg/index"
	"github.com/rarrifano/gorg/store"
)

var syncCmd = &cobra.Command{
	Use:   "sync",
	Short: "Rebuild the task index",
	Long:  "Walk all markdown files and rebuild the SQLite task index.\nRuns automatically before every command; use this only to force a full reindex after external edits.",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return fmt.Errorf("config: %w", err)
		}

		dbPath := config.DBPath(cfg)
		s, err := store.Open(dbPath)
		if err != nil {
			return fmt.Errorf("store: %w", err)
		}
		defer s.Close()

		start := time.Now()
		count := index.SyncCount(s, cfg.NotesDir)
		elapsed := time.Since(start)

		fmt.Printf("  Indexed %d file(s) in %dms\n", count, elapsed.Milliseconds())
		return nil
	},
}
