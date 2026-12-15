// Package report defines the --json output contract. Field names are a
// machine-readable contract: never rename, remove or change the type of a field,
// only add new ones.
package report

import (
	"encoding/json"
)

// RunReport is the document printed by --json.
type RunReport struct {
	Status      string // "ok" | "partial" | "error"
	DryRun      bool
	Output      string
	Templates   []string
	Source      string // "api" | "local"
	Missing     []string
	AIRequested bool
	AIApplied   bool
	Content     string // filled only with --json --dry-run
	Error       string

	// Filled only by the update subcommand.
	Fetched   int
	Failed    int
	CachePath string
}

// jsonReport pins field order (alphabetical, matching the original C++ document)
// and omission rules to the documented contract.
type jsonReport struct {
	AIApplied   bool     `json:"ai_applied"`
	AIRequested bool     `json:"ai_requested"`
	CachePath   string   `json:"cache_path,omitempty"`
	Content     string   `json:"content,omitempty"`
	DryRun      bool     `json:"dry_run"`
	Error       string   `json:"error,omitempty"`
	Failed      *int     `json:"failed,omitempty"`
	Fetched     *int     `json:"fetched,omitempty"`
	Missing     []string `json:"missing,omitempty"`
	Output      string   `json:"output,omitempty"`
	Source      string   `json:"source,omitempty"`
	Status      string   `json:"status"`
	Templates   []string `json:"templates"`
}

// MarshalJSON encodes the report with a stable field order and omits unset
// optional fields. Templates is always an array, never null.
func (r RunReport) MarshalJSON() ([]byte, error) {
	templates := r.Templates
	if templates == nil {
		templates = []string{}
	}
	out := jsonReport{
		Status:      r.Status,
		DryRun:      r.DryRun,
		Output:      r.Output,
		Templates:   templates,
		Source:      r.Source,
		Missing:     r.Missing,
		AIRequested: r.AIRequested,
		AIApplied:   r.AIApplied,
		Content:     r.Content,
		Error:       r.Error,
		CachePath:   r.CachePath,
	}
	if r.Fetched > 0 || r.Failed > 0 {
		fetched, failed := r.Fetched, r.Failed
		out.Fetched = &fetched
		out.Failed = &failed
	}
	return json.Marshal(out)
}

// ToJSON renders the report as indented JSON.
func (r RunReport) ToJSON() string {
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return "{}"
	}
	return string(data)
}
