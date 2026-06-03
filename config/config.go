package config

import (
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

type Config struct {
	NotesDir string `toml:"notes_dir"`
	Editor   string `toml:"editor"`
}

// Load reads config.toml from XDG_CONFIG_HOME/gorg/, applying defaults.
func Load() (*Config, error) {
	cfg := &Config{}

	cfgPath := filepath.Join(configDir(), "config.toml")
	if _, err := os.Stat(cfgPath); err == nil {
		if _, err := toml.DecodeFile(cfgPath, cfg); err != nil {
			return nil, err
		}
	}

	if cfg.NotesDir == "" {
		cfg.NotesDir = filepath.Join(dataDir(), "gorg")
	} else {
		cfg.NotesDir = expandHome(cfg.NotesDir)
	}

	return cfg, nil
}

// DBPath returns the path to the SQLite index database.
func DBPath(cfg *Config) string {
	return filepath.Join(cfg.NotesDir, ".gorg", "index.db")
}

// EditorCmd returns the editor to use, following the fallback chain:
// config.toml editor → $EDITOR → $VISUAL → vi
func EditorCmd(cfg *Config) string {
	if cfg.Editor != "" {
		return cfg.Editor
	}
	if e := os.Getenv("EDITOR"); e != "" {
		return e
	}
	if e := os.Getenv("VISUAL"); e != "" {
		return e
	}
	return "vi"
}

func configDir() string {
	if d := os.Getenv("XDG_CONFIG_HOME"); d != "" {
		return filepath.Join(d, "gorg")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "gorg")
}

func dataDir() string {
	if d := os.Getenv("XDG_DATA_HOME"); d != "" {
		return d
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".local", "share")
}

func expandHome(path string) string {
	if len(path) >= 2 && path[:2] == "~/" {
		home, _ := os.UserHomeDir()
		return filepath.Join(home, path[2:])
	}
	return path
}
