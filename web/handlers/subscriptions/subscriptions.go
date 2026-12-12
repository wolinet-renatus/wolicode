// Author: Renatus Bernardo, Wolinet AI
package subscriptions

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

type StoreSubscriptionForm struct {
	PlanID        int64   `json:"plan_id"`
	PaymentMethod *string `json:"payment_method"`
}

func (f *StoreSubscriptionForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.PlanID, rule.Required, model.Exists[models.Plan]()),
	)
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	sub, err := model.Query[models.Subscription]().
		Where("user_id", "=", user.ID).
		Where("status", "=", "active").
		OrderByDesc("id").
		First(r)
	var activeSub any
	if err == nil {
		activeSub = sub
	}
	txs, _ := model.Query[models.Transaction]().
		Where("user_id", "=", user.ID).
		OrderByDesc("id").
		Get(r)
	if txs == nil {
		txs = []models.Transaction{}
	}
	return inertia.Render("Billing/Index", inertia.Props{
		"subscription":        activeSub,
		"pendingSubscription": nil,
		"transactions": map[string]any{
			"data":         txs,
			"current_page": 1,
			"last_page":    1,
			"per_page":     15,
			"total":        len(txs),
			"links":        []any{},
		},
	})
}

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	input, err := r.Validate[StoreSubscriptionForm]()
	if err != nil {
		return web.Fail(err)
	}
	plan, err := model.Query[models.Plan]().Where("id", "=", input.PlanID).First(r)
	if err != nil {
		return web.Fail(err)
	}

	now := time.Now().UTC()
	renewal := now.AddDate(0, 1, 0)
	sub := models.Subscription{
		UserID:        user.ID,
		PlanID:        plan.ID,
		Status:        "active",
		Amount:        plan.Price,
		PaymentMethod: input.PaymentMethod,
		StartsAt:      &now,
		RenewalAt:     &renewal,
	}
	if err := model.Create(r, &sub); err != nil {
		return web.Fail(err)
	}

	user.PlanID = &plan.ID
	user.BuildCredits = plan.MonthlyBuildCredits
	if err := model.Save(r, user); err != nil {
		return web.Fail(err)
	}
	return web.Back().With("status", "subscription-created")
}

func Usage(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	rows, _ := model.Query[models.BuildCreditUsage]().Where("user_id", "=", user.ID).OrderByDesc("id").Limit(50).Get(r)
	if rows == nil {
		rows = []models.BuildCreditUsage{}
	}
	return inertia.Render("Billing/Usage", inertia.Props{
		"usage": rows,
	})
}

func UsageStats(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	rows, _ := model.Query[models.BuildCreditUsage]().Where("user_id", "=", user.ID).Get(r)
	var totalTokens int64
	for _, row := range rows {
		totalTokens += row.TotalTokens
	}
	resp := map[string]any{
		"total_tokens": totalTokens,
		"requests":     len(rows),
		"remaining":    user.BuildCredits,
	}
	if p, err := model.Query[models.AiProvider]().Where("type", "=", models.TypeWolinet).First(r); err == nil && p.APIKey() != "" {
		start := time.Now().UTC().AddDate(0, 0, -30).Format("2006-01-02")
		end := time.Now().UTC().Format("2006-01-02")
		if act, err := services.From(r).Lango.DailyActivity(r, p.APIKey(), start, end); err == nil {
			resp["lango_daily_activity"] = act
		}
	}
	return web.JSON(resp)
}

func PaymentGateways(r *web.Request) *web.Response {
	plugins, _ := model.Query[models.Plugin]().Where("type", "=", "payment_gateway").Where("status", "=", "active").Get(r)
	if plugins == nil {
		plugins = []models.Plugin{}
	}
	return web.JSON(map[string]any{"gateways": plugins})
}

func PaymentInitiate(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	in, err := r.Bind[struct {
		PlanID  int64  `json:"plan_id"`
		Gateway string `json:"gateway"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	plan, err := model.Query[models.Plan]().Where("id", "=", in.PlanID).First(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	gw := in.Gateway
	if gw == "" {
		gw = "manual"
	}
	now := time.Now().UTC()
	renewal := now.AddDate(0, 1, 0)
	status := "pending"
	if plan.Price <= 0 {
		status = "active"
	}
	sub := models.Subscription{
		UserID:        user.ID,
		PlanID:        plan.ID,
		Status:        status,
		Amount:        plan.Price,
		PaymentMethod: &gw,
		StartsAt:      &now,
		RenewalAt:     &renewal,
	}
	if err := model.Create(r, &sub); err != nil {
		return web.Fail(err)
	}
	if status == "active" {
		user.PlanID = &plan.ID
		user.BuildCredits = plan.MonthlyBuildCredits
		_ = model.Save(r, user)
	}
	return web.JSON(map[string]any{
		"subscription": sub,
		"redirect_url": "/billing",
	})
}

func PaymentCallback(r *web.Request) *web.Response {
	return web.Redirect("/billing").With("status", "payment-processed")
}

func Cancel(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	sub, err := model.Query[models.Subscription]().
		Where("user_id", "=", user.ID).
		Where("status", "=", "active").
		OrderByDesc("id").
		First(r)
	if err != nil {
		return web.Back().WithError("subscription", "No active subscription found.")
	}
	now := time.Now().UTC()
	sub.Status = "cancelled"
	sub.CancelledAt = &now
	_ = model.Save(r, &sub)
	return web.Back().With("status", "subscription-cancelled")
}

func Invoice(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	id, err := strconv.ParseInt(r.PathValue("transaction"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	tx, err := model.Query[models.Transaction]().Where("id", "=", id).First(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	if tx.UserID != user.ID && !user.IsAdmin() {
		return web.Abort(http.StatusForbidden)
	}
	html := fmt.Sprintf(`<!doctype html><html><head><meta charset="utf-8"><title>Invoice #%d</title></head><body style="font-family:sans-serif;max-width:640px;margin:40px auto"><h1>Invoice #%d</h1><p><strong>Status:</strong> %s</p><p><strong>Amount:</strong> %.2f %s</p><p><strong>Date:</strong> %s</p></body></html>`,
		tx.ID, tx.ID, tx.Status, tx.Amount, tx.Currency, tx.CreatedAt.Format(time.RFC3339))
	return web.HTML(html)
}
