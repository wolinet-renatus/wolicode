// Author: Renatus Bernardo, Wolinet AI
package builderproxy

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

type StartSessionForm struct {
	Prompt     string  `json:"prompt"`
	TemplateID *int64  `json:"template_id"`
	Theme      *string `json:"theme_preset"`
}

func (f *StartSessionForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Prompt, rule.Required, rule.Max(50000)),
	)
}

type WolinexSSOForm struct {
	Token string `json:"token"`
}

func (f *WolinexSSOForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Token, rule.Required),
	)
}

func workspacesRoot() string {
	if d := os.Getenv("CODER_WORKSPACES_DIR"); d != "" {
		return d
	}
	return filepath.Join("..", "builder", "storage", "workspaces")
}

func ensureWorkspaceSeeded(projectID string) {
	if projectID == "" || strings.Contains(projectID, "..") || strings.ContainsAny(projectID, "/\\") {
		return
	}
	wsDir := filepath.Join(workspacesRoot(), projectID)
	if _, err := os.Stat(filepath.Join(wsDir, "package.json")); err == nil {
		return
	}
	zipPath := filepath.Join("storage", "app", "private", "templates", "default-template.zip")
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return
	}
	defer zr.Close()
	_ = os.MkdirAll(wsDir, 0o755)
	absRoot, err := filepath.Abs(wsDir)
	if err != nil {
		return
	}
	for _, f := range zr.File {
		target := filepath.Clean(filepath.Join(absRoot, f.Name))
		if target != absRoot && !strings.HasPrefix(target, absRoot+string(os.PathSeparator)) {
			continue
		}
		if f.FileInfo().IsDir() {
			_ = os.MkdirAll(target, 0o755)
			continue
		}
		_ = os.MkdirAll(filepath.Dir(target), 0o755)
		rc, err := f.Open()
		if err != nil {
			continue
		}
		out, err := os.Create(target)
		if err == nil {
			_, _ = io.Copy(out, rc)
			_ = out.Close()
		}
		_ = rc.Close()
	}
}

func proxyToBuilder(r *web.Request, method, path string, body []byte) *web.Response {
	b, err := model.Query[models.Builder]().Where("status", "=", "active").First(r)
	if err != nil {
		return web.JSON(map[string]any{"error": "No active builder"}).WithStatus(http.StatusServiceUnavailable)
	}
	var reader io.Reader
	if len(body) > 0 {
		reader = bytes.NewReader(body)
	}
	endpoint := fmt.Sprintf("%s:%d%s", b.URL, b.Port, path)
	req, err := http.NewRequestWithContext(r, method, endpoint, reader)
	if err != nil {
		return web.Fail(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Server-Key", b.ServerKey)
	resp, err := (&http.Client{Timeout: 45 * time.Second}).Do(req)
	if err != nil {
		return web.JSON(map[string]any{"error": err.Error()}).WithStatus(http.StatusBadGateway)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	var out any
	if json.Unmarshal(raw, &out) == nil {
		return web.JSON(out).WithStatus(resp.StatusCode)
	}
	ct := resp.Header.Get("Content-Type")
	if ct == "" {
		ct = "application/octet-stream"
	}
	return &web.Response{
		Status: resp.StatusCode,
		Header: http.Header{"Content-Type": {ct}},
		Body:   raw,
	}
}

func StartSession(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	p, err := model.Query[models.Project]().
		Where("id", "=", r.PathValue("project")).
		Where("user_id", "=", user.ID).
		First(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	input, err := r.Validate[StartSessionForm]()
	if err != nil {
		return web.Fail(err)
	}

	builder, err := model.Query[models.Builder]().Where("status", "=", "active").First(r)
	if err != nil {
		return web.JSON(map[string]any{"error": "No active builder configured"}).WithStatus(http.StatusServiceUnavailable)
	}

	provider, _ := model.Query[models.AiProvider]().Where("is_default", "=", true).First(r)
	if provider.ID == 0 {
		provider, _ = model.Query[models.AiProvider]().Where("status", "=", "active").First(r)
	}

	baseURL := provider.BaseURL()
	if baseURL == "" {
		baseURL = models.DefaultBaseURLs[models.TypeWolinet]
	}

	ensureWorkspaceSeeded(p.ID)

	appURL := strings.TrimRight(os.Getenv("APP_URL"), "/")
	if appURL == "" {
		appURL = "http://127.0.0.1:8003"
	}

	agentCfg := map[string]any{
		"api_key":        provider.APIKey(),
		"base_url":       baseURL,
		"model":          provider.DefaultModel(),
		"provider_type":  provider.Type,
		"max_tokens":     16384,
		"context_window": 200000,
	}

	reverbHost := models.GetSetting(r, "reverb_host", "127.0.0.1")
	reverbPort := models.GetSetting(r, "reverb_port", "8002")
	pusherCfg := map[string]any{
		"app_id": models.GetSetting(r, "reverb_app_id", "webby-local"),
		"key":    models.GetSetting(r, "reverb_key", "webby-reverb-key"),
		"secret": models.GetSetting(r, "reverb_secret", "webby-reverb-secret"),
		"host":   fmt.Sprintf("%s:%s", reverbHost, reverbPort),
		"scheme": models.GetSetting(r, "reverb_scheme", "http"),
	}

	maxIter := builder.MaxIterations
	if maxIter <= 0 {
		maxIter = 100
	}

	payload := map[string]any{
		"goal":           input.Prompt,
		"max_iterations": maxIter,
		"workspace_id":   p.ID,
		"webhook_url":    appURL + "/api/builder/webhook",
		"laravel_url":    appURL,
		"pusher":         pusherCfg,
		"config": map[string]any{
			"agent":       agentCfg,
			"summarizer":  agentCfg,
			"suggestions": agentCfg,
		},
	}
	sp := models.GetSetting(r, "builder_system_prompt", "")
	cp := models.GetSetting(r, "builder_compact_prompt", "")
	if sp != "" || cp != "" {
		payload["custom_prompts"] = map[string]any{
			"system_prompt":  sp,
			"compact_prompt": cp,
		}
	}

	body, _ := json.Marshal(payload)
	resp := proxyToBuilder(r, http.MethodPost, "/api/run", body)
	if resp.Status >= 200 && resp.Status < 300 {
		var runResp struct {
			SessionID string `json:"session_id"`
		}
		if json.Unmarshal(resp.Body, &runResp) == nil && runResp.SessionID != "" {
			building := "building"
			now := time.Now().UTC()
			p.BuildSessionID = &runResp.SessionID
			p.BuildStatus = &building
			p.BuildStartedAt = &now
			_ = model.Save(r, &p)
		}
	}
	return resp
}

func WolinexSSO(r *web.Request) *web.Response {
	input, err := r.Validate[WolinexSSOForm]()
	if err != nil {
		return web.Fail(err)
	}

	info, err := services.From(r).Wolinex.VerifyToken(r, input.Token)
	if err != nil {
		return web.JSON(map[string]any{"error": err.Error()}).WithStatus(http.StatusUnauthorized)
	}

	user, err := model.Query[models.User]().Where("email", "=", info.Email).First(r)
	if err != nil {
		pw, _ := hash.Make(r, input.Token)
		user = models.User{
			Name:         info.Name,
			Email:        info.Email,
			Password:     pw,
			Role:         "user",
			Status:       "active",
			BuildCredits: 10000,
		}
		if err := model.Create(r, &user); err != nil {
			return web.Fail(err)
		}
	}

	if err := auth.Login[models.User](r, &user, true); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/projects")
}

func Health(r *web.Request) *web.Response {
	b, err := model.Query[models.Builder]().Where("status", "=", "active").First(r)
	if err != nil {
		return web.JSON(map[string]any{"online": false, "status": "offline"})
	}
	return web.JSON(map[string]any{
		"online": true,
		"status": "online",
		"builder": map[string]any{
			"id":   b.ID,
			"name": b.Name,
			"url":  b.URL,
			"port": b.Port,
		},
	})
}

func Status(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	p, err := model.Query[models.Project]().
		Where("id", "=", r.PathValue("project")).
		Where("user_id", "=", user.ID).
		First(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	status := "idle"
	if p.BuildStatus != nil && *p.BuildStatus != "" {
		status = *p.BuildStatus
	}
	return web.JSON(map[string]any{
		"status":       status,
		"build_status": status,
		"session_id":   p.BuildSessionID,
		"has_session":  p.BuildSessionID != nil && *p.BuildSessionID != "",
		"can_build":    true,
	})
}

func Available(r *web.Request) *web.Response {
	b, err := model.Query[models.Builder]().Where("status", "=", "active").First(r)
	return web.JSON(map[string]any{"available": err == nil && b.ID > 0})
}

func ChatProxy(r *web.Request) *web.Response {
	return StartSession(r)
}

func Cancel(r *web.Request) *web.Response {
	return proxyToBuilder(r, http.MethodPost, "/api/stop/"+r.PathValue("project"), nil)
}

func Build(r *web.Request) *web.Response {
	projectID := r.PathValue("project")
	ensureWorkspaceSeeded(projectID)
	return proxyToBuilder(r, http.MethodPost, "/api/build-workspace/"+projectID, nil)
}

func Undo(r *web.Request) *web.Response {
	return proxyToBuilder(r, http.MethodPost, "/api/undo/"+r.PathValue("project"), nil)
}

func Redo(r *web.Request) *web.Response {
	return proxyToBuilder(r, http.MethodPost, "/api/redo/"+r.PathValue("project"), nil)
}

func WorkspaceFiles(r *web.Request) *web.Response {
	return proxyToBuilder(r, http.MethodGet, "/api/files-workspace/"+r.PathValue("project"), nil)
}

func Revisions(r *web.Request) *web.Response {
	return proxyToBuilder(r, http.MethodGet, "/api/revisions/"+r.PathValue("project"), nil)
}

func Recover(r *web.Request) *web.Response {
	return proxyToBuilder(r, http.MethodGet, "/api/status/"+r.PathValue("project"), nil)
}

func GetFile(r *web.Request) *web.Response {
	path := r.URL.Query().Get("path")
	return proxyToBuilder(r, http.MethodGet, "/api/file-workspace/"+r.PathValue("project")+"?path="+path, nil)
}

func UpdateFile(r *web.Request) *web.Response {
	raw, _ := io.ReadAll(r.Body)
	return proxyToBuilder(r, http.MethodPut, "/api/file-workspace/"+r.PathValue("project"), raw)
}

func Complete(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if p, err := model.Query[models.Project]().
		Where("id", "=", r.PathValue("project")).
		Where("user_id", "=", user.ID).
		First(r); err == nil {
		done := "completed"
		now := time.Now().UTC()
		p.BuildStatus = &done
		p.BuildCompletedAt = &now
		_ = model.Save(r, &p)
	}
	return web.JSON(map[string]any{"status": "completed"})
}
