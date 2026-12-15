package paths

import (
	"path/filepath"
	"testing"
)

func TestUserDataDirIsAbsolute(t *testing.T) {
	dir := UserDataDir()
	if dir == "" {
		t.Fatal("UserDataDir returned an empty path")
	}
	if !filepath.IsAbs(dir) {
		t.Fatalf("UserDataDir = %q, want an absolute path", dir)
	}

	cache := DefaultCachePath()
	if cache != filepath.Join(dir, "templates.json") {
		t.Fatalf("DefaultCachePath = %q, want %q", cache, filepath.Join(dir, "templates.json"))
	}
	if filepath.Base(cache) != "templates.json" {
		t.Fatalf("cache file name = %q, want templates.json", filepath.Base(cache))
	}
}
