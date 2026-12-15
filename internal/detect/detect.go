// Package detect maps project file extensions to gitignore.io template names.
package detect

import (
	"io/fs"
	"path/filepath"
	"sort"
	"strings"

	"github.com/wkqco33/iggen/internal/ignore"
)

var extensionMap = map[string]string{
	// C / C++
	"cpp": "c++", "cc": "c++", "cxx": "c++", "hpp": "c++", "hxx": "c++",
	"c": "c", "h": "c",
	// Rust
	"rs": "rust",
	// Go
	"go": "go",
	// Java / JVM
	"java": "java", "gradle": "java", "kt": "kotlin", "kts": "kotlin",
	"scala": "scala", "sbt": "scala", "groovy": "java",
	// Python
	"py": "python", "pyw": "python",
	// JavaScript / TypeScript
	"js": "node", "mjs": "node", "cjs": "node", "ts": "node",
	"tsx": "react", "jsx": "react", "vue": "vuejs",
	// C# / .NET
	"cs": "csharp", "fs": "fsharp", "fsx": "fsharp",
	// Swift
	"swift": "swift",
	// Ruby
	"rb": "ruby",
	// PHP
	"php": "php",
	// Dart
	"dart": "dart",
	// Lua
	"lua": "lua",
	// R
	"r": "r", "rmd": "r",
	// Julia
	"jl": "julia",
	// Elixir
	"ex": "elixir", "exs": "elixir",
	// Erlang
	"erl": "erlang", "hrl": "erlang",
	// Haskell
	"hs": "haskell", "lhs": "haskell",
	// Clojure
	"clj": "clojure", "cljs": "clojure",
	// CMake
	"cmake": "cmake",
	// Terraform
	"tf": "terraform", "tfvars": "terraform",
	// Shell
	"sh": "linux", "bash": "linux", "zsh": "linux", "fish": "linux",
	// PowerShell
	"ps1": "windows", "psm1": "windows",
}

// ExtensionMap returns the static extension-to-template mapping. Callers must not
// mutate the returned map.
func ExtensionMap() map[string]string {
	return extensionMap
}

// FileExtension returns the lowercased extension of path without the leading dot.
func FileExtension(path string) string {
	ext := filepath.Ext(path)
	if ext == "" {
		return ""
	}
	return strings.ToLower(strings.TrimPrefix(ext, "."))
}

// DetectLanguages walks root and returns the sorted, unique template names of the
// languages in use. Hidden, build and dependency directories are skipped.
func DetectLanguages(root string) []string {
	found := map[string]struct{}{}
	_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			if d != nil && d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			if path != root {
				name := d.Name()
				if ignore.IsHiddenDirectory(name) || ignore.IsIgnoredDirectory(name) ||
					ignore.IsCMakeBuildDirectory(name) {
					return fs.SkipDir
				}
			}
			return nil
		}
		if !d.Type().IsRegular() {
			return nil
		}
		ext := FileExtension(path)
		if ext == "" {
			return nil
		}
		if template, ok := extensionMap[ext]; ok {
			found[template] = struct{}{}
		}
		return nil
	})

	result := make([]string, 0, len(found))
	for name := range found {
		result = append(result, name)
	}
	sort.Strings(result)
	return result
}
