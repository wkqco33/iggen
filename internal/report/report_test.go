package report

import (
	"encoding/json"
	"testing"
)

func parse(t *testing.T, report RunReport) map[string]any {
	t.Helper()
	var parsed map[string]any
	if err := json.Unmarshal([]byte(report.ToJSON()), &parsed); err != nil {
		t.Fatalf("ToJSON produced invalid JSON: %v", err)
	}
	return parsed
}

func TestReportJSONContract(t *testing.T) {
	report := RunReport{
		Status:    "ok",
		DryRun:    true,
		Output:    ".gitignore",
		Templates: []string{"python", "linux"},
		Source:    "api",
		Content:   "# python\n",
	}
	parsed := parse(t, report)

	if parsed["status"] != "ok" {
		t.Errorf("status = %v, want ok", parsed["status"])
	}
	if parsed["dry_run"] != true {
		t.Errorf("dry_run = %v, want true", parsed["dry_run"])
	}
	if parsed["output"] != ".gitignore" {
		t.Errorf("output = %v", parsed["output"])
	}
	if parsed["source"] != "api" {
		t.Errorf("source = %v", parsed["source"])
	}
	if parsed["content"] != "# python\n" {
		t.Errorf("content = %v", parsed["content"])
	}
	templates, ok := parsed["templates"].([]any)
	if !ok || len(templates) != 2 || templates[0] != "python" || templates[1] != "linux" {
		t.Errorf("templates = %v", parsed["templates"])
	}
	// Optional fields that were never set must not appear in the document.
	for _, key := range []string{"missing", "error", "fetched", "failed", "cache_path"} {
		if _, ok := parsed[key]; ok {
			t.Errorf("unset field %q must be omitted", key)
		}
	}
}

func TestReportErrorFields(t *testing.T) {
	report := RunReport{Status: "error", Missing: []string{"flutter"}, Error: "no content"}
	parsed := parse(t, report)

	if parsed["status"] != "error" {
		t.Errorf("status = %v", parsed["status"])
	}
	if parsed["error"] != "no content" {
		t.Errorf("error = %v", parsed["error"])
	}
	missing, ok := parsed["missing"].([]any)
	if !ok || len(missing) != 1 || missing[0] != "flutter" {
		t.Errorf("missing = %v", parsed["missing"])
	}
	if templates, ok := parsed["templates"].([]any); !ok || len(templates) != 0 {
		t.Errorf("templates must be an empty array, got %v", parsed["templates"])
	}
}

func TestReportUpdateFields(t *testing.T) {
	report := RunReport{
		Status:    "partial",
		Fetched:   4,
		Failed:    1,
		CachePath: "/tmp/iggen/templates.json",
	}
	parsed := parse(t, report)

	if parsed["fetched"] != float64(4) {
		t.Errorf("fetched = %v, want 4", parsed["fetched"])
	}
	if parsed["failed"] != float64(1) {
		t.Errorf("failed = %v, want 1", parsed["failed"])
	}
	if parsed["cache_path"] != "/tmp/iggen/templates.json" {
		t.Errorf("cache_path = %v", parsed["cache_path"])
	}
}
