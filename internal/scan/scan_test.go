package scan

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func createFixture(t *testing.T) string {
	t.Helper()
	base := t.TempDir()
	for _, dir := range []string{"src", "include", "build/temp", ".git/objects", "node_modules/pkg"} {
		if err := os.MkdirAll(filepath.Join(base, filepath.FromSlash(dir)), 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", dir, err)
		}
	}
	files := map[string]string{
		"CMakeLists.txt":            "cmake_minimum_required(VERSION 3.20)\n",
		".env":                      "API_KEY=123\n",
		"src/main.cpp":              "int main() {}\n",
		"src/utils.cpp":             "void util() {}\n",
		"include/utils.hpp":         "#pragma once\n",
		"build/temp/artifact.o":     "binary\n",
		".git/objects/commit.txt":   "git\n",
		"node_modules/pkg/index.js": "console.log();\n",
	}
	for rel, content := range files {
		path := filepath.Join(base, filepath.FromSlash(rel))
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatalf("write %s: %v", rel, err)
		}
	}
	return base
}

func TestScannerIgnoresBlacklistedDirectories(t *testing.T) {
	base := createFixture(t)
	ctx := ScanProjectContext(base)

	for _, rel := range ctx.SampleFileTree {
		for _, banned := range []string{".git", "build", "node_modules"} {
			if strings.Contains(rel, banned) {
				t.Errorf("sample tree must not contain %q: %q", banned, rel)
			}
		}
	}
	if _, ok := ctx.ExtensionCounts[".o"]; ok {
		t.Error("files under build/ must not be counted")
	}
	if _, ok := ctx.ExtensionCounts[".js"]; ok {
		t.Error("files under node_modules/ must not be counted")
	}
}

func TestScannerDetectsBuildAndConfigFiles(t *testing.T) {
	base := createFixture(t)
	ctx := ScanProjectContext(base)

	if !slices.Contains(ctx.DetectedBuildFiles, "CMakeLists.txt") {
		t.Errorf("CMakeLists.txt not detected: %v", ctx.DetectedBuildFiles)
	}
	if !slices.Contains(ctx.DetectedBuildFiles, ".env") {
		t.Errorf(".env not detected: %v", ctx.DetectedBuildFiles)
	}
}

func TestScannerExtensionCounts(t *testing.T) {
	base := createFixture(t)
	ctx := ScanProjectContext(base)

	if got := ctx.ExtensionCounts[".cpp"]; got != 2 {
		t.Errorf(".cpp count = %d, want 2", got)
	}
	if got := ctx.ExtensionCounts[".hpp"]; got != 1 {
		t.Errorf(".hpp count = %d, want 1", got)
	}
}
