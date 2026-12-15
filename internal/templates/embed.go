package templates

import (
	_ "embed"
	"encoding/json"
	"maps"
	"sync"
)

// defaultsJSON is generated from gitignore.io by tools/fetch_defaults.py.
//
//go:embed defaults.json
var defaultsJSON []byte

type defaultsDocument struct {
	Version   string            `json:"version"`
	Templates map[string]string `json:"templates"`
}

var (
	builtinOnce  sync.Once
	builtinStore Store
)

// BuiltinStore returns the templates compiled into the binary (the offline fallback).
// The returned map is a copy, so callers may keep it as long as they like.
func BuiltinStore() Store {
	builtinOnce.Do(func() {
		store := Store{
			SchemaVersion: SchemaVersion,
			Source:        "builtin",
			Templates:     map[string]string{},
		}
		var doc defaultsDocument
		if err := json.Unmarshal(defaultsJSON, &doc); err == nil {
			store.Version = doc.Version
			if doc.Templates != nil {
				store.Templates = doc.Templates
			}
		}
		builtinStore = store
	})

	clone := builtinStore
	clone.Templates = maps.Clone(builtinStore.Templates)
	return clone
}
