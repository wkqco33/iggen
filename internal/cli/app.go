// Package cli implements the iggen command line interface.
package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/wkqco33/wcli"
	"github.com/wkqco33/wcli/rich"

	"github.com/wkqco33/iggen/internal/buildinfo"
	"github.com/wkqco33/iggen/internal/exitcode"
	"github.com/wkqco33/iggen/internal/gitignoreio"
	"github.com/wkqco33/iggen/internal/paths"
	"github.com/wkqco33/iggen/internal/report"
	"github.com/wkqco33/iggen/internal/templates"
)

const versionString = "iggen " + buildinfo.Version

const rootLong = `Auto-generates .gitignore via gitignore.io API (offline fallback built-in, AI customization)

Usage:
  iggen [--lang <langs>] [--no-defaults] [--output <file>] [--ai] [--dry-run]
  iggen update [options]

Exit codes:
  0  ok
  1  error
  2  usage/input error
  3  network error
  4  partial failure

Documentation: https://github.com/wkqco33/iggen#readme
Issues:        https://github.com/wkqco33/iggen/issues

Examples:
  iggen --dry-run                     # preview without writing
  iggen -l python,node --no-defaults  # explicit languages only
  printf '%s' "$API_KEY" | iggen --ai --ai-api-key-stdin
  iggen update                        # refresh the local template cache`

// ExitError carries a documented exit code. Errors that were already reported (to the
// log and/or to the --json document) are marked silent so the caller does not print
// them a second time.
type ExitError struct {
	Code    int
	Message string
	Silent  bool
}

func (e *ExitError) Error() string {
	return e.Message
}

// App holds the per-run state: writers, options, logger and the command tree.
type App struct {
	Stdout  io.Writer
	Stderr  io.Writer
	Stdin   io.Reader
	Options Options
	Log     *Logger
	Root    *wcli.Command
}

// Run executes the CLI in-process and returns the process exit code.
func Run(args []string, stdout, stderr io.Writer, stdin io.Reader) int {
	app := newApp(stdout, stderr, stdin)
	root := app.buildRoot()
	if err := root.Execute(args); err != nil {
		var exitErr *ExitError
		if errors.As(err, &exitErr) {
			if !exitErr.Silent && exitErr.Message != "" {
				app.Log.Error("%s", exitErr.Message)
			}
			return exitErr.Code
		}
		// Errors produced by wcli itself (unknown flag, missing value, validation) are
		// usage errors by contract.
		fmt.Fprintf(stderr, "Error: %s\n", err)
		return exitcode.UsageError
	}
	return exitcode.OK
}

func newApp(stdout, stderr io.Writer, stdin io.Reader) *App {
	app := &App{Stdout: stdout, Stderr: stderr, Stdin: stdin}
	app.Options = defaultOptions()
	app.Options.loadEnvDefaults()
	app.Log = &Logger{Out: stderr, minLevel: levelInfo}
	return app
}

func (a *App) buildRoot() *wcli.Command {
	root := &wcli.Command{
		Use:           "iggen",
		Short:         "Auto-generates .gitignore via gitignore.io API",
		Long:          rootLong,
		Version:       versionString,
		OutWriter:     a.Stdout,
		ErrWriter:     a.Stderr,
		SilenceErrors: true,
	}
	a.Root = root
	a.addCommonFlags(root.PersistentFlags())
	a.addGenerateFlags(root.Flags())
	root.Run = func(ctx *wcli.Context) error {
		return a.runGenerate(ctx.Args)
	}

	update := &wcli.Command{
		Use:           "update",
		Short:         "Refresh the local template cache from gitignore.io",
		OutWriter:     a.Stdout,
		ErrWriter:     a.Stderr,
		SilenceErrors: true,
	}
	update.Run = func(ctx *wcli.Context) error {
		return a.runUpdate(ctx.Args)
	}
	root.AddCommand(update)
	return root
}

// applyCommonOptions applies the global flags shared by every subcommand.
func (a *App) applyCommonOptions() {
	if a.Options.NoColor {
		rich.NoColor = true
	}
	a.Log.SetColor(colorEnabled(a.Stderr, a.Options.NoColor))
	switch {
	case a.Options.Quiet:
		a.Log.SetMinLevel(levelError)
	case a.Options.Debug:
		a.Log.SetMinLevel(levelDebug)
	default:
		a.Log.SetMinLevel(levelInfo)
	}
}

// finish writes the --json document when requested and converts the exit code into
// the returned error. Every exit path of a command goes through here.
func (a *App) finish(report report.RunReport, code int) error {
	if a.Options.JSON {
		switch code {
		case exitcode.OK:
			report.Status = "ok"
		case exitcode.PartialFailure:
			report.Status = "partial"
		default:
			report.Status = "error"
		}
		fmt.Fprintln(a.Stdout, report.ToJSON())
	}
	if code == exitcode.OK {
		return nil
	}
	return &ExitError{Code: code, Silent: true}
}

// fail logs the message, stores it in the report and finishes with code.
func (a *App) fail(report *report.RunReport, message string, code int) error {
	a.Log.Error("%s", message)
	report.Error = message
	return a.finish(*report, code)
}

// interactive reports whether a confirmation prompt may be shown.
func (a *App) interactive() bool {
	if a.Options.NoInput {
		return false
	}
	file, ok := a.Stdin.(*os.File)
	if !ok {
		return false
	}
	info, err := file.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

// effectiveStore merges the user cache over the compiled-in defaults.
func (a *App) effectiveStore() templates.Store {
	if user, ok := templates.LoadStore(paths.DefaultCachePath()); ok {
		return templates.MergeStores(user, templates.BuiltinStore())
	}
	return templates.BuiltinStore()
}

type resolveResult struct {
	content      string
	usedFallback bool
	source       string
	missing      []string
	apiError     string
}

// resolveContent fetches the content from the API first and falls back to the local
// store (user cache -> built-in defaults) when the API fails.
func (a *App) resolveContent(templateNames []string) resolveResult {
	client := gitignoreio.FromEnv()
	api := client.FetchGitignore(templateNames)
	if api.Success {
		return resolveResult{content: api.Body, source: "api"}
	}

	store := a.effectiveStore()
	var missing []string
	for _, name := range templateNames {
		if !store.Contains(name) {
			missing = append(missing, name)
		}
	}
	return resolveResult{
		content:      templates.RenderTemplates(store, templateNames),
		usedFallback: true,
		source:       "local",
		missing:      missing,
		apiError:     api.Body,
	}
}

// splitList splits a comma/newline separated list, trimming each entry. The
// gitignore.io /list response wraps lines, so newlines are separators too.
func splitList(text string) []string {
	var result []string
	var token strings.Builder
	flush := func() {
		if value := strings.TrimSpace(token.String()); value != "" {
			result = append(result, value)
		}
		token.Reset()
	}
	for _, ch := range text {
		if ch == ',' || ch == '\n' || ch == '\r' {
			flush()
			continue
		}
		token.WriteRune(ch)
	}
	flush()
	return result
}

func sortedKeys(set map[string]struct{}) []string {
	keys := make([]string, 0, len(set))
	for key := range set {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

// todayISO returns the local date as YYYY-MM-DD (used as the cache version stamp).
func todayISO() string {
	return time.Now().Format("2006-01-02")
}
