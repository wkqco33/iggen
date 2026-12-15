// Package ignore holds the directory exclusion rules shared by the language detector
// and the AI project scanner. Both scanners must use the same list, otherwise the
// detection result and the AI context drift apart.
package ignore

import (
	"sort"
	"strings"
)

// IgnoredDirectoryNames must stay sorted: IsIgnoredDirectory binary-searches it
// (ignore_test.go verifies the ordering).
var IgnoredDirectoryNames = []string{
	".cache", ".dart_tool",
	".git", ".gradle",
	".hg", ".idea",
	".mypy_cache", ".next",
	".nuxt", ".pytest_cache",
	".ruff_cache", ".svn",
	".terraform", ".tox",
	".venv", ".vs",
	"CMakeFiles", "DerivedData",
	"Pods", "__pycache__",
	"bin", "bower_components",
	"build", "builds",
	"coverage", "dist",
	"env", "node_modules",
	"obj", "out",
	"target", "vcpkg_installed",
	"vendor", "venv",
}

// IsIgnoredDirectory reports whether name is a build or dependency directory.
func IsIgnoredDirectory(name string) bool {
	i := sort.SearchStrings(IgnoredDirectoryNames, name)
	return i < len(IgnoredDirectoryNames) && IgnoredDirectoryNames[i] == name
}

// IsCMakeBuildDirectory reports whether name is an IDE/CMake build tree
// (for example cmake-build-debug, cmake-build-release).
func IsCMakeBuildDirectory(name string) bool {
	return strings.HasPrefix(name, "cmake-build-")
}

// IsHiddenDirectory reports whether name is a dot-directory.
func IsHiddenDirectory(name string) bool {
	return strings.HasPrefix(name, ".")
}
