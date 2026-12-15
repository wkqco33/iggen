// Package templates stores the gitignore.io template snapshot: the embedded offline
// defaults, the user cache, and the merge/render helpers.
package templates

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// SchemaVersion is the cache file schema version. Bump it when adding fields; the
// loader keeps reading files written by older versions.
const SchemaVersion = 1

// Store is a snapshot of gitignore.io templates: template name -> .gitignore content.
type Store struct {
	SchemaVersion int
	Version       string
	Source        string
	FetchedAt     string
	Templates     map[string]string
}

// Empty reports whether the store holds no templates.
func (s Store) Empty() bool {
	return len(s.Templates) == 0
}

// Contains reports whether name is present in the store.
func (s Store) Contains(name string) bool {
	_, ok := s.Templates[name]
	return ok
}

// Find returns the content of name and whether it was present.
func (s Store) Find(name string) (string, bool) {
	value, ok := s.Templates[name]
	return value, ok
}

type storeDocument struct {
	SchemaVersion int               `json:"schema_version"`
	Version       string            `json:"version"`
	Source        string            `json:"source"`
	FetchedAt     string            `json:"fetched_at"`
	Templates     map[string]string `json:"templates"`
}

// LoadStore loads a store from a JSON file. It reports false when the file is
// missing, unparseable, or lacks a templates object.
func LoadStore(path string) (Store, bool) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Store{}, false
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return Store{}, false
	}
	templatesRaw, ok := raw["templates"]
	if !ok {
		return Store{}, false
	}
	var entries map[string]json.RawMessage
	if err := json.Unmarshal(templatesRaw, &entries); err != nil || entries == nil {
		return Store{}, false
	}

	out := Store{SchemaVersion: SchemaVersion, Templates: map[string]string{}}
	decodeInt(raw["schema_version"], &out.SchemaVersion)
	decodeString(raw["version"], &out.Version)
	decodeString(raw["source"], &out.Source)
	decodeString(raw["fetched_at"], &out.FetchedAt)
	for key, value := range entries {
		var content string
		if err := json.Unmarshal(value, &content); err == nil {
			out.Templates[key] = content
		}
	}
	return out, true
}

func decodeInt(raw json.RawMessage, out *int) {
	if len(raw) == 0 {
		return
	}
	var value int
	if err := json.Unmarshal(raw, &value); err == nil {
		*out = value
	}
}

func decodeString(raw json.RawMessage, out *string) {
	if len(raw) == 0 {
		return
	}
	var value string
	if err := json.Unmarshal(raw, &value); err == nil {
		*out = value
	}
}

// SaveStore writes the store to path as JSON, creating parent directories as needed.
// The content is written to a temporary file first and renamed into place so that an
// interrupted write cannot corrupt the cache.
func SaveStore(path string, store Store) bool {
	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return false
		}
	}

	doc := storeDocument{
		SchemaVersion: store.SchemaVersion,
		Version:       store.Version,
		Source:        store.Source,
		FetchedAt:     store.FetchedAt,
		Templates:     store.Templates,
	}
	if doc.SchemaVersion == 0 {
		doc.SchemaVersion = SchemaVersion
	}
	if doc.Templates == nil {
		doc.Templates = map[string]string{}
	}

	data, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return false
	}
	data = append(data, '\n')

	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return false
	}
	if err := os.Rename(tmp, path); err != nil {
		// Windows cannot rename over an existing file: remove the target and retry.
		if removeErr := os.Remove(path); removeErr == nil {
			if retryErr := os.Rename(tmp, path); retryErr == nil {
				return true
			}
		}
		_ = os.Remove(tmp)
		return false
	}
	return true
}

// MergeStores merges a user store over a builtin store. User entries win and
// builtin-only entries are preserved. Metadata follows the user store when present.
func MergeStores(user, builtin Store) Store {
	merged := Store{
		SchemaVersion: builtin.SchemaVersion,
		Version:       builtin.Version,
		Source:        builtin.Source,
		FetchedAt:     builtin.FetchedAt,
		Templates:     make(map[string]string, len(builtin.Templates)+len(user.Templates)),
	}
	for key, value := range builtin.Templates {
		merged.Templates[key] = value
	}
	for key, value := range user.Templates {
		merged.Templates[key] = value
	}
	if user.Version != "" {
		merged.Version = user.Version
	}
	if user.Source != "" {
		merged.Source = user.Source
	}
	if user.FetchedAt != "" {
		merged.FetchedAt = user.FetchedAt
	}
	return merged
}

// RenderTemplates concatenates the content of names in sorted order. Templates that
// are missing from the store are skipped silently.
func RenderTemplates(store Store, names []string) string {
	sorted := append([]string(nil), names...)
	sort.Strings(sorted)

	var out strings.Builder
	previous := ""
	for _, name := range sorted {
		if name == previous {
			continue
		}
		previous = name
		content, ok := store.Find(name)
		if !ok {
			continue
		}
		out.WriteString(content)
		if content != "" && content[len(content)-1] != '\n' {
			out.WriteByte('\n')
		}
	}
	return out.String()
}
