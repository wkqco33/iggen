package templates

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func tempJSON(t *testing.T) string {
	t.Helper()
	return filepath.Join(t.TempDir(), "templates.json")
}

func TestBuiltinStoreHasDetectorLanguages(t *testing.T) {
	store := BuiltinStore()
	// Languages the detector can produce must be available offline.
	for _, name := range []string{
		"c++", "python", "node", "rust", "go", "visualstudiocode", "linux", "macos", "windows",
	} {
		if !store.Contains(name) {
			t.Errorf("builtin store is missing %q", name)
		}
	}
	// php is not a valid gitignore.io template and must be absent.
	if store.Contains("php") {
		t.Error("php must not be in the builtin store")
	}
	if store.Empty() {
		t.Error("builtin store must not be empty")
	}
	if store.Source != "builtin" {
		t.Errorf("source = %q, want builtin", store.Source)
	}
	if store.SchemaVersion != SchemaVersion {
		t.Errorf("schema_version = %d, want %d", store.SchemaVersion, SchemaVersion)
	}
}

func TestSaveLoadRoundtrip(t *testing.T) {
	store := Store{
		Version:   "2026-01-01",
		Source:    "test",
		FetchedAt: "now",
		Templates: map[string]string{
			"python": "# python\n__pycache__/\n",
			"node":   "# node\nnode_modules/\n",
		},
	}
	path := tempJSON(t)
	if !SaveStore(path, store) {
		t.Fatal("SaveStore failed")
	}

	loaded, ok := LoadStore(path)
	if !ok {
		t.Fatal("LoadStore failed")
	}
	if loaded.Version != "2026-01-01" || loaded.Source != "test" || loaded.FetchedAt != "now" {
		t.Errorf("metadata not preserved: %+v", loaded)
	}
	if len(loaded.Templates) != 2 {
		t.Errorf("template count = %d, want 2", len(loaded.Templates))
	}
	if loaded.Templates["python"] != "# python\n__pycache__/\n" {
		t.Errorf("python content = %q", loaded.Templates["python"])
	}
	if loaded.Templates["node"] != "# node\nnode_modules/\n" {
		t.Errorf("node content = %q", loaded.Templates["node"])
	}
}

func TestLoadMissingFileFails(t *testing.T) {
	if _, ok := LoadStore(filepath.Join(t.TempDir(), "does_not_exist.json")); ok {
		t.Fatal("LoadStore must fail on a missing file")
	}
}

func TestMergeUserOverridesBuiltin(t *testing.T) {
	builtin := BuiltinStore()
	user := Store{
		Version: "2026-02-01",
		Source:  "cache",
		Templates: map[string]string{
			"python":  "# custom python\n",
			"newlang": "# new\n",
		},
	}

	merged := MergeStores(user, builtin)
	if merged.Templates["python"] != "# custom python\n" {
		t.Errorf("user value must win, got %q", merged.Templates["python"])
	}
	if !merged.Contains("c++") {
		t.Error("builtin-only entries must be preserved")
	}
	if merged.Templates["newlang"] != "# new\n" {
		t.Error("new user entries must be added")
	}
	if merged.Version != "2026-02-01" || merged.Source != "cache" {
		t.Errorf("metadata must follow the user store: %+v", merged)
	}
}

func TestSchemaVersionAndAtomicSave(t *testing.T) {
	path := tempJSON(t)
	store := Store{Templates: map[string]string{"python": "x"}}
	if !SaveStore(path, store) {
		t.Fatal("SaveStore failed")
	}
	// Atomic save must not leave the temporary file behind.
	if _, err := os.Stat(path + ".tmp"); !os.IsNotExist(err) {
		t.Error("temporary file must be removed after save")
	}

	loaded, ok := LoadStore(path)
	if !ok {
		t.Fatal("LoadStore failed")
	}
	if loaded.SchemaVersion != SchemaVersion {
		t.Errorf("schema_version = %d, want %d", loaded.SchemaVersion, SchemaVersion)
	}

	// A cache written before schema_version existed must stay readable.
	legacy := `{"version":"old","templates":{"python":"y"}}`
	if err := os.WriteFile(path, []byte(legacy), 0o644); err != nil {
		t.Fatalf("write legacy: %v", err)
	}
	loadedLegacy, ok := LoadStore(path)
	if !ok {
		t.Fatal("LoadStore must read legacy caches")
	}
	if loadedLegacy.SchemaVersion != SchemaVersion {
		t.Errorf("legacy schema_version = %d, want %d", loadedLegacy.SchemaVersion, SchemaVersion)
	}
	if loadedLegacy.Templates["python"] != "y" {
		t.Errorf("legacy content = %q", loadedLegacy.Templates["python"])
	}
}

func TestSaveStoreReplacesExistingFile(t *testing.T) {
	path := tempJSON(t)
	if err := os.WriteFile(path, []byte("not json at all"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	store := Store{Templates: map[string]string{"node": "n"}}
	if !SaveStore(path, store) {
		t.Fatal("SaveStore must replace an existing file")
	}
	loaded, ok := LoadStore(path)
	if !ok {
		t.Fatal("LoadStore failed")
	}
	if loaded.Templates["node"] != "n" {
		t.Errorf("node content = %q, want n", loaded.Templates["node"])
	}
}

func TestRenderTemplates(t *testing.T) {
	store := Store{Templates: map[string]string{
		"a": "AAA\n",
		"b": "BBB",
	}}
	out := RenderTemplates(store, []string{"b", "a"})
	if !strings.Contains(out, "AAA") || !strings.Contains(out, "BBB") {
		t.Errorf("rendered content = %q", out)
	}
	if !strings.Contains(out, "BBB\n") {
		t.Errorf("content without a trailing newline must be terminated: %q", out)
	}

	// Missing templates are skipped without error.
	out2 := RenderTemplates(store, []string{"a", "b", "missing"})
	if out2 != out {
		t.Errorf("missing template changed the output: %q vs %q", out2, out)
	}
}
