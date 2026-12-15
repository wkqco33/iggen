// Package gitignoreio fetches .gitignore templates from the gitignore.io HTTP API.
package gitignoreio

import (
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	// DefaultBaseURL is the gitignore.io (Toptal) endpoint.
	DefaultBaseURL = "https://www.toptal.com"
	apiPrefix      = "/developers/gitignore/api"

	defaultRetries = 2
	maxRetries     = 5
	requestTimeout = 10 * time.Second
)

// Result is the outcome of an API call. Body holds the response body on success and
// the error description on failure.
type Result struct {
	Success bool
	Body    string
}

// Endpoint is a parsed API base URL.
type Endpoint struct {
	TLS      bool
	Host     string // host[:port]
	BasePath string
}

// ParseEndpoint splits a base URL into scheme/TLS, host and base path. Trailing
// slashes are removed from the base path; a URL without a scheme defaults to TLS.
func ParseEndpoint(raw string) Endpoint {
	ep := Endpoint{TLS: true}
	rest := raw
	switch {
	case strings.HasPrefix(rest, "http://"):
		ep.TLS = false
		rest = strings.TrimPrefix(rest, "http://")
	case strings.HasPrefix(rest, "https://"):
		ep.TLS = true
		rest = strings.TrimPrefix(rest, "https://")
	}
	if slash := strings.Index(rest, "/"); slash >= 0 {
		ep.Host = rest[:slash]
		ep.BasePath = strings.TrimRight(rest[slash:], "/")
	} else {
		ep.Host = rest
	}
	return ep
}

// URL builds the request URL for path.
func (e Endpoint) URL(path string) string {
	scheme := "http"
	if e.TLS {
		scheme = "https"
	}
	return scheme + "://" + e.Host + e.BasePath + path
}

// Client calls the gitignore.io API with bounded retries.
type Client struct {
	BaseURL    string
	Retries    int
	HTTPClient *http.Client
}

// NewClient builds a client for baseURL with the given retry count. A nil
// httpClient uses a client with a 10 second timeout. Retries are clamped to 0..5.
func NewClient(baseURL string, retries int, httpClient *http.Client) *Client {
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}
	if retries < 0 {
		retries = 0
	}
	if retries > maxRetries {
		retries = maxRetries
	}
	if httpClient == nil {
		httpClient = &http.Client{Timeout: requestTimeout}
	}
	return &Client{BaseURL: baseURL, Retries: retries, HTTPClient: httpClient}
}

// FromEnv builds a client from IGGEN_API_BASE_URL and IGGEN_API_RETRIES.
func FromEnv() *Client {
	return NewClient(apiBaseURL(), retryCount(), nil)
}

func apiBaseURL() string {
	if value := os.Getenv("IGGEN_API_BASE_URL"); value != "" {
		return value
	}
	return DefaultBaseURL
}

func retryCount() int {
	raw := strings.TrimSpace(os.Getenv("IGGEN_API_RETRIES"))
	if raw == "" {
		return defaultRetries
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return defaultRetries
	}
	if value < 0 {
		value = 0
	}
	if value > maxRetries {
		value = maxRetries
	}
	return value
}

// IsValidTemplateName reports whether name is safe to embed in an API path.
// Allowed characters are [A-Za-z0-9+#._-] with a length of 1..64.
func IsValidTemplateName(name string) bool {
	if len(name) == 0 || len(name) > 64 {
		return false
	}
	for i := 0; i < len(name); i++ {
		c := name[i]
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9':
		case c == '+' || c == '-' || c == '_' || c == '.' || c == '#':
		default:
			return false
		}
	}
	return true
}

// FetchGitignore fetches the combined .gitignore content for a set of templates.
func (c *Client) FetchGitignore(templates []string) Result {
	if len(templates) == 0 {
		return Result{Success: false, Body: "no templates specified"}
	}
	sorted := append([]string(nil), templates...)
	sort.Strings(sorted)
	for _, name := range sorted {
		if !IsValidTemplateName(name) {
			return Result{Success: false, Body: "invalid template name: " + name}
		}
	}
	return c.get(apiPrefix + "/" + strings.Join(sorted, ","))
}

// FetchTemplateList fetches the comma-separated list of all available template names.
func (c *Client) FetchTemplateList() Result {
	return c.get(apiPrefix + "/list")
}

// FetchTemplate fetches the .gitignore content for a single template.
func (c *Client) FetchTemplate(name string) Result {
	if name == "" {
		return Result{Success: false, Body: "empty template name"}
	}
	if !IsValidTemplateName(name) {
		return Result{Success: false, Body: "invalid template name: " + name}
	}
	return c.get(apiPrefix + "/" + name)
}

type attemptResult struct {
	success bool
	body    string
	retry   bool
}

func (c *Client) get(path string) Result {
	url := ParseEndpoint(c.BaseURL).URL(path)
	var last attemptResult
	for attempt := 0; attempt <= c.Retries; attempt++ {
		last = c.attempt(url)
		if last.success {
			return Result{Success: true, Body: last.body}
		}
		if !last.retry || attempt == c.Retries {
			break
		}
		backoff(attempt)
	}
	return Result{Success: false, Body: last.body}
}

func (c *Client) attempt(url string) attemptResult {
	resp, err := c.HTTPClient.Get(url)
	if err != nil {
		return attemptResult{body: "connection failed: " + err.Error(), retry: true}
	}
	defer resp.Body.Close()

	body, readErr := io.ReadAll(resp.Body)
	if readErr != nil {
		return attemptResult{body: "connection failed: " + readErr.Error(), retry: true}
	}
	if resp.StatusCode != http.StatusOK {
		return attemptResult{
			body:  fmt.Sprintf("HTTP %d", resp.StatusCode),
			retry: resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500,
		}
	}
	if len(body) == 0 {
		return attemptResult{body: "empty response from API"}
	}
	return attemptResult{success: true, body: string(body)}
}

// backoff waits 200ms * 2^attempt plus up to 100ms of jitter to avoid a thundering herd.
func backoff(attempt int) {
	base := 200 * (1 << attempt)
	jitter := rand.IntN(100)
	time.Sleep(time.Duration(base+jitter) * time.Millisecond)
}
