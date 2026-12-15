// Package exitcode defines the CLI exit code contract.
// Keep it in sync with the exit code table in README.md.
package exitcode

const (
	// OK indicates success.
	OK = 0
	// Error indicates a general failure (output write failures, no content produced, ...).
	Error = 1
	// UsageError indicates a usage/input error (invalid template name, confirmation needed).
	UsageError = 2
	// NetworkError indicates neither the API nor the local store could produce content.
	NetworkError = 3
	// PartialFailure indicates `update` fetched only some of the templates.
	PartialFailure = 4
)
