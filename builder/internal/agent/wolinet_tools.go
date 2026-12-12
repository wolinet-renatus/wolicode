// Author: Renatus Bernardo, Wolinet AI
package agent

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"webby-builder/internal/models"
)

const (
	defaultLangoURL   = "https://lango.wolinet.com/v1"
	defaultWolinexURL = "https://wolinex.wolinet.com"
)

func WolinetTools() []models.ToolDefinition {
	return []models.ToolDefinition{
		{
			Name:        "wolinetWebSearch",
			Description: "Search the live web via Wolinet Lango (/v1/browser/search) to research brands, docs, APIs, or current facts.",
			Parameters: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"query": map[string]interface{}{"type": "string", "description": "Search query"},
					"limit": map[string]interface{}{"type": "integer", "description": "Max results (default 5)"},
				},
				"required": []string{"query"},
			},
		},
		{
			Name:        "wolinetWebFetch",
			Description: "Fetch and extract clean Markdown from a live URL via Wolinet Lango (/v1/browser/fetch).",
			Parameters: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"url":    map[string]interface{}{"type": "string", "description": "URL to fetch"},
					"format": map[string]interface{}{"type": "string", "description": "Output format: markdown or text"},
				},
				"required": []string{"url"},
			},
		},
		{
			Name:        "wolinetGenerateImage",
			Description: "Generate a custom high-resolution image via Wolinet Max Image (/v1/images/generations) and save it to public/images/<filename> in the workspace.",
			Parameters: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"prompt":   map[string]interface{}{"type": "string", "description": "Detailed visual prompt"},
					"filename": map[string]interface{}{"type": "string", "description": "Filename under public/images/ (e.g., hero-studio.png)"},
					"model":    map[string]interface{}{"type": "string", "description": "Optional model (default: Wolinet Max Image)"},
				},
				"required": []string{"prompt", "filename"},
			},
		},
		{
			Name:        "wolinetListSkills",
			Description: "List available reusable agent skills from Wolinex (/api/v1/skills/list).",
			Parameters:  map[string]interface{}{"type": "object", "properties": map[string]interface{}{}},
		},
		{
			Name:        "wolinetLoadSkill",
			Description: "Load a specific skill's instructions and files from Wolinex (/api/v1/skills/id/{id}).",
			Parameters: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"id": map[string]interface{}{"type": "string", "description": "Skill ID from wolinetListSkills"},
				},
				"required": []string{"id"},
			},
		},
		{
			Name:        "wolinetCallMCP",
			Description: "Query Wolinex Sovereign MCP Hub status or invoke a Sovereign MCP RPC tool (/api/v1/mcp/sovereign).",
			Parameters: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"action":  map[string]interface{}{"type": "string", "description": "'status' or 'rpc'"},
					"payload": map[string]interface{}{"type": "object", "description": "JSON-RPC payload for Sovereign MCP when action='rpc'"},
				},
				"required": []string{"action"},
			},
		},
		{
			Name:        "wolinetQueryKnowledge",
			Description: "Query Wolinex RAG / Vector Knowledge Bases (/api/v1/retrieval/query/collection) or list knowledge bases.",
			Parameters: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"query":            map[string]interface{}{"type": "string", "description": "Semantic search query (leave empty to list knowledge bases)"},
					"collection_names": map[string]interface{}{"type": "array", "items": map[string]interface{}{"type": "string"}, "description": "Collection IDs/names to query"},
					"k":                map[string]interface{}{"type": "integer", "description": "Top-K results (default 5)"},
				},
			},
		},
		{
			Name:        "wolinetMemory",
			Description: "Query or store persistent cross-session memories in Wolinex (/api/v1/memories/*).",
			Parameters: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"action":  map[string]interface{}{"type": "string", "description": "'query' or 'add'"},
					"content": map[string]interface{}{"type": "string", "description": "Query text or memory content to save"},
				},
				"required": []string{"action", "content"},
			},
		},
	}
}

func isWolinetTool(name string) bool {
	return strings.HasPrefix(name, "wolinet")
}

func wolinetHTTPJSON(ctx context.Context, method, fullURL, token string, body any) (string, bool) {
	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return fmt.Sprintf("Failed to marshal request: %v", err), false
		}
		reader = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, fullURL, reader)
	if err != nil {
		return fmt.Sprintf("Failed to build request: %v", err), false
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{Timeout: 45 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Sprintf("Request error: %v", err), false
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	text := string(raw)
	if len(text) > 12000 {
		text = text[:12000] + "\n...[truncated]"
	}
	if resp.StatusCode >= 400 {
		return fmt.Sprintf("HTTP %d: %s", resp.StatusCode, text), false
	}
	return text, true
}

func (r *Runner) handleWolinetTool(ctx context.Context, session *Session, tc models.ToolCall) (string, bool) {
	apiKey := session.config.Agent.APIKey
	langoBase := strings.TrimRight(session.config.Agent.BaseURL, "/")
	if langoBase == "" {
		langoBase = defaultLangoURL
	}
	wolinexBase := strings.TrimRight(os.Getenv("WOLINEX_BASE_URL"), "/")
	if wolinexBase == "" {
		wolinexBase = defaultWolinexURL
	}
	wolinexKey := os.Getenv("WOLINEX_API_KEY")
	if wolinexKey == "" {
		wolinexKey = apiKey
	}

	strArg := func(k, def string) string {
		if v, ok := tc.Arguments[k].(string); ok && v != "" {
			return v
		}
		return def
	}

	switch tc.Name {
	case "wolinetWebSearch":
		limit := 5
		if v, ok := tc.Arguments["limit"].(float64); ok && v > 0 {
			limit = int(v)
		}
		return wolinetHTTPJSON(ctx, http.MethodPost, langoBase+"/browser/search", apiKey, map[string]any{
			"query": strArg("query", ""),
			"limit": limit,
		})

	case "wolinetWebFetch":
		return wolinetHTTPJSON(ctx, http.MethodPost, langoBase+"/browser/fetch", apiKey, map[string]any{
			"url":    strArg("url", ""),
			"format": strArg("format", "markdown"),
		})

	case "wolinetGenerateImage":
		prompt := strArg("prompt", "")
		filename := filepath.Base(strArg("filename", "generated.png"))
		modelName := strArg("model", "Wolinet Max Image")
		raw, ok := wolinetHTTPJSON(ctx, http.MethodPost, langoBase+"/images/generations", apiKey, map[string]any{
			"model":  modelName,
			"prompt": prompt,
		})
		if !ok {
			return raw, false
		}
		var imgResp struct {
			Data []struct {
				URL     string `json:"url"`
				B64JSON string `json:"b64_json"`
			} `json:"data"`
		}
		if err := json.Unmarshal([]byte(raw), &imgResp); err != nil || len(imgResp.Data) == 0 {
			return raw, true
		}
		imgDir := filepath.Join(session.workspacePath, "public", "images")
		_ = os.MkdirAll(imgDir, 0o755)
		dest := filepath.Join(imgDir, filename)
		if imgResp.Data[0].B64JSON != "" {
			if decoded, err := base64.StdEncoding.DecodeString(imgResp.Data[0].B64JSON); err == nil {
				_ = os.WriteFile(dest, decoded, 0o644)
				return fmt.Sprintf("Generated image saved to public/images/%s (use src=\"/images/%s\")", filename, filename), true
			}
		}
		if imgResp.Data[0].URL != "" {
			if resp, err := (&http.Client{Timeout: 30 * time.Second}).Get(imgResp.Data[0].URL); err == nil {
				defer resp.Body.Close()
				if data, err := io.ReadAll(resp.Body); err == nil && len(data) > 0 {
					_ = os.WriteFile(dest, data, 0o644)
					return fmt.Sprintf("Generated image saved to public/images/%s (use src=\"/images/%s\")", filename, filename), true
				}
			}
			return fmt.Sprintf("Generated image URL: %s", imgResp.Data[0].URL), true
		}
		return raw, true

	case "wolinetListSkills":
		return wolinetHTTPJSON(ctx, http.MethodGet, wolinexBase+"/api/v1/skills/list", wolinexKey, nil)

	case "wolinetLoadSkill":
		id := strArg("id", "")
		return wolinetHTTPJSON(ctx, http.MethodGet, wolinexBase+"/api/v1/skills/id/"+url.PathEscape(id), wolinexKey, nil)

	case "wolinetCallMCP":
		action := strArg("action", "status")
		if action == "status" {
			return wolinetHTTPJSON(ctx, http.MethodGet, wolinexBase+"/api/v1/mcp/status", wolinexKey, nil)
		}
		payload, _ := tc.Arguments["payload"].(map[string]any)
		return wolinetHTTPJSON(ctx, http.MethodPost, wolinexBase+"/api/v1/mcp/sovereign", wolinexKey, payload)

	case "wolinetQueryKnowledge":
		q := strArg("query", "")
		if q == "" {
			return wolinetHTTPJSON(ctx, http.MethodGet, wolinexBase+"/api/v1/knowledge/", wolinexKey, nil)
		}
		k := 5
		if v, ok := tc.Arguments["k"].(float64); ok && v > 0 {
			k = int(v)
		}
		cols := []string{}
		if rawCols, ok := tc.Arguments["collection_names"].([]any); ok {
			for _, item := range rawCols {
				if s, ok := item.(string); ok {
					cols = append(cols, s)
				}
			}
		}
		return wolinetHTTPJSON(ctx, http.MethodPost, wolinexBase+"/api/v1/retrieval/query/collection", wolinexKey, map[string]any{
			"collection_names": cols,
			"query":            q,
			"k":                k,
		})

	case "wolinetMemory":
		action := strArg("action", "query")
		content := strArg("content", "")
		if action == "add" {
			return wolinetHTTPJSON(ctx, http.MethodPost, wolinexBase+"/api/v1/memories/add", wolinexKey, map[string]any{"content": content})
		}
		return wolinetHTTPJSON(ctx, http.MethodPost, wolinexBase+"/api/v1/memories/query", wolinexKey, map[string]any{"content": content, "k": 5})

	default:
		return "Unknown Wolinet tool: " + tc.Name, false
	}
}
