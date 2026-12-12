// Author: Renatus Bernardo, Wolinet AI
package openai

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"webby-builder/internal/models"

	openai "github.com/sashabaranov/go-openai"
	"github.com/sirupsen/logrus"
)

type noCacheTransport struct {
	base http.RoundTripper
}

func (t *noCacheTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	clone := req.Clone(req.Context())
	clone.Header.Set("Cache-Control", "no-cache")
	clone.Header.Set("X-No-Cache", "true")
	base := t.base
	if base == nil {
		base = http.DefaultTransport
	}
	return base.RoundTrip(clone)
}

// Client implements AIProvider using OpenAI or compatible APIs
type Client struct {
	client      *openai.Client
	model       string
	maxTokens   int
	isWolinet   bool
	logger      *logrus.Logger
	retryConfig models.RetryConfig
	onRetry     models.RetryCallback
}

// Ensure Client implements AIProvider
var _ models.AIProvider = (*Client)(nil)

// NewClient creates a new OpenAI client (backward compatible)
func NewClient(apiKey string, model string, maxTokens int) *Client {
	return NewClientWithConfig(models.ProviderConfig{
		APIKey:    apiKey,
		Model:     model,
		MaxTokens: maxTokens,
	}, nil)
}

// NewClientWithConfig creates a client with full configuration
func NewClientWithConfig(cfg models.ProviderConfig, logger *logrus.Logger) *Client {
	return NewClientWithRetry(cfg, logger, models.DefaultRetryConfig(), nil)
}

// NewClientWithRetry creates a client with custom retry configuration
func NewClientWithRetry(cfg models.ProviderConfig, logger *logrus.Logger, retryConfig models.RetryConfig, onRetry models.RetryCallback) *Client {
	var oaiClient *openai.Client

	isWolinet := strings.EqualFold(cfg.ProviderType, "wolinet") || strings.Contains(strings.ToLower(cfg.BaseURL), "wolinet.com")

	if cfg.BaseURL != "" {
		// Custom base URL (for compatible APIs)
		openaiConfig := openai.DefaultConfig(cfg.APIKey)
		openaiConfig.BaseURL = cfg.BaseURL
		if isWolinet {
			openaiConfig.HTTPClient = &http.Client{
				Timeout:   5 * time.Minute,
				Transport: &noCacheTransport{base: http.DefaultTransport},
			}
		}
		oaiClient = openai.NewClientWithConfig(openaiConfig)
	} else {
		// Standard OpenAI
		oaiClient = openai.NewClient(cfg.APIKey)
	}

	model := cfg.Model
	if model == "" {
		model = "gpt-4o"
	}

	maxTokens := cfg.MaxTokens
	if maxTokens == 0 {
		maxTokens = 16384
	}

	return &Client{
		client:      oaiClient,
		model:       model,
		maxTokens:   maxTokens,
		isWolinet:   isWolinet,
		logger:      logger,
		retryConfig: retryConfig,
		onRetry:     onRetry,
	}
}

// SetRetryCallback sets the callback for retry events
func (c *Client) SetRetryCallback(callback models.RetryCallback) {
	c.onRetry = callback
}

// convertMessage converts our Message to OpenAI format
func (c *Client) convertMessage(msg models.Message) openai.ChatCompletionMessage {
	m := openai.ChatCompletionMessage{
		Role:    msg.Role,
		Content: msg.Content,
	}

	if msg.ToolCallID != "" {
		m.ToolCallID = msg.ToolCallID
	}
	if len(msg.ToolCalls) > 0 {
		m.ToolCalls = ConvertToolCallsToOpenAI(msg.ToolCalls)
	}
	return m
}

// convertMessagesForWolinet translates tool_calls + role:tool turns into
// assistant summary + merged user tool-result turns so LiteLLM gateways that
// cache or ignore role:tool messages always advance with full tool visibility
// while still using native structured function calling for new tool calls.
func (c *Client) convertMessagesForWolinet(messages []models.Message) []openai.ChatCompletionMessage {
	out := make([]openai.ChatCompletionMessage, 0, len(messages))
	toolNames := map[string]string{}

	for i := 0; i < len(messages); i++ {
		msg := messages[i]
		if msg.Role == "assistant" && len(msg.ToolCalls) > 0 {
			var sb strings.Builder
			if strings.TrimSpace(msg.Content) != "" {
				sb.WriteString(strings.TrimSpace(msg.Content))
			} else {
				names := make([]string, 0, len(msg.ToolCalls))
				for _, tc := range msg.ToolCalls {
					names = append(names, tc.Name)
				}
				sb.WriteString("Executed: " + strings.Join(names, ", ") + ".")
			}
			for _, tc := range msg.ToolCalls {
				toolNames[tc.ID] = tc.Name
			}
			out = append(out, openai.ChatCompletionMessage{
				Role:    "assistant",
				Content: strings.TrimSpace(sb.String()),
			})
			continue
		}

		if msg.Role == "tool" {
			var sb strings.Builder
			sb.WriteString("Tool outputs from your previous function calls:\n")
			for i < len(messages) && messages[i].Role == "tool" {
				tmsg := messages[i]
				name := toolNames[tmsg.ToolCallID]
				if name == "" {
					name = "tool"
				}
				sb.WriteString(fmt.Sprintf("--- %s ---\n%s\n\n", name, tmsg.Content))
				i++
			}
			i-- // outer loop increments i
			sb.WriteString("Now continue building immediately using native function/tool calls (createFile, editFile, verifyBuild). Never print tool calls as plain text and do not re-read files you already read.")
			out = append(out, openai.ChatCompletionMessage{
				Role:    "user",
				Content: sb.String(),
			})
			continue
		}

		out = append(out, c.convertMessage(msg))
	}
	return out
}

// Chat sends messages and returns response with potential tool calls
func (c *Client) Chat(ctx context.Context, messages []models.Message, tools []models.ToolDefinition) (*models.Response, error) {
	// Convert messages to OpenAI format
	var openaiMessages []openai.ChatCompletionMessage
	if c.isWolinet {
		openaiMessages = c.convertMessagesForWolinet(messages)
	} else {
		openaiMessages = make([]openai.ChatCompletionMessage, 0, len(messages))
		for _, msg := range messages {
			openaiMessages = append(openaiMessages, c.convertMessage(msg))
		}
	}

	// Convert tools to OpenAI format
	openaiTools := make([]openai.Tool, len(tools))
	for i, tool := range tools {
		openaiTools[i] = openai.Tool{
			Type: openai.ToolTypeFunction,
			Function: &openai.FunctionDefinition{
				Name:        tool.Name,
				Description: tool.Description,
				Parameters:  tool.Parameters,
			},
		}
	}

	req := openai.ChatCompletionRequest{
		Model:               c.model,
		MaxCompletionTokens: c.maxTokens,
		Messages:            openaiMessages,
		Tools:               openaiTools,
	}

	// Log before request
	if c.logger != nil {
		c.logger.WithFields(logrus.Fields{
			"model":      c.model,
			"messages":   len(messages),
			"max_tokens": c.maxTokens,
		}).Debug("Sending chat request")
	}

	startTime := time.Now()

	// Create retry callback that wraps our callback
	var retryCallback models.RetryCallback
	if c.onRetry != nil {
		retryCallback = c.onRetry
	}

	// Execute with retry logic
	resp, err := models.RetryWithCallback(ctx, c.retryConfig, func() (openai.ChatCompletionResponse, error) {
		return c.client.CreateChatCompletion(ctx, req)
	}, retryCallback, c.logger)

	duration := time.Since(startTime)

	if err != nil {
		if c.logger != nil {
			c.logger.WithFields(logrus.Fields{
				"model":    c.model,
				"duration": fmt.Sprintf("%.2fs", duration.Seconds()),
				"error":    err.Error(),
			}).Debug("AI request failed")
		}
		return nil, fmt.Errorf("openai error: %w", err)
	}

	if len(resp.Choices) == 0 {
		return nil, fmt.Errorf("no response from OpenAI")
	}

	// Log after response
	if c.logger != nil {
		c.logger.WithFields(logrus.Fields{
			"model":         c.model,
			"duration":      fmt.Sprintf("%.2fs", duration.Seconds()),
			"prompt_tokens": resp.Usage.PromptTokens,
			"comp_tokens":   resp.Usage.CompletionTokens,
			"total_tokens":  resp.Usage.TotalTokens,
		}).Debug("AI response received")
	}

	choice := resp.Choices[0]
	result := &models.Response{
		Content:          choice.Message.Content,
		StopReason:       string(choice.FinishReason),
		TokensUsed:       resp.Usage.TotalTokens,
		PromptTokens:     resp.Usage.PromptTokens,
		CompletionTokens: resp.Usage.CompletionTokens,
	}

	// Parse tool calls (resilient to empty args or 8K-token truncation)
	truncatedCount := 0
	for _, tc := range choice.Message.ToolCalls {
		args := make(map[string]interface{})
		rawArgs := strings.TrimSpace(tc.Function.Arguments)
		if rawArgs != "" {
			if err := json.Unmarshal([]byte(rawArgs), &args); err != nil {
				truncatedCount++
				if c.logger != nil {
					c.logger.WithFields(logrus.Fields{
						"tool":  tc.Function.Name,
						"error": err.Error(),
					}).Warn("Skipping truncated/malformed tool call arguments")
				}
				continue
			}
		}
		result.ToolCalls = append(result.ToolCalls, models.ToolCall{
			ID:        tc.ID,
			Name:      tc.Function.Name,
			Arguments: args,
		})
	}

	// If all tool calls in this turn were truncated by the model's output token cap,
	// inject a clean self-recovery turn instead of aborting the build session.
	if len(result.ToolCalls) == 0 && truncatedCount > 0 {
		result.ToolCalls = append(result.ToolCalls, models.ToolCall{
			ID:        fmt.Sprintf("call_trunc_recover_%d", time.Now().UnixNano()),
			Name:      "listFiles",
			Arguments: map[string]interface{}{},
		})
		result.Content = "Previous file write hit the output token limit; splitting into smaller modular files (< 200 lines each) and continuing."
		result.StopReason = "tool_calls"
	}

	// Defensive fallback: if a model ever echoes a tool call in plain text
	// instead of native tool_calls, extract and execute it cleanly.
	if len(result.ToolCalls) == 0 && strings.Contains(result.Content, "with args:") {
		if idx := strings.Index(result.Content, "[Called tool "); idx >= 0 {
			rest := result.Content[idx+len("[Called tool "):]
			nameEnd := strings.IndexAny(rest, " `(")
			argsMarker := strings.Index(rest, "with args:")
			if nameEnd > 0 && argsMarker > nameEnd {
				toolName := strings.Trim(rest[:nameEnd], "` ")
				jsonStart := strings.Index(rest[argsMarker:], "{")
				jsonEnd := strings.LastIndex(rest, "}")
				if jsonStart >= 0 && jsonEnd > argsMarker+jsonStart {
					rawJSON := rest[argsMarker+jsonStart : jsonEnd+1]
					var args map[string]interface{}
					if json.Unmarshal([]byte(rawJSON), &args) == nil {
						result.ToolCalls = append(result.ToolCalls, models.ToolCall{
							ID:        fmt.Sprintf("call_recovered_%d", time.Now().UnixNano()),
							Name:      toolName,
							Arguments: args,
						})
						result.StopReason = "tool_calls"
						result.Content = strings.TrimSpace(result.Content[:idx])
					}
				}
			}
		}
	}

	return result, nil
}

// BuildToolResultMessage creates a message for tool result
func BuildToolResultMessage(toolCallID, content string) models.Message {
	return models.Message{
		Role:       "tool",
		Content:    content,
		ToolCallID: toolCallID,
	}
}

// BuildAssistantMessageWithToolCalls creates assistant message with tool calls
func BuildAssistantMessageWithToolCalls(content string, toolCalls []models.ToolCall) models.Message {
	return models.Message{
		Role:      "assistant",
		Content:   content,
		ToolCalls: toolCalls,
	}
}

// ConvertToolCallsToOpenAI converts our ToolCall to openai.ToolCall
func ConvertToolCallsToOpenAI(calls []models.ToolCall) []openai.ToolCall {
	result := make([]openai.ToolCall, len(calls))
	for i, tc := range calls {
		args, _ := json.Marshal(tc.Arguments)
		result[i] = openai.ToolCall{
			ID:   tc.ID,
			Type: openai.ToolTypeFunction,
			Function: openai.FunctionCall{
				Name:      tc.Name,
				Arguments: string(args),
			},
		}
	}
	return result
}
