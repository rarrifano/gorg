package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"

	"github.com/rarrifano/gorg/config"
	"github.com/rarrifano/gorg/index"
	"github.com/rarrifano/gorg/store"
)

var rootCmd = &cobra.Command{
	Use:     "gorg",
	Short:   "GTD notes in plain markdown",
	Long: `gorg is an editor-agnostic GTD tool for the terminal.

Notes are plain Markdown files stored in ~/.local/share/gorg/daily/.
A local SQLite index (never the source of truth) powers fast task queries.

Running bare gorg opens (or creates) today's daily note in $EDITOR.

Task syntax in notes:

  NOW  Description [[project]] [started: 2026-06-03T09:00]
  TODO Description [[project]] [due: 2026-06-07] [scheduled: 2026-06-05]
  WAIT Description [[project]] [due: 2026-06-05]
  DONE Description [[project]] [duration: 1h23m] [done: 2026-06-03]

Project links use [[wikilink]] syntax. A line whose only content is [[slug]]
acts as a scope header: all indented children inherit that project.`,
	Version: version,
	RunE: func(cmd *cobra.Command, args []string) error {
		return openDaily()
	},
}

// version is injected by main via SetVersion.
var version = "dev"

// SetVersion is called from main to pass in the build-time version string.
func SetVersion(v string) { version = v; rootCmd.Version = v }

// RootCmd returns the root cobra command (used by the gendoc generator).
func RootCmd() *cobra.Command { return rootCmd }

// Execute is the entry point called from main.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.AddCommand(tasksCmd)
	rootCmd.AddCommand(logCmd)
	rootCmd.AddCommand(calCmd)
	rootCmd.AddCommand(syncCmd)
}

// openDaily creates (if needed) and opens today's daily note.
func openDaily() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("config: %w", err)
	}

	today := time.Now().Format("2006-01-02")
	dailyDir := filepath.Join(cfg.NotesDir, "daily")
	if err := os.MkdirAll(dailyDir, 0o755); err != nil {
		return fmt.Errorf("create daily dir: %w", err)
	}

	notePath := filepath.Join(dailyDir, today+".md")
	if _, err := os.Stat(notePath); os.IsNotExist(err) {
		content := "# " + today + "\n\n"
		if err := os.WriteFile(notePath, []byte(content), 0o644); err != nil {
			return fmt.Errorf("create daily note: %w", err)
		}
	}

	editor := config.EditorCmd(cfg)
	c := exec.Command(editor, notePath)
	c.Stdin = os.Stdin
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr
	return c.Run()
}

// autoSync runs the incremental index sync before any command that reads data.
func autoSync() (*store.Store, *config.Config, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, nil, fmt.Errorf("config: %w", err)
	}

	dbPath := config.DBPath(cfg)
	s, err := store.Open(dbPath)
	if err != nil {
		return nil, nil, fmt.Errorf("store: %w", err)
	}

	if err := index.Sync(s, cfg.NotesDir); err != nil {
		s.Close()
		return nil, nil, fmt.Errorf("index sync: %w", err)
	}

	return s, cfg, nil
}
