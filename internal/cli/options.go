package cli

import (
	"os"

	"github.com/wkqco33/wcli"

	"github.com/wkqco33/iggen/internal/exitcode"
	"github.com/wkqco33/iggen/internal/report"
	"github.com/wkqco33/iggen/internal/secret"
)

const (
	// defaultTemplates are always added unless --no-defaults is given.
	defaultTemplateLinux   = "linux"
	defaultTemplateMacOS   = "macos"
	defaultTemplateVSCode  = "visualstudiocode"
	defaultTemplateWindows = "windows"
)

// DefaultTemplates are the OS/editor templates added to every generated file.
var DefaultTemplates = []string{
	defaultTemplateLinux,
	defaultTemplateMacOS,
	defaultTemplateVSCode,
	defaultTemplateWindows,
}

// Options holds the parsed flags plus the environment defaults applied before parsing.
type Options struct {
	// generate options
	LangsRaw   string
	NoDefaults bool
	Output     string
	DryRun     bool
	AssumeYes  bool
	// global options
	Quiet   bool
	Debug   bool
	NoColor bool
	NoInput bool
	JSON    bool
	// AI options
	UseAI         bool
	AIProvider    string
	AIModel       string
	AIBaseURL     string
	AIAPIKey      string // resolved key from env/file/stdin
	AIAPIKeyFile  string
	AIAPIKeyStdin bool
	AIAPIKeyFlag  string // deprecated: accepted for compatibility, never used
}

func defaultOptions() Options {
	return Options{
		Output:     ".gitignore",
		AIProvider: "ollama",
		AIModel:    "deepseek-v4.1-flash:1214-cloud",
		AIBaseURL:  "http://localhost:11434",
	}
}

// loadEnvDefaults applies the environment defaults. Explicit flags override them
// during parsing because the flags are registered with these resolved values.
func (o *Options) loadEnvDefaults() {
	if value := os.Getenv("IGGEN_AI_PROVIDER"); value != "" {
		o.AIProvider = value
	}
	if value := os.Getenv("IGGEN_AI_MODEL"); value != "" {
		o.AIModel = value
	}
	if value := os.Getenv("IGGEN_AI_BASE_URL"); value != "" {
		o.AIBaseURL = value
	} else if value := os.Getenv("OLLAMA_HOST"); value != "" {
		o.AIBaseURL = value
	}
	if value := os.Getenv("IGGEN_AI_API_KEY"); value != "" {
		o.AIAPIKey = value
	} else if value := os.Getenv("OPENAI_API_KEY"); value != "" {
		o.AIAPIKey = value
	}
}

func (a *App) addCommonFlags(flags *wcli.FlagSet) {
	opts := &a.Options
	flags.BoolVar(&opts.Quiet, "quiet", "q", opts.Quiet,
		"Suppress status/progress messages on stderr")
	flags.BoolVar(&opts.Debug, "debug", "", opts.Debug, "Enable debug logging on stderr")
	flags.BoolVar(&opts.NoColor, "no-color", "", opts.NoColor,
		"Disable colored output (same as the NO_COLOR environment variable)")
	flags.BoolVar(&opts.NoInput, "no-input", "", opts.NoInput,
		"Never prompt; fail with exit code 2 when input would be required")
	flags.BoolVar(&opts.JSON, "json", "", opts.JSON,
		"Print a machine-readable JSON result to stdout")
}

func (a *App) addGenerateFlags(flags *wcli.FlagSet) {
	opts := &a.Options
	flags.StringVar(&opts.LangsRaw, "lang", "l", opts.LangsRaw,
		"Comma-separated language list (overrides auto-detect)")
	flags.BoolVar(&opts.NoDefaults, "no-defaults", "", opts.NoDefaults,
		"Skip default templates (linux, macos, visualstudiocode, windows)")
	flags.StringVar(&opts.Output, "output", "o", opts.Output,
		"Output file path (default: .gitignore)")
	flags.BoolVar(&opts.DryRun, "dry-run", "n", opts.DryRun,
		"Print the generated .gitignore to stdout without writing a file")
	flags.BoolVar(&opts.DryRun, "dry-run-legacy", "d", opts.DryRun,
		"(deprecated) alias of -n/--dry-run")
	flags.BoolVar(&opts.AssumeYes, "yes", "y", opts.AssumeYes,
		"Assume yes: overwrite an existing output file without prompting")
	flags.BoolVar(&opts.UseAI, "ai", "a", opts.UseAI,
		"Refine .gitignore for this project using an LLM")
	flags.StringVar(&opts.AIProvider, "ai-provider", "", opts.AIProvider,
		"LLM provider (default: ollama)")
	flags.StringVar(&opts.AIModel, "ai-model", "", opts.AIModel,
		"LLM model (default: deepseek-v4.1-flash:1214-cloud)")
	flags.StringVar(&opts.AIBaseURL, "ai-base-url", "", opts.AIBaseURL,
		"LLM base endpoint URL (default: http://localhost:11434)")
	flags.StringVar(&opts.AIAPIKeyFlag, "ai-api-key", "", opts.AIAPIKeyFlag,
		"(deprecated) API key; use --ai-api-key-file or --ai-api-key-stdin")
	flags.StringVar(&opts.AIAPIKeyFile, "ai-api-key-file", "", opts.AIAPIKeyFile,
		"Read the LLM API key from a file (first line)")
	flags.BoolVar(&opts.AIAPIKeyStdin, "ai-api-key-stdin", "", opts.AIAPIKeyStdin,
		"Read the LLM API key from stdin (for pipes: `pass show key | iggen --ai-api-key-stdin`)")
}

// resolveAPIKey resolves the API key from --ai-api-key-file, --ai-api-key-stdin or the
// environment. It returns a reported error when the selected source cannot be read.
func (a *App) resolveAPIKey(runReport *report.RunReport, flagSet func(string) bool) error {
	opts := &a.Options
	if flagSet("ai-api-key") {
		a.Log.Warn("--ai-api-key is deprecated: the value leaks into the process list and " +
			"shell history. Use --ai-api-key-file or --ai-api-key-stdin.")
	}
	if opts.AIAPIKeyFile != "" {
		key, ok := secret.ReadSecretFile(opts.AIAPIKeyFile)
		if !ok {
			return a.fail(runReport, "could not read API key file: "+opts.AIAPIKeyFile,
				exitcode.UsageError)
		}
		opts.AIAPIKey = key
		return nil
	}
	if opts.AIAPIKeyStdin {
		key, ok := secret.ReadSecretStdin(a.Stdin)
		if !ok {
			return a.fail(runReport, "no API key on stdin", exitcode.UsageError)
		}
		opts.AIAPIKey = key
	}
	return nil
}
