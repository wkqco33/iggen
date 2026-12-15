// Package output writes the generated .gitignore or prints it to stdout.
package output

import (
	"fmt"
	"io"
	"os"

	"github.com/wkqco33/wcli/rich"
)

// Result describes what Write did.
type Result int

const (
	// Written means the file was written.
	Written Result = iota
	// Skipped means the interactive confirmation was declined (not an error).
	Skipped
	// NeedsConfirmation means writing requires -y/--yes because stdin is not interactive.
	NeedsConfirmation
	// Error means the file could not be written.
	Error
	// DryRun means the content was printed to Out instead of being written.
	DryRun
)

// Options controls Write.
type Options struct {
	DryRun         bool
	ForceOverwrite bool
	Interactive    bool
	Out            io.Writer // stdout sink used by dry-run
	PromptOut      io.Writer // stderr sink used by the confirmation prompt
	In             io.Reader // stdin source used by the confirmation prompt
}

// Write prints content to Out in dry-run mode, otherwise writes it to path. An
// existing file is overwritten only after an interactive confirmation, or when
// ForceOverwrite is set; a non-interactive run returns NeedsConfirmation instead of
// silently overwriting.
func Write(path, content string, opts Options) Result {
	if opts.DryRun {
		if opts.Out != nil {
			_, _ = io.WriteString(opts.Out, content)
		}
		return DryRun
	}

	if _, err := os.Stat(path); err == nil && !opts.ForceOverwrite {
		if !opts.Interactive {
			return NeedsConfirmation
		}
		ok, err := rich.FConfirm(opts.PromptOut, opts.In,
			fmt.Sprintf("'%s' already exists. Overwrite?", path), false)
		if err != nil || !ok {
			return Skipped
		}
	}

	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		return Error
	}
	return Written
}
