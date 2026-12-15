// Package scan collects the project context that is sent to the LLM when
// refining a .gitignore file.
package scan

import (
	"io/fs"
	"path/filepath"
	"sort"
	"strings"

	"github.com/wkqco33/iggen/internal/ignore"
)

const (
	// MaxDepth bounds how deep the scanner descends below the root.
	MaxDepth = 4
	// MaxTreeEntries caps how many relative paths are included in the sample tree.
	MaxTreeEntries = 60
)

// ProjectContext is the project summary handed to the LLM.
type ProjectContext struct {
	RootDir            string
	DetectedBuildFiles []string
	SampleFileTree     []string
	ExtensionCounts    map[string]int
}

var knownBuildFiles = map[string]struct{}{
	"CMakeLists.txt":    {},
	"CMakePresets.json": {},
	"Makefile":          {},
	"package.json":      {},
	"package-lock.json": {},
	"yarn.lock":         {},
	"pnpm-lock.yaml":    {},
	"Cargo.toml":        {},
	"Cargo.lock":        {},
	"go.mod":            {},
	"go.sum":            {},
	"pom.xml":           {},
	"build.gradle":      {},
	"settings.gradle":   {},
	"requirements.txt":  {},
	"pyproject.toml":    {},
	"Pipfile":           {},
	"setup.py":          {},
	"Gemfile":           {},
	"composer.json":     {},
	".env":              {},
	".env.example":      {},
	".env.local":        {},
}

// IsKnownBuildFile reports whether name is a recognized build or config file.
func IsKnownBuildFile(name string) bool {
	_, ok := knownBuildFiles[name]
	return ok
}

// ScanProjectContext walks root and collects build files, extension counts and a
// sample file tree. Ignored directories and trees deeper than MaxDepth are skipped.
func ScanProjectContext(root string) ProjectContext {
	ctx := ProjectContext{RootDir: root, ExtensionCounts: map[string]int{}}

	_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			if d != nil && d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		rel, relErr := filepath.Rel(root, path)
		if relErr != nil {
			rel = path
		}
		depth := pathDepth(rel)

		if d.IsDir() {
			if path == root {
				return nil
			}
			name := d.Name()
			if ignore.IsIgnoredDirectory(name) || ignore.IsCMakeBuildDirectory(name) ||
				depth >= MaxDepth {
				return fs.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() {
			return nil
		}

		name := d.Name()
		if IsKnownBuildFile(name) {
			ctx.DetectedBuildFiles = append(ctx.DetectedBuildFiles, name)
		}
		if ext := strings.ToLower(filepath.Ext(name)); ext != "" {
			ctx.ExtensionCounts[ext]++
		}
		if len(ctx.SampleFileTree) < MaxTreeEntries {
			ctx.SampleFileTree = append(ctx.SampleFileTree, filepath.ToSlash(rel))
		}
		return nil
	})

	sort.Strings(ctx.DetectedBuildFiles)
	ctx.DetectedBuildFiles = dedupeSorted(ctx.DetectedBuildFiles)
	sort.Strings(ctx.SampleFileTree)
	return ctx
}

// pathDepth counts the separators below root, matching the depth semantics of a
// recursive directory traversal (entries directly under root have depth 0).
func pathDepth(rel string) int {
	cleaned := filepath.Clean(rel)
	if cleaned == "." || cleaned == "" {
		return 0
	}
	return strings.Count(cleaned, string(filepath.Separator))
}

func dedupeSorted(items []string) []string {
	if len(items) < 2 {
		return items
	}
	out := items[:1]
	for _, item := range items[1:] {
		if item != out[len(out)-1] {
			out = append(out, item)
		}
	}
	return out
}
