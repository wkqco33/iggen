// Package paths resolves the per-user data directory and the template cache location.
package paths

import (
	"os"
	"path/filepath"
	"runtime"
)

// UserDataDir returns the per-user data directory for iggen without creating it.
//
//	Linux:   $XDG_DATA_HOME/iggen or ~/.local/share/iggen
//	macOS:   ~/Library/Application Support/iggen
//	Windows: %APPDATA%/iggen
//
// It falls back to the system temp directory when no home directory is resolvable.
func UserDataDir() string {
	switch runtime.GOOS {
	case "windows":
		if v := os.Getenv("APPDATA"); v != "" {
			return filepath.Join(v, "iggen")
		}
		return filepath.Join(os.TempDir(), "iggen")
	case "darwin":
		if v := os.Getenv("HOME"); v != "" {
			return filepath.Join(v, "Library", "Application Support", "iggen")
		}
		return filepath.Join(os.TempDir(), "iggen")
	default:
		if v := os.Getenv("XDG_DATA_HOME"); v != "" {
			return filepath.Join(v, "iggen")
		}
		if v := os.Getenv("HOME"); v != "" {
			return filepath.Join(v, ".local", "share", "iggen")
		}
		return filepath.Join(os.TempDir(), "iggen")
	}
}

// DefaultCachePath returns the path of the template snapshot cache file.
func DefaultCachePath() string {
	return filepath.Join(UserDataDir(), "templates.json")
}
