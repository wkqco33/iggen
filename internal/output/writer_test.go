package output

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func tempFile(t *testing.T) string {
	t.Helper()
	return filepath.Join(t.TempDir(), ".gitignore")
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(data)
}

func TestWriteNewFile(t *testing.T) {
	path := tempFile(t)
	result := Write(path, "hello\n", Options{})
	if result != Written {
		t.Fatalf("result = %v, want Written", result)
	}
	if got := readFile(t, path); got != "hello\n" {
		t.Errorf("content = %q, want hello\\n", got)
	}
}

func TestWriteExistingNonInteractiveNeedsConfirmation(t *testing.T) {
	path := tempFile(t)
	if err := os.WriteFile(path, []byte("existing"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	var prompt bytes.Buffer
	result := Write(path, "new", Options{
		Interactive: false,
		PromptOut:   &prompt,
		In:          strings.NewReader(""),
	})
	if result != NeedsConfirmation {
		t.Fatalf("result = %v, want NeedsConfirmation", result)
	}
	if got := readFile(t, path); got != "existing" {
		t.Errorf("existing file must be kept, got %q", got)
	}
	if prompt.Len() != 0 {
		t.Errorf("non-interactive run must not prompt, got %q", prompt.String())
	}
}

func TestForceOverwriteWritesWithoutPrompt(t *testing.T) {
	path := tempFile(t)
	if err := os.WriteFile(path, []byte("existing"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	result := Write(path, "new", Options{ForceOverwrite: true})
	if result != Written {
		t.Fatalf("result = %v, want Written", result)
	}
	if got := readFile(t, path); got != "new" {
		t.Errorf("content = %q, want new", got)
	}
}

func TestDeclinedPromptKeepsExistingFile(t *testing.T) {
	path := tempFile(t)
	if err := os.WriteFile(path, []byte("existing"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	var prompt bytes.Buffer
	result := Write(path, "new", Options{
		Interactive: true,
		PromptOut:   &prompt,
		In:          strings.NewReader("n\n"),
	})
	if result != Skipped {
		t.Fatalf("result = %v, want Skipped", result)
	}
	if got := readFile(t, path); got != "existing" {
		t.Errorf("existing file must be kept, got %q", got)
	}
	// The prompt goes to the prompt writer (stderr), not stdout.
	if !strings.Contains(prompt.String(), "already exists") {
		t.Errorf("prompt = %q, want it to mention 'already exists'", prompt.String())
	}
}

func TestWriteDryRunDoesNotCreateFile(t *testing.T) {
	path := tempFile(t)
	var captured bytes.Buffer
	result := Write(path, "sample content\n", Options{DryRun: true, Out: &captured})
	if result != DryRun {
		t.Fatalf("result = %v, want DryRun", result)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("dry-run must not create the file (stat err = %v)", err)
	}
	if captured.String() != "sample content\n" {
		t.Errorf("captured = %q", captured.String())
	}
}

func TestWriteToUnwritablePathIsError(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "missing")
	result := Write(filepath.Join(dir, "nested", ".gitignore"), "x", Options{ForceOverwrite: true})
	if result != Error {
		t.Fatalf("result = %v, want Error", result)
	}
}
