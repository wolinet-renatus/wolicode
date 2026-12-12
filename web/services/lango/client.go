// Author: Renatus Bernardo, Wolinet AI
package lango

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

const DefaultBaseURL = "https://lango.wolinet.com/v1"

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
		httpClient: &http.Client{Timeout: 90 * time.Second},
	}
}

func (c *Client) rootURL() string {
	return strings.TrimSuffix(c.baseURL, "/v1")
}

func (c *Client) doJSON(ctx context.Context, method, fullURL, apiKey string, body any) (map[string]any, int, error) {
	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, 0, err
		}
		reader = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, fullURL, reader)
	if err != nil {
		return nil, 0, err
	}
	if apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+apiKey)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Cache-Control", "no-cache")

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
		return nil, resp.StatusCode, fmt.Errorf("lango HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		// Handle JSON arrays (e.g. /spend/logs)
		var arr []any
		if json.Unmarshal(raw, &arr) == nil {
			return map[string]any{"data": arr}, resp.StatusCode, nil
		}
		return map[string]any{"raw": string(raw)}, resp.StatusCode, nil
	}
	return out, resp.StatusCode, nil
}

func (c *Client) Health(ctx context.Context) (bool, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.rootURL()+"/health/liveliness", nil)
	if err != nil {
		return false, err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	return resp.StatusCode >= 200 && resp.StatusCode < 300, nil
}

func (c *Client) Models(ctx context.Context, apiKey string) ([]string, error) {
	out, _, err := c.doJSON(ctx, http.MethodGet, c.baseURL+"/models", apiKey, nil)
	if err != nil {
		return nil, err
	}
	data, _ := out["data"].([]any)
	models := make([]string, 0, len(data))
	for _, item := range data {
		if m, ok := item.(map[string]any); ok {
			if id, ok := m["id"].(string); ok && id != "" {
				models = append(models, id)
			}
		}
	}
	return models, nil
}

func (c *Client) ChatCompletion(ctx context.Context, apiKey string, payload map[string]any) (map[string]any, error) {
	if _, ok := payload["model"]; !ok {
		payload["model"] = "Wolinet Max"
	}
	out, _, err := c.doJSON(ctx, http.MethodPost, c.baseURL+"/chat/completions", apiKey, payload)
	return out, err
}

func (c *Client) Embeddings(ctx context.Context, apiKey, model string, input any) (map[string]any, error) {
	if model == "" {
		model = "Wolinet Embeddings"
	}
	out, _, err := c.doJSON(ctx, http.MethodPost, c.baseURL+"/embeddings", apiKey, map[string]any{
		"model": model,
		"input": input,
	})
	return out, err
}

func (c *Client) Rerank(ctx context.Context, apiKey, model, query string, documents []string, topN int) (map[string]any, error) {
	if model == "" {
		model = "Wolinet Embeddings"
	}
	body := map[string]any{
		"model":     model,
		"query":     query,
		"documents": documents,
	}
	if topN > 0 {
		body["top_n"] = topN
	}
	out, _, err := c.doJSON(ctx, http.MethodPost, c.baseURL+"/rerank", apiKey, body)
	return out, err
}

func (c *Client) GenerateImage(ctx context.Context, apiKey, model, prompt, size string) (map[string]any, error) {
	if model == "" {
		model = "Wolinet Max Image"
	}
	body := map[string]any{
		"model":  model,
		"prompt": prompt,
	}
	if size != "" {
		body["size"] = size
	}
	out, _, err := c.doJSON(ctx, http.MethodPost, c.baseURL+"/images/generations", apiKey, body)
	return out, err
}

func (c *Client) TextToSpeech(ctx context.Context, apiKey, model, voice, input string) ([]byte, string, error) {
	if model == "" {
		model = "Wolinet Voice"
	}
	body, _ := json.Marshal(map[string]any{
		"model": model,
		"voice": voice,
		"input": input,
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/audio/speech", bytes.NewReader(body))
	if err != nil {
		return nil, "", err
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "", err
	}
	if resp.StatusCode >= 400 {
		return nil, "", fmt.Errorf("lango TTS HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	ct := resp.Header.Get("Content-Type")
	if ct == "" {
		ct = "audio/mpeg"
	}
	return raw, ct, nil
}

func (c *Client) BrowserSearch(ctx context.Context, apiKey, query string, limit int) (map[string]any, error) {
	if limit <= 0 {
		limit = 5
	}
	out, _, err := c.doJSON(ctx, http.MethodPost, c.baseURL+"/browser/search", apiKey, map[string]any{
		"query": query,
		"limit": limit,
	})
	return out, err
}

func (c *Client) BrowserFetch(ctx context.Context, apiKey, targetURL, format string) (map[string]any, error) {
	if format == "" {
		format = "markdown"
	}
	out, _, err := c.doJSON(ctx, http.MethodPost, c.baseURL+"/browser/fetch", apiKey, map[string]any{
		"url":    targetURL,
		"format": format,
	})
	return out, err
}

func (c *Client) BrowserScreenshot(ctx context.Context, apiKey, targetURL string, fullPage bool) (map[string]any, error) {
	out, _, err := c.doJSON(ctx, http.MethodPost, c.baseURL+"/browser/screenshot", apiKey, map[string]any{
		"url":       targetURL,
		"full_page": fullPage,
	})
	return out, err
}

func (c *Client) GenerateKey(ctx context.Context, apiKey string, payload map[string]any) (map[string]any, error) {
	out, _, err := c.doJSON(ctx, http.MethodPost, c.rootURL()+"/key/generate", apiKey, payload)
	return out, err
}

func (c *Client) UpdateKey(ctx context.Context, apiKey string, payload map[string]any) (map[string]any, error) {
	out, _, err := c.doJSON(ctx, http.MethodPost, c.rootURL()+"/key/update", apiKey, payload)
	return out, err
}

func (c *Client) DeleteKey(ctx context.Context, apiKey string, keys []string) (map[string]any, error) {
	out, _, err := c.doJSON(ctx, http.MethodPost, c.rootURL()+"/key/delete", apiKey, map[string]any{"keys": keys})
	return out, err
}

func (c *Client) DailyActivity(ctx context.Context, apiKey, startDate, endDate string) (map[string]any, error) {
	q := url.Values{}
	if startDate != "" {
		q.Set("start_date", startDate)
	}
	if endDate != "" {
		q.Set("end_date", endDate)
	}
	u := c.rootURL() + "/user/daily/activity"
	if enc := q.Encode(); enc != "" {
		u += "?" + enc
	}
	out, _, err := c.doJSON(ctx, http.MethodGet, u, apiKey, nil)
	return out, err
}

func (c *Client) SpendLogs(ctx context.Context, apiKey, startDate, endDate string) (map[string]any, error) {
	q := url.Values{}
	if startDate != "" {
		q.Set("start_date", startDate)
	}
	if endDate != "" {
		q.Set("end_date", endDate)
	}
	u := c.rootURL() + "/spend/logs"
	if enc := q.Encode(); enc != "" {
		u += "?" + enc
	}
	out, _, err := c.doJSON(ctx, http.MethodGet, u, apiKey, nil)
	return out, err
}
