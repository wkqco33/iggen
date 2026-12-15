package detect

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func makeTree(t *testing.T, files []string) string {
	t.Helper()
	dir := t.TempDir()
	for _, rel := range files {
		path := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", path, err)
		}
		if err := os.WriteFile(path, nil, 0o644); err != nil {
			t.Fatalf("write %s: %v", path, err)
		}
	}
	return dir
}

func TestExtensionMap(t *testing.T) {
	m := ExtensionMap()
	want := map[string]string{
		"cpp": "c++", "cc": "c++", "hpp": "c++", "c": "c", "h": "c",
		"rs": "rust", "go": "go", "java": "java", "py": "python",
		"ts": "node", "js": "node", "cmake": "cmake", "tf": "terraform",
		"sh": "linux", "ps1": "windows",
	}
	for ext, template := range want {
		if got := m[ext]; got != template {
			t.Errorf("extension_map[%q] = %q, want %q", ext, got, template)
		}
	}
	if _, ok := m["xyz"]; ok {
		t.Error("unknown extension must not be mapped")
	}
	if _, ok := m[""]; ok {
		t.Error("empty extension must not be mapped")
	}
}

func TestDetectLanguages(t *testing.T) {
	dir := makeTree(t, []string{"src/main.cpp", "src/util.rs", "app.py", "README.md"})
	langs := DetectLanguages(dir)

	want := []string{"c++", "python", "rust"}
	if !slices.Equal(langs, want) {
		t.Fatalf("DetectLanguages = %v, want %v", langs, want)
	}
}

func TestDetectSkipsBuildDirs(t *testing.T) {
	dir := makeTree(t, []string{
		"build/out.cpp", "node_modules/x.js", ".git/config", "src/main.go",
	})
	langs := DetectLanguages(dir)

	want := []string{"go"}
	if !slices.Equal(langs, want) {
		t.Fatalf("DetectLanguages = %v, want %v", langs, want)
	}
}

func TestDetectSkipsDependencyAndIDEDirs(t *testing.T) {
	dir := makeTree(t, []string{
		"vcpkg_installed/x64/include/dep.hpp",
		"cmake-build-debug/generated.go",
		".venv/lib/mod.py",
		"src/main.cpp",
	})
	langs := DetectLanguages(dir)

	want := []string{"c++"}
	if !slices.Equal(langs, want) {
		t.Fatalf("DetectLanguages = %v, want %v", langs, want)
	}
}

func TestFileExtension(t *testing.T) {
	if got := FileExtension("src/MAIN.CPP"); got != "cpp" {
		t.Errorf("FileExtension = %q, want cpp", got)
	}
	if got := FileExtension("README"); got != "" {
		t.Errorf("FileExtension = %q, want empty", got)
	}
}
