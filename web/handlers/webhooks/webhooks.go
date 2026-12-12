// Author: Renatus Bernardo, Wolinet AI
package webhooks

import (
	"net/http"
	"time"

	"go.laravel.com/event"
	"go.laravel.com/model"
	"go.laravel.com/web"

	appevents "app/events"
	"app/models"
)

type BuilderWebhookPayload struct {
	EventID          string  `json:"event_id"`
	Type             string  `json:"type"`
	WorkspaceID      string  `json:"workspace_id"`
	SessionID        string  `json:"session_id"`
	Status           string  `json:"status"`
	Message          string  `json:"message"`
	Model            string  `json:"model"`
	PromptTokens     int64   `json:"prompt_tokens"`
	CompletionTokens int64   `json:"completion_tokens"`
	TotalTokens      int64   `json:"total_tokens"`
	EstimatedCost    float64 `json:"estimated_cost"`
}

func BuilderWebhook(r *web.Request) *web.Response {
	serverKey := r.Header.Get("X-Server-Key")
	if serverKey != "" {
		if _, err := model.Query[models.Builder]().Where("server_key", "=", serverKey).First(r); err != nil {
			return web.Abort(http.StatusUnauthorized)
		}
	}

	payload, err := r.Bind[BuilderWebhookPayload]()
	if err != nil {
		return web.Fail(err)
	}

	p, err := model.Query[models.Project]().Where("id", "=", payload.WorkspaceID).First(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	if payload.Status != "" {
		s := payload.Status
		p.BuildStatus = &s
	}
	if payload.Type == "complete" {
		done := "completed"
		now := time.Now().UTC()
		p.BuildStatus = &done
		p.BuildCompletedAt = &now
		_ = event.Dispatch(r, appevents.BuilderComplete{
			SessionID:   payload.SessionID,
			ProjectID:   p.ID,
			TotalTokens: payload.TotalTokens,
		})
	} else if payload.Type == "error" {
		failed := "failed"
		p.BuildStatus = &failed
	}
	if payload.TotalTokens > 0 {
		p.EstimatedTokens += payload.TotalTokens
		if payload.EventID != "" {
			if _, dupErr := model.Query[models.BuildCreditUsage]().Where("builder_event_id", "=", payload.EventID).First(r); dupErr != nil {
				evID := payload.EventID
				usage := models.BuildCreditUsage{
					BuilderEventID:   &evID,
					UserID:           p.UserID,
					ProjectID:        &p.ID,
					Model:            payload.Model,
					PromptTokens:     payload.PromptTokens,
					CompletionTokens: payload.CompletionTokens,
					TotalTokens:      payload.TotalTokens,
					EstimatedCost:    payload.EstimatedCost,
				}
				_ = model.Create(r, &usage)
			}
		}
		if u, err := model.Query[models.User]().Where("id", "=", p.UserID).First(r); err == nil && !u.HasUnlimitedCredits(r) {
			u.BuildCredits -= payload.TotalTokens
			if u.BuildCredits < 0 {
				u.BuildCredits = 0
			}
			_ = model.Save(r, &u)
		}
	}

	_ = model.Save(r, &p)
	_ = event.Dispatch(r, appevents.BuilderStatus{
		SessionID: payload.SessionID,
		Status:    payload.Status,
		Message:   payload.Message,
	})
	return web.JSON(map[string]any{"ok": true})
}

type PaymentWebhookPayload struct {
	TransactionID string  `json:"transaction_id"`
	SubscriptionID *int64 `json:"subscription_id"`
	UserID        int64   `json:"user_id"`
	Amount        float64 `json:"amount"`
	Currency      string  `json:"currency"`
	Status        string  `json:"status"`
}

func PaymentWebhook(r *web.Request) *web.Response {
	gateway := r.PathValue("gateway")
	payload, err := r.Bind[PaymentWebhookPayload]()
	if err != nil {
		return web.Fail(err)
	}

	currency := payload.Currency
	if currency == "" {
		currency = "USD"
	}
	tx := models.Transaction{
		TransactionID:   payload.TransactionID,
		UserID:          payload.UserID,
		SubscriptionID:  payload.SubscriptionID,
		Amount:          payload.Amount,
		Currency:        currency,
		Status:          payload.Status,
		Type:            "subscription",
		PaymentMethod:   gateway,
		TransactionDate: time.Now().UTC(),
	}
	if err := model.Create(r, &tx); err != nil {
		return web.Fail(err)
	}

	if payload.SubscriptionID != nil && payload.Status == "completed" {
		if sub, err := model.Query[models.Subscription]().Where("id", "=", *payload.SubscriptionID).First(r); err == nil {
			now := time.Now().UTC()
			sub.Status = "active"
			sub.StartsAt = &now
			_ = model.Save(r, &sub)
		}
	}
	return web.JSON(map[string]any{"received": true, "gateway": gateway})
}
