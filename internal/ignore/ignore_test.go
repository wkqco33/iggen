package ignore

import (
	"sort"
	"testing"
)

// The detector and the project scanner share this list. IsIgnoredDirectory binary-searches
// it, so a broken ordering would fail silently.
func TestListIsSortedAndUnique(t *testing.T) {
	if !sort.StringsAreSorted(IgnoredDirectoryNames) {
		t.Fatal("IgnoredDirectoryNames must stay sorted")
	}
	for i := 1; i < len(IgnoredDirectoryNames); i++ {
		if IgnoredDirectoryNames[i] == IgnoredDirectoryNames[i-1] {
			t.Fatalf("duplicate directory name: %q", IgnoredDirectoryNames[i])
		}
	}
}

func TestIsIgnoredDirectory(t *testing.T) {
	ignored := []string{
		"node_modules", "vcpkg_installed", "build", ".venv", ".git", "__pycache__", "CMakeFiles",
	}
	for _, name := range ignored {
		if !IsIgnoredDirectory(name) {
			t.Errorf("IsIgnoredDirectory(%q) = false, want true", name)
		}
	}

	allowed := []string{"src", "include", "", "build-scripts"}
	for _, name := range allowed {
		if IsIgnoredDirectory(name) {
			t.Errorf("IsIgnoredDirectory(%q) = true, want false", name)
		}
	}
}

func TestIsCMakeBuildDirectory(t *testing.T) {
	if !IsCMakeBuildDirectory("cmake-build-debug") || !IsCMakeBuildDirectory("cmake-build-release") {
		t.Error("cmake-build-* directories must be ignored")
	}
	if IsCMakeBuildDirectory("cmake") || IsCMakeBuildDirectory("build") {
		t.Error("non cmake-build-* directories must not be ignored")
	}
}

func TestIsHiddenDirectory(t *testing.T) {
	if !IsHiddenDirectory(".github") || !IsHiddenDirectory(".git") {
		t.Error("dot directories must be hidden")
	}
	if IsHiddenDirectory("src") || IsHiddenDirectory("") {
		t.Error("non dot directories must not be hidden")
	}
}
