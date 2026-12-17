# AGENTS.md — Development Guide

Rules every agent (and developer) working in this repository must follow. Read and follow
this before changing code.

## Project Overview

`iggen` is a Go CLI tool that scans the current directory to detect the languages in use and
generates `.gitignore` via the [gitignore.io API](https://www.toptal.com/developers/gitignore/api/).

- Language/toolchain: Go 1.26.3, module `github.com/wkqco33/iggen`
- Entry point: root `main.go` (execution logic in `internal/cli`)
- Packages: `internal/exitcode`, `ignore`, `detect`, `scan`, `paths`, `secret`, `output`,
  `templates`, `gitignoreio`, `ai`, `report`, `cli`, `buildinfo`
- Go module dependencies: `github.com/wkqco33/wcli` v0.2.3,
  `github.com/wkqco33/LLM_client_go` v0.2.0
- Build: `go build -trimpath -o iggen .` (`task build`)
- Embedded default templates: `internal/templates/defaults.json` (`//go:embed`)

## Development Workflow (TDD)

This project follows **TDD**. Keep the order:

1. **Write the test first** — add a failing test in the target package's `internal/<pkg>/*_test.go`.
2. **Run the test** — confirm it fails.
3. **Minimal implementation** — write the least code that makes the test pass.
4. **Refactor** — remove duplication, improve readability, then confirm tests still pass.

### Running Tests

```bash
go test ./... -race
```

All changes must pass `go test ./... -race`. Do not add new features without tests. When using
`task`, run `task test` (`go vet ./...` + `go test ./...`) and `task test-race`. As in CI,
`gofmt -l .` checks and `go vet ./...` must also pass.

### Test Layout

- `internal/cli/*_test.go` — CLI contract E2E (exit codes, stdout/stderr split, `--json`,
  cache refresh)
- `internal/detect/*_test.go` — language detection logic
- `internal/ignore/*_test.go` — shared scanner exclusion rules
- `internal/output/*_test.go` — file output/overwrite policy
- `internal/templates/*_test.go` — template store (load/save/merge/render)
- `internal/paths/*_test.go` — user data directory resolution
- `internal/gitignoreio/*_test.go` — API client input validation/endpoint parsing
- `internal/scan/*_test.go` — AI context scan
- `internal/report/*_test.go` — `--json` contract and secret input
- `internal/secret/*_test.go` — secret file/stdin input
- `internal/ai/*_test.go` — LLM response parsing
- `internal/buildinfo/*_test.go` — version/build info
- `tools/generate_sbom.py --selftest` — release SBOM generator self-test

### Test Rules

- **Tests do not depend on external networks.** If HTTP is needed, start a `127.0.0.1` loopback
  mock server with `net/http/httptest` and point `IGGEN_API_BASE_URL` at it (see
  `internal/cli` tests). Put a local guard at test start that blocks real API calls.
- Filesystem tests use `t.TempDir()` and clean up.
- Isolate environment variable changes with `t.Setenv()` and restore them at test end
  (especially `IGGEN_API_BASE_URL`).
- New features must add a failing test first, registered in the same package's `*_test.go`.

## CLI Contract (update docs and tests together on change)

`Run()` in `internal/cli` is the single entry point; `main.go` only calls it.

- **Exit codes** (`internal/exitcode`): `0` success, `1` general error, `2` usage/input error,
  `3` network error, `4` partial failure. New failure paths use `exitcode` constants, not magic
  numbers.
- **Streams**: results on stdout; progress/warnings/errors on stderr (`wcli`). Do not mix
  results into stdout.
- **Prompts**: in non-TTY or `--no-input`, do not show prompts; tell the user the required
  flag and fail with `2`. Destructive operations must be runnable non-interactively with
  `-y/--yes`.
- **Secrets**: never accept secrets as CLI flags. Use a file (`--ai-api-key-file`) or stdin
  (`--ai-api-key-stdin`).
- Keep flag/subcommand changes additive; before removing anything, add a deprecation warning.
- Changing exit codes, flags, or environment variables requires updating `README.md` (exit code
  table, I/O contract) and `CHANGELOG.md` in the same commit.

## Code Style

- Formatter: `gofmt`
- Static checks: `go vet`, (optional) `golangci-lint`

```bash
gofmt -w .
go vet ./...
```

- `task lint` runs the `gofmt` check and `go vet ./...`.
- Write comments only when the **why** is needed, and keep them brief. No step numbers,
  self-descriptions, agent commentary, or change-history narration.
- Wrap errors with context (`fmt.Errorf("...: %w", err)`); never swallow them.
- Keep one spelling per concept.

## Commit Conventions

Commit messages use an English Conventional Commits prefix with a Korean summary.

## Version and Release

- The single source of version is `const Version = "0.5.0"` in
  `internal/buildinfo/version.go`, used by `--version`.
- When bumping the version, keep **`internal/buildinfo/version.go`, `CHANGELOG.md`, and the git
  tag** consistent. The release workflow fails on mismatch.
- Release notes follow [Keep a Changelog](https://keepachangelog.com/) format
  (Added/Changed/Fixed/Security).
- Releases run only in CI and attach a SHA-256, SPDX SBOM, and build provenance. The SBOM is
  generated by `tools/generate_sbom.py` from `go.sum` as a dependency list
  (`pkg:golang/<module>@<version>` purls; `--asset`, `--gosum go.sum`,
  `--out <asset>.spdx.json`). Do not revert to scanning only the binary (which hides
  dependencies). Keep `--selftest`.
- GitHub Actions are pinned to **commit SHAs**, not moving tags (`@v4`).

## Supply Chain / Reproducibility

- Dependencies are pinned in `go.mod`/`go.sum` by exact module version, not tags
  (`github.com/wkqco33/wcli v0.2.3`, `github.com/wkqco33/LLM_client_go v0.2.0`).
- To bump a dependency, release and push that repository first, update `go.mod`/`go.sum`, then
  pass the full test suite (`go test ./... -race`).
- Builds use `-trimpath`; `replace` in `go.mod` is for local development only (never commit it).

## Notes

- `internal/templates/defaults.json` is a **generated file** produced by
  `tools/fetch_defaults.py`. Do not edit it directly; regenerate with the script. It is
  embedded via `//go:embed`.
- Generation order: **API → user cache (`$XDG_DATA_HOME/iggen/templates.json`) → embedded
  defaults**.
- The API client (`internal/gitignoreio`) verifies the server certificate against the system CA
  store over HTTPS. Do not disable verification. `http://` is allowed only for local testing via
  `IGGEN_API_BASE_URL`.
- Some templates in the gitignore.io list have no individual endpoint (e.g. `php`) and return
  404. Skip those templates with a warning (`update` exits with code 4).
- LLM providers: `ollama` (default), `openai`, `azure`, `custom` (OpenAI-compatible). Local ONNX
  inference is not supported; `--ai-provider onnx` fails as an unsupported provider.
- `ppm.json` follows the
  [PACKAGE_GUIDE.md](https://raw.githubusercontent.com/wkqco33/package_manager/refs/heads/master/PACKAGE_GUIDE.md)
  rules.

## Performance Considerations

- Keep the extension map in `internal/detect` static and minimize allocations and normalization
  on the hot path (called per file). Perform case normalization only once per lookup.
- Parse embedded templates (`defaults.json`) once via `sync.Once` (or `init`) and reuse them.
  Do not reparse on repeated calls.
- Keep the `internal/ignore` exclusion list **sorted** and use binary search
  (`sort.SearchStrings`); `internal/ignore` tests verify this.
- `effective_store()` (merging user cache + embedded defaults) is called only when the API
  fails, so file I/O cost is absent from the normal path.
- AI context scanning shares exclusion rules with the detector and limits large files/trees by
  sampling.
