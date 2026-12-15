package cli

import (
	"strings"

	"github.com/wkqco33/iggen/internal/exitcode"
	"github.com/wkqco33/iggen/internal/gitignoreio"
	"github.com/wkqco33/iggen/internal/paths"
	"github.com/wkqco33/iggen/internal/report"
	"github.com/wkqco33/iggen/internal/templates"
)

func (a *App) runUpdate(args []string) error {
	a.applyCommonOptions()

	runReport := report.RunReport{Templates: []string{}}
	if len(args) > 0 {
		return a.fail(&runReport,
			"unexpected argument: "+strings.Join(args, " ")+" (see 'iggen update --help')",
			exitcode.UsageError)
	}

	client := gitignoreio.FromEnv()
	list := client.FetchTemplateList()
	if !list.Success {
		return a.fail(&runReport, "Failed to fetch template list: "+list.Body,
			exitcode.NetworkError)
	}
	names := splitList(list.Body)
	if len(names) == 0 {
		return a.fail(&runReport, "Empty template list from API", exitcode.NetworkError)
	}

	a.Log.Info("Fetching %d templates...", len(names))
	store := templates.Store{
		SchemaVersion: templates.SchemaVersion,
		Version:       todayISO(),
		Source:        "gitignore.io",
		FetchedAt:     todayISO(),
		Templates:     map[string]string{},
	}

	fetched, failed := 0, 0
	for i, name := range names {
		if !gitignoreio.IsValidTemplateName(name) {
			failed++
			a.Log.Warn("Skipped invalid template name: %s", name)
			continue
		}
		result := client.FetchTemplate(name)
		if result.Success {
			store.Templates[name] = result.Body
			fetched++
		} else {
			failed++
			// gitignore.io lists templates that have no individual endpoint (HTTP 404).
			a.Log.Warn("Skipped %s: %s", name, result.Body)
		}
		if (i+1)%25 == 0 {
			a.Log.Info("... %d/%d", i+1, len(names))
		}
	}
	if fetched == 0 {
		return a.fail(&runReport, "No templates could be fetched", exitcode.NetworkError)
	}

	cache := paths.DefaultCachePath()
	if !templates.SaveStore(cache, store) {
		return a.fail(&runReport, "Failed to write cache: "+cache, exitcode.Error)
	}
	a.Log.Success("Updated cache: %d templates -> %s", fetched, cache)
	if failed > 0 {
		a.Log.Warn("%d templates were skipped; the cache was saved with the rest.", failed)
	}

	runReport.Fetched = fetched
	runReport.Failed = failed
	runReport.CachePath = cache

	code := exitcode.OK
	if failed > 0 {
		code = exitcode.PartialFailure
	}
	return a.finish(runReport, code)
}
