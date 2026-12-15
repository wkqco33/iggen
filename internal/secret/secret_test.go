package secret

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadSecretFileTrimsTrailingNewline(t *testing.T) {
	dir := t.TempDir()
	cases := map[string]string{
		"lf":   "sk-test-key\n",
		"crlf": "sk-test-key\r\n",
	}
	for name, content := range cases {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
		value, ok := ReadSecretFile(path)
		if !ok {
			t.Fatalf("ReadSecretFile(%s) failed", name)
		}
		if value != "sk-test-key" {
			t.Errorf("ReadSecretFile(%s) = %q, want sk-test-key", name, value)
		}
	}
}

func TestReadSecretFileFailures(t *testing.T) {
	dir := t.TempDir()

	if value, ok := ReadSecretFile(filepath.Join(dir, "missing")); ok || value != "" {
		t.Errorf("missing file must fail, got %q", value)
	}

	empty := filepath.Join(dir, "empty")
	if err := os.WriteFile(empty, []byte("\n"), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	if value, ok := ReadSecretFile(empty); ok || value != "" {
		t.Errorf("empty file must fail, got %q", value)
	}
}

func TestReadSecretStdin(t *testing.T) {
	value, ok := ReadSecretStdin(strings.NewReader("sk-from-stdin\n"))
	if !ok {
		t.Fatal("ReadSecretStdin failed")
	}
	if value != "sk-from-stdin" {
		t.Errorf("ReadSecretStdin = %q, want sk-from-stdin", value)
	}

	if _, ok := ReadSecretStdin(strings.NewReader("\n")); ok {
		t.Error("empty stdin must fail")
	}
}
