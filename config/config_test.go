package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/rarrifano/gorg/config"
)

// --- Load ---

func TestLoad_Defaults(t *testing.T) {
	// No config file, no XDG overrides → defaults kick in.
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("XDG_DATA_HOME", "")

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	home, _ := os.UserHomeDir()
	wantNotesDir := filepath.Join(home, ".local", "share", "gorg")
	if cfg.NotesDir != wantNotesDir {
		t.Errorf("NotesDir = %q, want %q", cfg.NotesDir, wantNotesDir)
	}
}

func TestLoad_XDGDataHome(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("XDG_DATA_HOME", tmp)
	t.Setenv("XDG_CONFIG_HOME", "")

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := filepath.Join(tmp, "gorg")
	if cfg.NotesDir != want {
		t.Errorf("NotesDir = %q, want %q", cfg.NotesDir, want)
	}
}

func TestLoad_TomlOverridesNotesDir(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", tmp)
	t.Setenv("XDG_DATA_HOME", "")

	cfgDir := filepath.Join(tmp, "gorg")
	if err := os.MkdirAll(cfgDir, 0o755); err != nil {
		t.Fatal(err)
	}

	notesDir := filepath.Join(tmp, "mynotes")
	content := "notes_dir = \"" + notesDir + "\"\n"
	if err := os.WriteFile(filepath.Join(cfgDir, "config.toml"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.NotesDir != notesDir {
		t.Errorf("NotesDir = %q, want %q", cfg.NotesDir, notesDir)
	}
}

func TestLoad_TomlExpandsTilde(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", tmp)

	cfgDir := filepath.Join(tmp, "gorg")
	os.MkdirAll(cfgDir, 0o755)
	os.WriteFile(filepath.Join(cfgDir, "config.toml"), []byte("notes_dir = \"~/notes\"\n"), 0o644)

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	home, _ := os.UserHomeDir()
	want := filepath.Join(home, "notes")
	if cfg.NotesDir != want {
		t.Errorf("NotesDir = %q, want %q", cfg.NotesDir, want)
	}
}

func TestLoad_InvalidToml(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", tmp)

	cfgDir := filepath.Join(tmp, "gorg")
	os.MkdirAll(cfgDir, 0o755)
	os.WriteFile(filepath.Join(cfgDir, "config.toml"), []byte("not valid toml ][[\n"), 0o644)

	_, err := config.Load()
	if err == nil {
		t.Error("expected error for invalid toml, got nil")
	}
}

// --- DBPath ---

func TestDBPath(t *testing.T) {
	cfg := &config.Config{NotesDir: "/home/user/notes"}
	got := config.DBPath(cfg)
	want := "/home/user/notes/.gorg/index.db"
	if got != want {
		t.Errorf("DBPath = %q, want %q", got, want)
	}
}

// --- EditorCmd ---

func TestEditorCmd_ConfigField(t *testing.T) {
	cfg := &config.Config{Editor: "emacs"}
	if got := config.EditorCmd(cfg); got != "emacs" {
		t.Errorf("EditorCmd = %q, want %q", got, "emacs")
	}
}

func TestEditorCmd_EnvEDITOR(t *testing.T) {
	t.Setenv("EDITOR", "nano")
	t.Setenv("VISUAL", "")
	cfg := &config.Config{}
	if got := config.EditorCmd(cfg); got != "nano" {
		t.Errorf("EditorCmd = %q, want %q", got, "nano")
	}
}

func TestEditorCmd_EnvVISUAL(t *testing.T) {
	t.Setenv("EDITOR", "")
	t.Setenv("VISUAL", "vim")
	cfg := &config.Config{}
	if got := config.EditorCmd(cfg); got != "vim" {
		t.Errorf("EditorCmd = %q, want %q", got, "vim")
	}
}

func TestEditorCmd_FallbackVI(t *testing.T) {
	t.Setenv("EDITOR", "")
	t.Setenv("VISUAL", "")
	cfg := &config.Config{}
	if got := config.EditorCmd(cfg); got != "vi" {
		t.Errorf("EditorCmd = %q, want %q", got, "vi")
	}
}

func TestEditorCmd_ConfigTakesPrecedenceOverEnv(t *testing.T) {
	t.Setenv("EDITOR", "nano")
	cfg := &config.Config{Editor: "emacs"}
	if got := config.EditorCmd(cfg); got != "emacs" {
		t.Errorf("EditorCmd = %q, want %q", got, "emacs")
	}
}
