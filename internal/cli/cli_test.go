package cli

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"

	"github.com/wkqco33/iggen/internal/buildinfo"
	"github.com/wkqco33/iggen/internal/exitcode"
	"github.com/wkqco33/iggen/internal/templates"
)

// CLI contract tests: Run is called in-process and exit codes, stdout/stderr
// separation and the machine-readable output are verified. HTTP only talks to a
// 127.0.0.1 mock server, so no external network is needed.

const pythonOnly = "# python\n__pycache__/\n"

type runResult struct {
	code int
	out  string
	err  string
}

func runCLI(args ...string) runResult {
	// The harness always passes --no-input: a TTY runner would otherwise block on the
	// confirmation prompt when the output file exists.
	full := append([]string{"--no-input"}, args...)
	var out, errBuf bytes.Buffer
	code := Run(full, &out, &errBuf, strings.NewReader(""))
	return runResult{code: code, out: out.String(), err: errBuf.String()}
}

func setDataDir(t *testing.T, dir string) {
	t.Helper()
	switch runtime.GOOS {
	case "windows":
		t.Setenv("APPDATA", dir)
	case "darwin":
		t.Setenv("HOME", dir)
	default:
		t.Setenv("XDG_DATA_HOME", dir)
	}
}

func makeTempDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	return dir
}

type jsonResult struct {
	Status      string   `json:"status"`
	DryRun      bool     `json:"dry_run"`
	Output      string   `json:"output"`
	Templates   []string `json:"templates"`
	Source      string   `json:"source"`
	Missing     []string `json:"missing"`
	AIRequested bool     `json:"ai_requested"`
	AIApplied   bool     `json:"ai_applied"`
	Content     string   `json:"content"`
	Error       string   `json:"error"`
	Fetched     int      `json:"fetched"`
	Failed      int      `json:"failed"`
	CachePath   string   `json:"cache_path"`
}

func parseJSON(t *testing.T, text string) jsonResult {
	t.Helper()
	var result jsonResult
	if err := json.Unmarshal([]byte(text), &result); err != nil {
		t.Fatalf("invalid JSON output: %v\n%s", err, text)
	}
	return result
}

// assertLocalAPI guards against a test accidentally calling the real gitignore.io API.
func assertLocalAPI(t *testing.T) {
	t.Helper()
	base := os.Getenv("IGGEN_API_BASE_URL")
	if !strings.HasPrefix(base, "http://127.0.0.1:") {
		t.Fatalf("IGGEN_API_BASE_URL = %q, want a loopback mock server", base)
	}
}

type mockAPI struct {
	server *httptest.Server

	mu             sync.Mutex
	listBody       string
	listStatus     int
	templateStatus int
	templates      map[string]string
	requests       int
}

func newMockAPI(t *testing.T) *mockAPI {
	t.Helper()
	api := &mockAPI{
		listBody:       "python,node",
		listStatus:     http.StatusOK,
		templateStatus: http.StatusOK,
		templates: map[string]string{
			"python":           "# python\n__pycache__/\n",
			"node":             "# node\nnode_modules/\n",
			"linux":            "# linux\n",
			"macos":            "# macos\n",
			"visualstudiocode": "# vscode\n",
			"windows":          "# windows\n",
		},
	}
	api.server = httptest.NewServer(http.HandlerFunc(api.handle))
	t.Cleanup(api.server.Close)
	return api
}

func (m *mockAPI) baseURL() string {
	return m.server.URL
}

func (m *mockAPI) handle(w http.ResponseWriter, r *http.Request) {
	const prefix = "/developers/gitignore/api/"
	if !strings.HasPrefix(r.URL.Path, prefix) {
		http.NotFound(w, r)
		return
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	m.requests++
	target := strings.TrimPrefix(r.URL.Path, prefix)

	if target == "list" {
		w.WriteHeader(m.listStatus)
		_, _ = io.WriteString(w, m.listBody)
		return
	}
	if content, ok := m.templates[target]; ok {
		w.WriteHeader(m.templateStatus)
		_, _ = io.WriteString(w, content)
		return
	}
	// fetch_gitignore requests "python,linux" as one comma-separated target.
	var combined strings.Builder
	for _, name := range strings.Split(target, ",") {
		content, ok := m.templates[name]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			_, _ = io.WriteString(w, "Not Found")
			return
		}
		combined.WriteString(content)
	}
	w.WriteHeader(m.templateStatus)
	_, _ = io.WriteString(w, combined.String())
}

func (m *mockAPI) setTemplateStatus(status int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.templateStatus = status
}

func (m *mockAPI) setListStatus(status int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.listStatus = status
}

func (m *mockAPI) setListBody(body string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.listBody = body
}

func (m *mockAPI) requestCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.requests
}

func TestCLIContract(t *testing.T) {
	api := newMockAPI(t)
	t.Setenv("IGGEN_API_BASE_URL", api.baseURL())
	t.Setenv("IGGEN_API_RETRIES", "0")
	setDataDir(t, makeTempDir(t))

	t.Run("version flag", func(t *testing.T) {
		result := runCLI("--version")
		if result.code != exitcode.OK {
			t.Fatalf("code = %d, want 0", result.code)
		}
		if !strings.Contains(result.out, buildinfo.Version) {
			t.Errorf("stdout = %q, want the version %q", result.out, buildinfo.Version)
		}
		if result.err != "" {
			t.Errorf("stderr = %q, want empty", result.err)
		}
	})

	t.Run("help lists docs and exit codes", func(t *testing.T) {
		result := runCLI("--help")
		if result.code != exitcode.OK {
			t.Fatalf("code = %d, want 0", result.code)
		}
		for _, want := range []string{
			"Usage:", "https://github.com/wkqco33/iggen", "Exit codes",
		} {
			if !strings.Contains(result.out, want) {
				t.Errorf("help output is missing %q", want)
			}
		}
	})

	t.Run("dry run keeps stdout clean", func(t *testing.T) {
		assertLocalAPI(t)
		before := api.requestCount()
		result := runCLI("--dry-run", "-l", "python", "--no-defaults")
		if result.code != exitcode.OK {
			t.Fatalf("code = %d, want 0", result.code)
		}
		if result.out != pythonOnly {
			t.Errorf("stdout = %q, want %q", result.out, pythonOnly)
		}
		if !strings.Contains(result.err, "[INFO") {
			t.Errorf("stderr = %q, want [INFO logs", result.err)
		}
		if strings.Contains(result.err, "__pycache__") {
			t.Errorf("logs must not leak the content: %q", result.err)
		}
		if api.requestCount() <= before {
			t.Error("dry-run must call the API")
		}
	})

	t.Run("quiet silences stderr", func(t *testing.T) {
		assertLocalAPI(t)
		result := runCLI("--dry-run", "--quiet", "-l", "python", "--no-defaults")
		if result.code != exitcode.OK {
			t.Fatalf("code = %d, want 0", result.code)
		}
		if result.out != pythonOnly {
			t.Errorf("stdout = %q, want %q", result.out, pythonOnly)
		}
		if result.err != "" {
			t.Errorf("stderr = %q, want empty", result.err)
		}
	})

	t.Run("json dry run is machine readable", func(t *testing.T) {
		assertLocalAPI(t)
		result := runCLI("--json", "--dry-run", "-l", "python", "--no-defaults")
		if result.code != exitcode.OK {
			t.Fatalf("code = %d, want 0", result.code)
		}
		parsed := parseJSON(t, result.out)
		if parsed.Status != "ok" || !parsed.DryRun || parsed.Source != "api" {
			t.Errorf("parsed = %+v", parsed)
		}
		if parsed.Content != pythonOnly {
			t.Errorf("content = %q, want %q", parsed.Content, pythonOnly)
		}
		if len(parsed.Templates) != 1 || parsed.Templates[0] != "python" {
			t.Errorf("templates = %v, want [python]", parsed.Templates)
		}
		if !strings.Contains(result.err, "[INFO") {
			t.Errorf("stderr = %q, want [INFO logs", result.err)
		}
	})

	t.Run("invalid template name rejected before network", func(t *testing.T) {
		assertLocalAPI(t)
		before := api.requestCount()
		invalid := []string{"../etc", "python/../x", "a b", strings.Repeat("x", 70)}
		for _, bad := range invalid {
			result := runCLI("--dry-run", "-l", bad, "--no-defaults")
			if result.code != exitcode.UsageError {
				t.Errorf("template %q: code = %d, want 2", bad, result.code)
			}
			if result.out != "" {
				t.Errorf("template %q: stdout = %q, want empty", bad, result.out)
			}
		}
		if api.requestCount() != before {
			t.Error("invalid template names must be rejected before any HTTP request")
		}
	})

	t.Run("usage errors return exit code 2", func(t *testing.T) {
		if result := runCLI("--nope"); result.code != exitcode.UsageError {
			t.Errorf("unknown flag: code = %d, want 2", result.code)
		}
		positional := runCLI("extra-arg", "--dry-run")
		if positional.code != exitcode.UsageError {
			t.Errorf("positional arg: code = %d, want 2", positional.code)
		}
		if !strings.Contains(positional.err, "unexpected argument") {
			t.Errorf("stderr = %q, want 'unexpected argument'", positional.err)
		}
		if result := runCLI("--output"); result.code != exitcode.UsageError {
			t.Errorf("missing flag value: code = %d, want 2", result.code)
		}
		if result := runCLI("update", "--nope"); result.code != exitcode.UsageError {
			t.Errorf("update unknown flag: code = %d, want 2", result.code)
		}
	})

	t.Run("existing file needs confirmation without tty", func(t *testing.T) {
		dir := makeTempDir(t)
		target := filepath.Join(dir, ".gitignore")
		if err := os.WriteFile(target, []byte("old content\n"), 0o644); err != nil {
			t.Fatalf("write: %v", err)
		}

		refused := runCLI("-o", target, "-l", "python", "--no-defaults")
		if refused.code != exitcode.UsageError {
			t.Fatalf("code = %d, want 2", refused.code)
		}
		if !strings.Contains(refused.err, "-y/--yes") {
			t.Errorf("stderr = %q, want -y/--yes guidance", refused.err)
		}
		if content, _ := os.ReadFile(target); string(content) != "old content\n" {
			t.Errorf("existing file was modified: %q", string(content))
		}

		forced := runCLI("-y", "-o", target, "-l", "python", "--no-defaults")
		if forced.code != exitcode.OK {
			t.Fatalf("forced code = %d, want 0", forced.code)
		}
		if content, _ := os.ReadFile(target); string(content) != pythonOnly {
			t.Errorf("content = %q, want %q", string(content), pythonOnly)
		}
	})

	t.Run("legacy dry run alias warns", func(t *testing.T) {
		result := runCLI("-d", "-l", "python", "--no-defaults")
		if result.code != exitcode.OK {
			t.Fatalf("code = %d, want 0", result.code)
		}
		if result.out != pythonOnly {
			t.Errorf("stdout = %q, want %q", result.out, pythonOnly)
		}
		if !strings.Contains(result.err, "deprecated") {
			t.Errorf("stderr = %q, want a deprecation warning", result.err)
		}
	})

	t.Run("api key file missing is a usage error", func(t *testing.T) {
		result := runCLI("--ai", "--ai-api-key-file", filepath.Join(t.TempDir(), "missing"),
			"--dry-run", "-l", "python", "--no-defaults")
		if result.code != exitcode.UsageError {
			t.Fatalf("code = %d, want 2", result.code)
		}
		if !strings.Contains(result.err, "could not read API key file") {
			t.Errorf("stderr = %q", result.err)
		}
	})

	t.Run("api failure falls back to builtin", func(t *testing.T) {
		assertLocalAPI(t)
		api.setTemplateStatus(http.StatusInternalServerError)
		result := runCLI("--json", "--dry-run", "-l", "python", "--no-defaults")
		api.setTemplateStatus(http.StatusOK)

		if result.code != exitcode.OK {
			t.Fatalf("code = %d, want 0", result.code)
		}
		parsed := parseJSON(t, result.out)
		if parsed.Source != "local" {
			t.Errorf("source = %q, want local", parsed.Source)
		}
		if !strings.Contains(parsed.Content, "*.py[cod]") {
			t.Errorf("content does not look like the builtin python template: %q", parsed.Content)
		}
	})

	t.Run("unknown template without local fallback is a network error", func(t *testing.T) {
		// Port 1 is never listening, so the connection fails immediately.
		t.Setenv("IGGEN_API_BASE_URL", "http://127.0.0.1:1")
		assertLocalAPI(t)
		result := runCLI("--dry-run", "-l", "definitelynotatemplate", "--no-defaults")
		if result.code != exitcode.NetworkError {
			t.Fatalf("code = %d, want 3", result.code)
		}
		if !strings.Contains(result.err, "No .gitignore content could be produced") {
			t.Errorf("stderr = %q", result.err)
		}
	})

	t.Run("update writes cache and returns zero", func(t *testing.T) {
		assertLocalAPI(t)
		setDataDir(t, makeTempDir(t))
		// gitignore.io wraps its list with newlines; all four names must be parsed.
		api.setListBody("python,node\nlinux,macos")
		t.Cleanup(func() { api.setListBody("python,node") })

		result := runCLI("update", "--json")
		if result.code != exitcode.OK {
			t.Fatalf("code = %d, want 0 (stderr: %s)", result.code, result.err)
		}
		parsed := parseJSON(t, result.out)
		if parsed.Status != "ok" || parsed.Fetched != 4 || parsed.Failed != 0 {
			t.Errorf("parsed = %+v", parsed)
		}
		if _, err := os.Stat(parsed.CachePath); err != nil {
			t.Fatalf("cache file missing: %v", err)
		}
		loaded, ok := templates.LoadStore(parsed.CachePath)
		if !ok {
			t.Fatal("cache file is not loadable")
		}
		if !loaded.Contains("python") {
			t.Error("cache must contain python")
		}
		if loaded.SchemaVersion != templates.SchemaVersion {
			t.Errorf("schema_version = %d, want %d", loaded.SchemaVersion, templates.SchemaVersion)
		}
	})

	t.Run("update partial failure returns 4", func(t *testing.T) {
		setDataDir(t, makeTempDir(t))
		api.setListBody("python,notatemplate")
		t.Cleanup(func() { api.setListBody("python,node") })

		result := runCLI("update", "--json")
		if result.code != exitcode.PartialFailure {
			t.Fatalf("code = %d, want 4", result.code)
		}
		parsed := parseJSON(t, result.out)
		if parsed.Status != "partial" || parsed.Fetched != 1 || parsed.Failed != 1 {
			t.Errorf("parsed = %+v", parsed)
		}
	})

	t.Run("update list failure is a network error", func(t *testing.T) {
		assertLocalAPI(t)
		api.setListStatus(http.StatusServiceUnavailable)
		result := runCLI("update")
		api.setListStatus(http.StatusOK)

		if result.code != exitcode.NetworkError {
			t.Fatalf("code = %d, want 3", result.code)
		}
		if !strings.Contains(result.err, "Failed to fetch template list") {
			t.Errorf("stderr = %q", result.err)
		}
	})
}
