package gitignoreio

import (
	"net/http"
	"strings"
	"testing"
)

// These tests exercise only the non-network code paths so they run offline.

func TestFetchGitignoreEmptyTemplates(t *testing.T) {
	client := NewClient(DefaultBaseURL, 0, nil)
	result := client.FetchGitignore(nil)
	if result.Success {
		t.Fatal("empty template set must fail")
	}
	if result.Body != "no templates specified" {
		t.Errorf("body = %q, want 'no templates specified'", result.Body)
	}
}

func TestFetchTemplateEmptyName(t *testing.T) {
	client := NewClient(DefaultBaseURL, 0, nil)
	result := client.FetchTemplate("")
	if result.Success {
		t.Fatal("empty template name must fail")
	}
	if result.Body != "empty template name" {
		t.Errorf("body = %q, want 'empty template name'", result.Body)
	}
}

func TestTemplateNameValidation(t *testing.T) {
	valid := []string{
		"python", "c++", "visualstudiocode", "appcode+iml", "1c-bitrix", strings.Repeat("a", 64),
	}
	for _, name := range valid {
		if !IsValidTemplateName(name) {
			t.Errorf("IsValidTemplateName(%q) = false, want true", name)
		}
	}

	invalid := []string{
		"", "../etc", "a/b", "a b", "python?x=1", "python\nnode", strings.Repeat("a", 65),
	}
	for _, name := range invalid {
		if IsValidTemplateName(name) {
			t.Errorf("IsValidTemplateName(%q) = true, want false", name)
		}
	}
}

func TestInvalidNamesFailWithoutNetwork(t *testing.T) {
	// Port 1 is never listening: reaching the network would show up as a connection error.
	client := NewClient("http://127.0.0.1:1", 0, nil)

	combined := client.FetchGitignore([]string{"../etc"})
	if combined.Success || !strings.Contains(combined.Body, "invalid template name") {
		t.Errorf("combined result = %+v", combined)
	}

	single := client.FetchTemplate("a/b")
	if single.Success || !strings.Contains(single.Body, "invalid template name") {
		t.Errorf("single result = %+v", single)
	}
}

func TestEndpointParsing(t *testing.T) {
	httpsEP := ParseEndpoint("https://www.toptal.com")
	if !httpsEP.TLS || httpsEP.Host != "www.toptal.com" || httpsEP.BasePath != "" {
		t.Errorf("https endpoint = %+v", httpsEP)
	}

	// http:// disables TLS and is intended for local mock servers only.
	localEP := ParseEndpoint("http://127.0.0.1:8123/")
	if localEP.TLS || localEP.Host != "127.0.0.1:8123" || localEP.BasePath != "" {
		t.Errorf("local endpoint = %+v", localEP)
	}

	prefixEP := ParseEndpoint("https://mirror.example.com/gitignore/")
	if !prefixEP.TLS || prefixEP.Host != "mirror.example.com" || prefixEP.BasePath != "/gitignore" {
		t.Errorf("prefixed endpoint = %+v", prefixEP)
	}

	noSchemeEP := ParseEndpoint("www.toptal.com")
	if !noSchemeEP.TLS || noSchemeEP.Host != "www.toptal.com" {
		t.Errorf("no-scheme endpoint = %+v", noSchemeEP)
	}
}

func TestEndpointURL(t *testing.T) {
	ep := ParseEndpoint("http://127.0.0.1:8123/mirror/")
	want := "http://127.0.0.1:8123/mirror/developers/gitignore/api/list"
	if got := ep.URL("/developers/gitignore/api/list"); got != want {
		t.Errorf("URL = %q, want %q", got, want)
	}
}

func TestRetriesAreClamped(t *testing.T) {
	if got := NewClient("", -1, nil).Retries; got != 0 {
		t.Errorf("negative retries = %d, want 0", got)
	}
	if got := NewClient("", 99, nil).Retries; got != maxRetries {
		t.Errorf("excessive retries = %d, want %d", got, maxRetries)
	}
	if got := NewClient("", 1, &http.Client{}).Retries; got != 1 {
		t.Errorf("retries = %d, want 1", got)
	}
}
