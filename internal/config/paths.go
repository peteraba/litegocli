package config

import (
	"os"
	"path/filepath"
)

// AppName is used when constructing XDG paths.
const AppName = "litegocli"

// ConfigDir returns the XDG configuration directory for litegocli, creating it on
// demand.
func ConfigDir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		// Fallback: ~/.config
		home, herr := os.UserHomeDir()
		if herr != nil {
			return "", err
		}
		base = filepath.Join(home, ".config")
	}
	dir := filepath.Join(base, AppName)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return dir, nil
}

// DefaultConfigPath returns ~/.config/litegocli/config.
func DefaultConfigPath() (string, error) {
	dir, err := ConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "config"), nil
}

// HistoryPath returns ~/.config/litegocli/history.
func HistoryPath() (string, error) {
	dir, err := ConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "history"), nil
}
