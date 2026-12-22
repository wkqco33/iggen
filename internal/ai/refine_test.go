package ai

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	llm "github.com/wkqco33/LLM_client_go"
	"github.com/wkqco33/LLM_client_go/ollama"
	"github.com/wkqco33/LLM_client_go/retry"

	"github.com/wkqco33/iggen/internal/scan"
)

func TestBuildRefinePrompt(t *testing.T) {
	ctx := scan.ProjectContext{
		DetectedBuildFiles: []string{"CMakeLists.txt", ".env"},
		SampleFileTree:     []string{"src/main.cpp", "include/main.hpp"},
		ExtensionCounts:    map[string]int{".cpp": 1, ".hpp": 1},
	}

	prompt := BuildRefinePrompt("# Base template\nbuild/\n", ctx)
	for _, want := range []string{
		"CMakeLists.txt", ".env", "src/main.cpp", "# Base template", "- .cpp: 1", "- .hpp: 1",
	} {
		if !strings.Contains(prompt, want) {
			t.Errorf("prompt does not contain %q", want)
		}
	}
}

func TestCleanLLMGitignoreOutput(t *testing.T) {
	// Markdown code block with a language tag, plus trailing prose.
	input1 := "Here is the customized file:\n```gitignore\n# custom\n*.log\n```\nHope this helps!"
	cleaned1 := CleanLLMGitignoreOutput(input1)
	if strings.Contains(cleaned1, "```") || strings.Contains(cleaned1, "Hope this helps") {
		t.Errorf("fence or trailing prose leaked: %q", cleaned1)
	}
	if !strings.Contains(cleaned1, "*.log") {
		t.Errorf("content lost: %q", cleaned1)
	}

	// Markdown code block without a language tag.
	if got := CleanLLMGitignoreOutput("```\n*.tmp\n*.bak\n```"); got != "*.tmp\n*.bak\n" {
		t.Errorf("cleaned = %q, want *.tmp\\n*.bak\\n", got)
	}

	// Plain text without code blocks is returned unchanged.
	const plain = "# Comment\n*.obj\n"
	if got := CleanLLMGitignoreOutput(plain); got != plain {
		t.Errorf("cleaned = %q, want unchanged", got)
	}
}

func TestParseRefineResponseWithSummary(t *testing.T) {
	response := "### SUMMARY\n- Added CMake build artifacts\n- Added .env ignore rule\n\n" +
		"### GITIGNORE\n```gitignore\n# CMake\nbuild/\n.env\n```\n"
	summary, gitignore := ParseRefineResponse(response)

	if !strings.Contains(summary, "Added CMake build artifacts") {
		t.Errorf("summary = %q", summary)
	}
	if !strings.Contains(summary, "Added .env ignore rule") {
		t.Errorf("summary = %q", summary)
	}
	if !strings.Contains(gitignore, "build/") || !strings.Contains(gitignore, ".env") {
		t.Errorf("gitignore = %q", gitignore)
	}
	if strings.Contains(gitignore, "```") {
		t.Errorf("code fence leaked: %q", gitignore)
	}
}

func chatServer(t *testing.T, status int, content string) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if status != http.StatusOK {
			http.Error(w, "upstream failure", status)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id":     "chatcmpl-test",
			"object": "chat.completion",
			"choices": []map[string]any{{
				"index": 0,
				"message": map[string]any{
					"role":    "assistant",
					"content": content,
				},
				"finish_reason": "stop",
			}},
		})
	}))
	t.Cleanup(server.Close)
	return server
}

func testClient(server *httptest.Server) llm.Client {
	return ollama.New(ollama.Config{
		BaseURL:     server.URL + "/v1",
		RetryPolicy: &retry.Policy{},
	})
}

func TestRefineWithMockSuccess(t *testing.T) {
	server := chatServer(t, http.StatusOK,
		"```gitignore\n# Refined by AI\n*.log\nbuild/\n.env\n```")
	ctx := scan.ProjectContext{DetectedBuildFiles: []string{"CMakeLists.txt"}}

	result := RefineGitignoreWithClient(context.Background(), testClient(server), "build/\n", ctx,
		Config{Model: "deepseek-v4.1-flash:1214-cloud"})
	if !result.Success {
		t.Fatalf("refine failed: %s", result.ErrorMessage)
	}
	if result.ErrorMessage != "" {
		t.Errorf("error message = %q, want empty", result.ErrorMessage)
	}
	if !strings.Contains(result.Content, "# Refined by AI") ||
		!strings.Contains(result.Content, ".env") {
		t.Errorf("content = %q", result.Content)
	}
	if strings.Contains(result.Content, "```") {
		t.Errorf("code fence leaked: %q", result.Content)
	}
}

func TestRefineWithSummary(t *testing.T) {
	server := chatServer(t, http.StatusOK,
		"### SUMMARY\n- Tailored for C++ and CMake\n\n### GITIGNORE\n```gitignore\nbuild/\n*.o\n```")
	ctx := scan.ProjectContext{}

	result := RefineGitignoreWithClient(context.Background(), testClient(server), "build/\n", ctx,
		Config{Model: "deepseek-v4.1-flash:1214-cloud"})
	if !result.Success {
		t.Fatalf("refine failed: %s", result.ErrorMessage)
	}
	if !strings.Contains(result.Summary, "Tailored for C++ and CMake") {
		t.Errorf("summary = %q", result.Summary)
	}
	if !strings.Contains(result.Content, "build/") {
		t.Errorf("content = %q", result.Content)
	}
}

func TestRefineFailureIsGraceful(t *testing.T) {
	server := chatServer(t, http.StatusInternalServerError, "")
	ctx := scan.ProjectContext{}

	result := RefineGitignoreWithClient(context.Background(), testClient(server), "build/\n", ctx,
		Config{Model: "deepseek-v4.1-flash:1214-cloud"})
	if result.Success {
		t.Fatal("refine must fail on an upstream error")
	}
	if result.ErrorMessage == "" {
		t.Error("error message must describe the failure")
	}
	if result.Content != "" {
		t.Errorf("content = %q, want empty", result.Content)
	}
}

func TestDefaults(t *testing.T) {
	config := withDefaults(Config{})
	if config.Provider != "ollama" {
		t.Errorf("default provider = %q, want ollama", config.Provider)
	}
	if config.Model != "deepseek-v4.1-flash:1214-cloud" {
		t.Errorf("default model = %q, want deepseek-v4.1-flash:1214-cloud", config.Model)
	}
	if config.BaseURL != "http://localhost:11434" {
		t.Errorf("default base URL = %q", config.BaseURL)
	}
	if config.TimeoutMS != 45000 {
		t.Errorf("default timeout = %d, want 45000", config.TimeoutMS)
	}
}

func TestOllamaBaseURLNormalization(t *testing.T) {
	cases := map[string]string{
		"http://localhost:11434":     "http://localhost:11434/v1",
		"http://localhost:11434/":    "http://localhost:11434/v1",
		"http://localhost:11434/v1":  "http://localhost:11434/v1",
		"127.0.0.1:11434":            "http://127.0.0.1:11434/v1",
		"https://ollama.example.com": "https://ollama.example.com/v1",
	}
	for input, want := range cases {
		if got := ollamaBaseURL(input); got != want {
			t.Errorf("ollamaBaseURL(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestUnsupportedProvider(t *testing.T) {
	result := RefineGitignore(context.Background(), "build/\n", scan.ProjectContext{},
		Config{Provider: "onnx"})
	if result.Success {
		t.Fatal("unsupported provider must fail")
	}
	if !strings.Contains(result.ErrorMessage, "Unsupported LLM provider: onnx") {
		t.Errorf("error message = %q", result.ErrorMessage)
	}
}

func TestRefineGitignoreNormalizesOllamaBaseURL(t *testing.T) {
	var path string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{{
				"index":   0,
				"message": map[string]any{"role": "assistant", "content": "build/\n"},
			}},
		})
	}))
	t.Cleanup(server.Close)

	result := RefineGitignore(context.Background(), "build/\n", scan.ProjectContext{},
		Config{Provider: "ollama", BaseURL: server.URL})
	if !result.Success {
		t.Fatalf("refine failed: %s", result.ErrorMessage)
	}
	if path != "/v1/chat/completions" {
		t.Errorf("request path = %q, want /v1/chat/completions", path)
	}
}
