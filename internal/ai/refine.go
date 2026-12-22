// Package ai refines a .gitignore template with an LLM provider.
package ai

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	llm "github.com/wkqco33/LLM_client_go"
	"github.com/wkqco33/LLM_client_go/azure"
	"github.com/wkqco33/LLM_client_go/ollama"
	"github.com/wkqco33/LLM_client_go/openai"

	"github.com/wkqco33/iggen/internal/scan"
)

// Default settings used when a Config field is left empty.
const (
	DefaultProvider    = "ollama"
	DefaultModel       = "deepseek-v4.1-flash:1214-cloud"
	DefaultBaseURL     = "http://localhost:11434"
	DefaultTimeoutMS   = 45000
	defaultTemperature = 0.2
)

// Config holds the LLM connection settings.
type Config struct {
	Provider  string
	Model     string
	BaseURL   string
	APIKey    string
	TimeoutMS int
}

// Result is the outcome of a refinement attempt.
type Result struct {
	Success      bool
	Content      string
	Summary      string
	ErrorMessage string
}

const systemPrompt = "You are an expert developer and Git configuration assistant. Your job is to " +
	"analyze the project context, explain your adjustments under ### SUMMARY in Korean " +
	"(한국어로 작성), and output an optimized, tailored .gitignore file under ### GITIGNORE."

// BuildRefinePrompt renders the user prompt from the project context and base template.
func BuildRefinePrompt(baseTemplate string, ctx scan.ProjectContext) string {
	var b strings.Builder
	b.WriteString("Here is the project information scanned from the repository:\n\n")

	if len(ctx.DetectedBuildFiles) > 0 {
		b.WriteString("Build & Configuration Files:\n")
		for _, file := range ctx.DetectedBuildFiles {
			b.WriteString("- " + file + "\n")
		}
		b.WriteString("\n")
	}

	if len(ctx.ExtensionCounts) > 0 {
		b.WriteString("File Extension Counts:\n")
		extensions := make([]string, 0, len(ctx.ExtensionCounts))
		for ext := range ctx.ExtensionCounts {
			extensions = append(extensions, ext)
		}
		sort.Strings(extensions)
		for _, ext := range extensions {
			b.WriteString(fmt.Sprintf("- %s: %d\n", ext, ctx.ExtensionCounts[ext]))
		}
		b.WriteString("\n")
	}

	if len(ctx.SampleFileTree) > 0 {
		b.WriteString("Repository Sample File Tree:\n")
		for _, path := range ctx.SampleFileTree {
			b.WriteString("- " + path + "\n")
		}
		b.WriteString("\n")
	}

	b.WriteString("Base .gitignore Template (from gitignore.io):\n")
	b.WriteString("```gitignore\n")
	b.WriteString(baseTemplate + "\n")
	b.WriteString("```\n\n")
	b.WriteString("Task:\n")
	b.WriteString("1. 프로젝트 컨텍스트를 분석하여 어떤 조정을 수행했는지 간결하게 한국어(Korean)로 " +
		"요약하세요 (2-4개 불릿 포인트).\n")
	b.WriteString("2. 프로젝트에 최적화된 완전한 .gitignore 파일을 작성하세요.\n\n")
	b.WriteString("Please format your response strictly as follows:\n")
	b.WriteString("### SUMMARY\n")
	b.WriteString("- <한국어 조정 요약 1>\n")
	b.WriteString("- <한국어 조정 요약 2>\n\n")
	b.WriteString("### GITIGNORE\n")
	b.WriteString("```gitignore\n")
	b.WriteString("<rules here>\n")
	b.WriteString("```\n")
	return b.String()
}

// CleanLLMGitignoreOutput extracts the content of the first Markdown code fence.
// Text without a fence is returned unchanged.
func CleanLLMGitignoreOutput(rawOutput string) string {
	start := strings.Index(rawOutput, "```")
	if start < 0 {
		return rawOutput
	}
	newline := strings.IndexByte(rawOutput[start:], '\n')
	if newline < 0 {
		return rawOutput
	}
	codeStart := start + newline + 1
	end := strings.Index(rawOutput[codeStart:], "```")
	if end < 0 {
		return rawOutput[codeStart:]
	}
	return rawOutput[codeStart : codeStart+end]
}

// ParseRefineResponse splits the LLM output into the summary and the .gitignore
// content. When the section tags are missing the whole output is treated as content.
func ParseRefineResponse(rawOutput string) (summary, gitignore string) {
	const summaryTag = "### SUMMARY"
	const gitignoreTag = "### GITIGNORE"

	summaryPos := strings.Index(rawOutput, summaryTag)
	gitignorePos := strings.Index(rawOutput, gitignoreTag)
	if summaryPos >= 0 && gitignorePos >= 0 && gitignorePos > summaryPos {
		summary = strings.TrimSpace(rawOutput[summaryPos+len(summaryTag) : gitignorePos])
		gitignore = CleanLLMGitignoreOutput(rawOutput[gitignorePos+len(gitignoreTag):])
		return summary, gitignore
	}
	return "", CleanLLMGitignoreOutput(rawOutput)
}

// RefineGitignoreWithClient refines baseTemplate using an already constructed client.
func RefineGitignoreWithClient(ctx context.Context, client llm.Client, baseTemplate string,
	projectCtx scan.ProjectContext, config Config) Result {
	config = withDefaults(config)

	temperature := defaultTemperature
	messages := []llm.Message{
		{Role: llm.RoleSystem, Content: systemPrompt},
		{Role: llm.RoleUser, Content: BuildRefinePrompt(baseTemplate, projectCtx)},
	}
	response, err := client.Complete(ctx, llm.ChatRequest{
		Model:       config.Model,
		Messages:    messages,
		Temperature: &temperature,
	})
	if err != nil {
		return Result{ErrorMessage: err.Error()}
	}
	if len(response.Choices) == 0 || response.Choices[0].Message.Content == "" {
		return Result{ErrorMessage: "LLM returned empty response content"}
	}

	summary, gitignore := ParseRefineResponse(response.Choices[0].Message.Content)
	return Result{Success: true, Content: gitignore, Summary: summary}
}

// RefineGitignore creates the provider client and refines baseTemplate. Failures
// are reported in Result so the caller can fall back to the base template.
func RefineGitignore(ctx context.Context, baseTemplate string, projectCtx scan.ProjectContext,
	config Config) Result {
	config = withDefaults(config)

	client, err := newClient(config)
	if err != nil {
		return Result{ErrorMessage: err.Error()}
	}
	return RefineGitignoreWithClient(ctx, client, baseTemplate, projectCtx, config)
}

func withDefaults(config Config) Config {
	if config.Provider == "" {
		config.Provider = DefaultProvider
	}
	if config.Model == "" {
		config.Model = DefaultModel
	}
	if config.BaseURL == "" {
		config.BaseURL = DefaultBaseURL
	}
	if config.TimeoutMS <= 0 {
		config.TimeoutMS = DefaultTimeoutMS
	}
	return config
}

func newClient(config Config) (llm.Client, error) {
	timeout := time.Duration(config.TimeoutMS) * time.Millisecond
	switch config.Provider {
	case "ollama":
		return ollama.New(ollama.Config{
			BaseURL: ollamaBaseURL(config.BaseURL),
			Timeout: timeout,
		}), nil
	case "openai":
		return openai.New(openai.Config{
			APIKey:  config.APIKey,
			BaseURL: config.BaseURL,
			Timeout: timeout,
		}), nil
	case "azure":
		return azure.New(azure.Config{
			Endpoint: config.BaseURL,
			APIKey:   config.APIKey,
			Timeout:  timeout,
		}), nil
	case "custom":
		return openai.New(openai.Config{
			APIKey:  config.APIKey,
			BaseURL: config.BaseURL,
			Timeout: timeout,
		}), nil
	default:
		return nil, fmt.Errorf("Unsupported LLM provider: %s", config.Provider)
	}
}

// ollamaBaseURL points the OpenAI-compatible Ollama client at the /v1 endpoint.
// The --ai-base-url default (http://localhost:11434) carries no /v1 suffix, and
// OLLAMA_HOST is commonly written without a scheme (127.0.0.1:11434).
func ollamaBaseURL(raw string) string {
	if !strings.Contains(raw, "://") {
		raw = "http://" + raw
	}
	trimmed := strings.TrimRight(raw, "/")
	if strings.HasSuffix(trimmed, "/v1") {
		return trimmed
	}
	return trimmed + "/v1"
}
