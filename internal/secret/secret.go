// Package secret reads LLM API keys from a file or standard input so they never
// appear in the process list or the shell history.
package secret

import (
	"io"
	"os"
	"strings"
)

// ReadSecretFile reads a secret from path, trimming trailing CR/LF.
// It reports false when the file is unreadable or empty.
func ReadSecretFile(path string) (string, bool) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", false
	}
	return normalize(string(data))
}

// ReadSecretStdin reads a secret from r (pipes), trimming trailing CR/LF.
// It reports false when reading fails or the input is empty.
func ReadSecretStdin(r io.Reader) (string, bool) {
	data, err := io.ReadAll(r)
	if err != nil {
		return "", false
	}
	return normalize(string(data))
}

func normalize(value string) (string, bool) {
	value = strings.TrimRight(value, "\r\n")
	if value == "" {
		return "", false
	}
	return value, true
}
