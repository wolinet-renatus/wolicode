// Author: Renatus Bernardo, Wolinet AI
package wolinex

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const DefaultBaseURL = "https://wolinex.wolinet.com"

type Client struct {
	baseURL    string
	httpClient *http.Client
}

func NewClient(baseURL string) *Client {
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}
	return &Client{
		baseURL:    strings.TrimRight(baseURL, "/"),
		httpClient: &http.Client{Timeout: 45 * time.Second},
	}
}

type UserInfo struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name"`
}

func (c *Client) doJSON(ctx context.Context, method, path, token string, body any) (any, int, error) {
	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, 0, err
		}
		reader = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, reader)
	if err != nil {
		return nil, 0, err
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, err
	}
	if resp.StatusCode >= 400 {
		return nil, resp.StatusCode, fmt.Errorf("wolinex HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	var out any
	if err := json.Unmarshal(raw, &out); err != nil {
		return map[string]any{"raw": string(raw)}, resp.StatusCode, nil
	}
	return out, resp.StatusCode, nil
}

// Auth / SSO
func (c *Client) VerifyToken(ctx context.Context, bearerToken string) (*UserInfo, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/api/v1/auths/", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+bearerToken)
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("wolinex auth failed (%d): %s", resp.StatusCode, string(raw))
	}
	var info UserInfo
	if err := json.Unmarshal(raw, &info); err != nil {
		return nil, err
	}
	return &info, nil
}

// Skills
func (c *Client) ListSkills(ctx context.Context, token string) (any, error) {
	out, _, err := c.doJSON(ctx, http.MethodGet, "/api/v1/skills/list", token, nil)
	return out, err
}

func (c *Client) GetSkill(ctx context.Context, token, id string) (any, error) {
	out, _, err := c.doJSON(ctx, http.MethodGet, "/api/v1/skills/id/"+url.PathEscape(id), token, nil)
	return out, err
}

func (c *Client) GetSkillFiles(ctx context.Context, token, id string) (any, error) {
	out, _, err := c.doJSON(ctx, http.MethodGet, "/api/v1/skills/id/"+url.PathEscape(id)+"/files", token, nil)
	return out, err
}

func (c *Client) GetSkillFileContent(ctx context.Context, token, id, filePath string) (any, error) {
	q := url.Values{"path": {filePath}}.Encode()
	out, _, err := c.doJSON(ctx, http.MethodGet, "/api/v1/skills/id/"+url.PathEscape(id)+"/files/content?"+q, token, nil)
	return out, err
}

// Sovereign MCP Hub
func (c *Client) MCPStatus(ctx context.Context, token string) (any, error) {
	out, _, err := c.doJSON(ctx, http.MethodGet, "/api/v1/mcp/status", token, nil)
	return out, err
}

func (c *Client) MCPSovereign(ctx context.Context, token string, payload map[string]any) (any, error) {
	out, _, err := c.doJSON(ctx, http.MethodPost, "/api/v1/mcp/sovereign", token, payload)
	return out, err
}

func (c *Client) MCPToolRPC(ctx context.Context, token, toolID string, payload map[string]any) (any, error) {
	out, _, err := c.doJSON(ctx, http.MethodPost, "/api/v1/tools/id/"+url.PathEscape(toolID)+"/mcp/app/rpc", token, payload)
	return out, err
}

func (c *Client) MCPProxy(ctx context.Context, method, proxyPath, token string, payload map[string]any) (any, error) {
	if method == "" {
		method = http.MethodPost
	}
	clean := strings.TrimPrefix(proxyPath, "/")
	out, _, err := c.doJSON(ctx, method, "/api/v1/mcp/proxy/"+clean, token, payload)
	return out, err
}

// Knowledge, RAG & Vector DB
func (c *Client) ListKnowledge(ctx context.Context, token string) (any, error) {
	out, _, err := c.doJSON(ctx, http.MethodGet, "/api/v1/knowledge/", token, nil)
	return out, err
}

func (c *Client) ProcessText(ctx context.Context, token, name, content, collection string) (any, error) {
	body := map[string]any{
		"name":    name,
		"content": content,
	}
	if collection != "" {
		body["collection_name"] = collection
	}
	out, _, err := c.doJSON(ctx, http.MethodPost, "/api/v1/retrieval/process/text", token, body)
	return out, err
}

func (c *Client) ProcessURL(ctx context.Context, token, targetURL, collection string) (any, error) {
	body := map[string]any{"url": targetURL}
	if collection != "" {
		body["collection_name"] = collection
	}
	out, _, err := c.doJSON(ctx, http.MethodPost, "/api/v1/retrieval/process/url", token, body)
	return out, err
}

func (c *Client) QueryCollection(ctx context.Context, token string, collectionNames []string, query string, k int) (any, error) {
	if k <= 0 {
		k = 5
	}
	out, _, err := c.doJSON(ctx, http.MethodPost, "/api/v1/retrieval/query/collection", token, map[string]any{
		"collection_names": collectionNames,
		"query":            query,
		"k":                k,
	})
	return out, err
}

func (c *Client) QueryDoc(ctx context.Context, token, collectionName, query string, k int) (any, error) {
	if k <= 0 {
		k = 5
	}
	out, _, err := c.doJSON(ctx, http.MethodPost, "/api/v1/retrieval/query/doc", token, map[string]any{
		"collection_name": collectionName,
		"query":           query,
		"k":               k,
	})
	return out, err
}

// Persistent Memories
func (c *Client) ListMemories(ctx context.Context, token string) (any, error) {
	out, _, err := c.doJSON(ctx, http.MethodGet, "/api/v1/memories/", token, nil)
	return out, err
}

func (c *Client) AddMemory(ctx context.Context, token, content string) (any, error) {
	out, _, err := c.doJSON(ctx, http.MethodPost, "/api/v1/memories/add", token, map[string]any{"content": content})
	return out, err
}

func (c *Client) QueryMemory(ctx context.Context, token, content string, k int) (any, error) {
	if k <= 0 {
		k = 5
	}
	out, _, err := c.doJSON(ctx, http.MethodPost, "/api/v1/memories/query", token, map[string]any{
		"content": content,
		"k":       k,
	})
	return out, err
}

// Automations & Subagents
func (c *Client) ListAutomations(ctx context.Context, token string) (any, error) {
	out, _, err := c.doJSON(ctx, http.MethodGet, "/api/v1/automations/list", token, nil)
	return out, err
}

func (c *Client) RunAutomation(ctx context.Context, token, id string, payload map[string]any) (any, error) {
	out, _, err := c.doJSON(ctx, http.MethodPost, "/api/v1/automations/"+url.PathEscape(id)+"/run", token, payload)
	return out, err
}

func (c *Client) SubagentsConfig(ctx context.Context, token string) (any, error) {
	out, _, err := c.doJSON(ctx, http.MethodGet, "/api/v1/configs/subagents", token, nil)
	return out, err
}
