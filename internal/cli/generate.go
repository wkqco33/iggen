package cli

import (
	"context"
	"io"
	"strings"

	"github.com/wkqco33/iggen/internal/ai"
	"github.com/wkqco33/iggen/internal/detect"
	"github.com/wkqco33/iggen/internal/exitcode"
	"github.com/wkqco33/iggen/internal/gitignoreio"
	"github.com/wkqco33/iggen/internal/output"
	"github.com/wkqco33/iggen/internal/report"
	"github.com/wkqco33/iggen/internal/scan"
)

func (a *App) runGenerate(args []string) error {
	opts := &a.Options
	a.applyCommonOptions()

	runReport := report.RunReport{
		DryRun:      opts.DryRun,
		Output:      opts.Output,
		AIRequested: opts.UseAI,
		Templates:   []string{},
	}

	if len(args) > 0 {
		return a.fail(&runReport,
			"unexpected argument: "+strings.Join(args, " ")+" (see 'iggen --help')",
			exitcode.UsageError)
	}
	if a.Root.FlagsChanged("dry-run-legacy") {
		a.Log.Warn("-d is deprecated; use -n/--dry-run.")
	}

	if err := a.resolveAPIKey(&runReport, a.Root.FlagsChanged); err != nil {
		return err
	}

	// 1. Determine the template set.
	templateSet := map[string]struct{}{}
	if opts.LangsRaw != "" {
		for _, lang := range splitList(opts.LangsRaw) {
			templateSet[lang] = struct{}{}
		}
	} else {
		a.Log.Info("Scanning project files...")
		for _, lang := range detect.DetectLanguages(".") {
			templateSet[lang] = struct{}{}
		}
		if len(templateSet) == 0 {
			a.Log.Warn("No recognizable source files found; using default templates only.")
		}
	}

	// 2. Add the default OS/editor templates unless suppressed.
	if !opts.NoDefaults {
		for _, name := range DefaultTemplates {
			templateSet[name] = struct{}{}
		}
	}

	// 3. Reject invalid template names before building an API URL from them.
	templates := sortedKeys(templateSet)
	for _, name := range templates {
		if !gitignoreio.IsValidTemplateName(name) {
			return a.fail(&runReport, "invalid template name: '"+name+"'", exitcode.UsageError)
		}
	}
	runReport.Templates = templates

	// 4. Resolve the content (API first, then the local store fallback).
	a.Log.Info("Fetching .gitignore for: %s", strings.Join(templates, ", "))
	resolved := a.resolveContent(templates)
	runReport.Source = resolved.source
	if len(resolved.missing) > 0 {
		runReport.Missing = resolved.missing
	}
	if resolved.usedFallback {
		a.Log.Warn("gitignore.io unavailable; using local template store.")
		if len(resolved.missing) > 0 {
			a.Log.Warn("No local template for: %s", strings.Join(resolved.missing, ", "))
		}
	}
	if resolved.content == "" {
		message := "No .gitignore content could be produced."
		if resolved.apiError != "" {
			message += " (API: " + resolved.apiError + ")"
		}
		code := exitcode.Error
		if resolved.usedFallback {
			code = exitcode.NetworkError
		}
		return a.fail(&runReport, message, code)
	}

	finalContent := resolved.content

	// 5. Refine with an LLM when --ai is requested.
	if opts.UseAI {
		a.Log.Info("Scanning project files for AI context...")
		projectCtx := scan.ScanProjectContext(".")

		a.Log.Info("Refining .gitignore with AI (%s / %s)...", opts.AIProvider, opts.AIModel)
		aiConfig := ai.Config{
			Provider:  opts.AIProvider,
			Model:     opts.AIModel,
			BaseURL:   opts.AIBaseURL,
			APIKey:    opts.AIAPIKey,
			TimeoutMS: ai.DefaultTimeoutMS,
		}
		result := ai.RefineGitignore(context.Background(), resolved.content, projectCtx, aiConfig)
		if result.Success && result.Content != "" {
			finalContent = result.Content
			runReport.AIApplied = true
			a.Log.Success("Successfully refined .gitignore with AI.")
			if result.Summary != "" {
				a.Log.Info("AI 작업 요약:\n%s", result.Summary)
			}
		} else {
			a.Log.Warn("AI refinement failed: %s", result.ErrorMessage)
			a.Log.Warn("Falling back to base gitignore template.")
		}
	}

	// 6. Write the file (or stdout on dry-run). With --json the raw content never
	//    touches stdout so the JSON document stays parseable.
	contentSink := a.Stdout
	if opts.JSON {
		contentSink = io.Discard
	}
	writeResult := output.Write(opts.Output, finalContent, output.Options{
		DryRun:         opts.DryRun,
		ForceOverwrite: opts.AssumeYes,
		Interactive:    a.interactive(),
		Out:            contentSink,
		PromptOut:      a.Stderr,
		In:             a.Stdin,
	})
	if opts.JSON && opts.DryRun {
		runReport.Content = finalContent
	}

	switch writeResult {
	case output.DryRun:
		return a.finish(runReport, exitcode.OK)
	case output.Written:
		a.Log.Success("Generated: %s", opts.Output)
		return a.finish(runReport, exitcode.OK)
	case output.Skipped:
		a.Log.Warn("Skipped: the existing file was kept.")
		return a.finish(runReport, exitcode.OK)
	case output.NeedsConfirmation:
		return a.fail(&runReport,
			"'"+opts.Output+"' already exists and stdin is not interactive. "+
				"Re-run with -y/--yes to overwrite, or pick another path with -o.",
			exitcode.UsageError)
	default:
		return a.fail(&runReport, "Failed to write: "+opts.Output, exitcode.Error)
	}
}
