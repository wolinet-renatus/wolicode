// Author: Renatus Bernardo, Wolinet AI
package gdpr

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func randomToken() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func RequestExport(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	tok := randomToken()
	exp := time.Now().UTC().Add(7 * 24 * time.Hour)
	req := models.DataExportRequest{
		UserID:        user.ID,
		Status:        "pending",
		DownloadToken: &tok,
		ExpiresAt:     &exp,
	}
	if err := model.Create(r, &req); err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"request": req})
}

func CookieConsent(r *web.Request) *web.Response {
	if user := models.CurrentUser(r); user != nil {
		now := time.Now().UTC()
		c := models.UserConsent{
			UserID:      user.ID,
			ConsentType: "cookies",
			Consented:   true,
			ConsentedAt: &now,
		}
		_ = model.Create(r, &c)
	}
	return web.JSON(map[string]any{"ok": true})
}

func UpdateConsents(r *web.Request) *web.Response {
	return web.Back().With("status", "consents-updated")
}

func UpdateLocale(r *web.Request) *web.Response {
	var body struct {
		Locale string `json:"locale"`
	}
	if in, err := r.Bind[struct {
		Locale string `json:"locale"`
	}](); err == nil && in.Locale != "" {
		body.Locale = in.Locale
		if user := models.CurrentUser(r); user != nil {
			user.Locale = &body.Locale
			_ = model.Save(r, user)
		}
	}
	return web.Back()
}

func RequestDeletion(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	req := models.AccountDeletionRequest{
		UserID:            user.ID,
		Status:            "pending",
		ConfirmationToken: randomToken(),
		CancellationToken: randomToken(),
		ScheduledAt:       time.Now().UTC().Add(14 * 24 * time.Hour),
	}
	if err := model.Create(r, &req); err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"request": req})
}

func DownloadExport(r *web.Request) *web.Response {
	tok := r.PathValue("token")
	req, err := model.Query[models.DataExportRequest]().Where("download_token", "=", tok).First(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	if req.ExpiresAt != nil && req.ExpiresAt.Before(time.Now().UTC()) {
		return web.Abort(http.StatusGone)
	}
	u, _ := model.Query[models.User]().Where("id", "=", req.UserID).First(r)
	projects, _ := model.Query[models.Project]().Where("user_id", "=", req.UserID).Get(r)
	payload, _ := json.MarshalIndent(map[string]any{
		"exported_at": time.Now().UTC().Format(time.RFC3339),
		"user":        u,
		"projects":    projects,
	}, "", "  ")
	return &web.Response{
		Status: http.StatusOK,
		Header: http.Header{
			"Content-Type":        {"application/json"},
			"Content-Disposition": {"attachment; filename=\"user-data-export.json\""},
		},
		Body: payload,
	}
}

func CancelDeletion(r *web.Request) *web.Response {
	tok := r.PathValue("token")
	req, err := model.Query[models.AccountDeletionRequest]().Where("cancellation_token", "=", tok).First(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	now := time.Now().UTC()
	req.Status = "cancelled"
	req.CancelledAt = &now
	_ = model.Save(r, &req)
	return web.Redirect("/profile").With("status", "deletion-cancelled")
}

func legalPage(r *web.Request, component string) *web.Response {
	return inertia.Render(component, inertia.Props{
		"canLogin":    true,
		"canRegister": models.GetSettingBool(r, "enable_registration", true),
	})
}

func Privacy(r *web.Request) *web.Response {
	return legalPage(r, "Legal/Privacy")
}

func Terms(r *web.Request) *web.Response {
	return legalPage(r, "Legal/Terms")
}

func Cookies(r *web.Request) *web.Response {
	return legalPage(r, "Legal/Cookies")
}
