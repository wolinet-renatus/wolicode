// Author: Renatus Bernardo, Wolinet AI
package admin

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

type StoreAiProviderForm struct {
	Name          string  `json:"name"`
	Type          string  `json:"type"`
	APIKey        string  `json:"api_key"`
	BaseURL       *string `json:"base_url"`
	DefaultModel  *string `json:"default_model"`
	IsDefault     bool    `json:"is_default"`
}

func (f *StoreAiProviderForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Type, rule.Required),
		rule.Field(&f.APIKey, rule.Required),
	)
}

type StoreSubscriptionForm struct {
	UserID     int64   `json:"user_id"`
	PlanID     int64   `json:"plan_id"`
	Status     string  `json:"status"`
	AdminNotes *string `json:"admin_notes"`
}

func (f *StoreSubscriptionForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.UserID, rule.Required, model.Exists[models.User]()),
		rule.Field(&f.PlanID, rule.Required, model.Exists[models.Plan]()),
		rule.Field(&f.Status, rule.Required),
	)
}

func Dashboard(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	usersCount, _ := model.Query[models.User]().Count(r)
	projectsCount, _ := model.Query[models.Project]().Count(r)
	activeSubs, _ := model.Query[models.Subscription]().Where("status", "=", "active").Get(r)
	var mrr float64
	for _, s := range activeSubs {
		mrr += s.Amount
	}
	completedTxs, _ := model.Query[models.Transaction]().Where("status", "=", "completed").Get(r)
	var revenueMtd float64
	for _, tx := range completedTxs {
		revenueMtd += tx.Amount
	}
	usages, _ := model.Query[models.BuildCreditUsage]().Get(r)
	var totalTokens int64
	var totalCost float64
	for _, u := range usages {
		totalTokens += u.TotalTokens
		totalCost += u.EstimatedCost
	}
	totalFiles, _ := model.Query[models.ProjectFile]().Count(r)
	totalReferrals, _ := model.Query[models.Referral]().Count(r)

	return inertia.Render("Admin/Overview", inertia.Props{
		"user":       user,
		"appVersion": "1.0.6",
		"stats": map[string]any{
			"total_users":          usersCount,
			"active_subscriptions": len(activeSubs),
			"mrr":                  mrr,
			"revenue_mtd":          revenueMtd,
			"total_projects":       projectsCount,
		},
		"changes": map[string]any{
			"users":         map[string]any{"value": 0, "trend": "neutral"},
			"subscriptions": map[string]any{"value": 0, "trend": "neutral"},
			"revenue":       map[string]any{"value": 0, "trend": "neutral"},
			"projects":      map[string]any{"value": 0, "trend": "neutral"},
		},
		"subscriptionDistribution": []any{},
		"revenueByPaymentMethod":   []any{},
		"aiUsage": map[string]any{
			"total_tokens":   totalTokens,
			"estimated_cost": totalCost,
			"request_count":  len(usages),
			"unique_users":   usersCount,
			"own_key_users":  0,
			"platform_users": usersCount,
		},
		"aiUsageByProvider": []any{},
		"aiUsageTrend":      []any{},
		"referralStats": map[string]any{
			"total":            totalReferrals,
			"converted":        0,
			"credited":         0,
			"commission_paid":  0,
			"pending_earnings": 0,
		},
		"storageStats": map[string]any{
			"total_storage_bytes": 0,
			"total_storage_mb":    0,
			"total_files":         totalFiles,
			"projects_with_files": 0,
			"storage_by_type":     []any{},
			"top_users":           []any{},
		},
		"firebaseStats": map[string]any{
			"system_configured":             false,
			"system_status":                 map[string]any{"connected": false, "error": nil},
			"admin_sdk_configured":          false,
			"admin_sdk_status":              map[string]any{"connected": false, "error": nil},
			"projects_using_firebase":       0,
			"projects_with_custom_firebase": 0,
			"projects_with_admin_sdk":       0,
		},
		"trends": map[string]any{
			"revenue":  []any{},
			"users":    []any{},
			"projects": []any{},
		},
	})
}

func UsersIndex(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	users, err := model.Query[models.User]().OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if users == nil {
		users = []models.User{}
	}
	return inertia.Render("Admin/Users", inertia.Props{
		"user": user,
		"users": map[string]any{
			"data":         users,
			"current_page": 1,
			"last_page":    1,
			"per_page":     15,
			"total":        len(users),
			"from":         1,
			"to":           len(users),
			"links":        []any{},
		},
	})
}

func PlansIndex(r *web.Request) *web.Response {
	plans, err := model.Query[models.Plan]().OrderBy("sort_order").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if plans == nil {
		plans = []models.Plan{}
	}
	var activeCount int
	for _, p := range plans {
		if p.IsActive {
			activeCount++
		}
	}
	totalSubs, _ := model.Query[models.Subscription]().Where("status", "=", "active").Count(r)
	return inertia.Render("Admin/Plans/Index", inertia.Props{
		"plans": plans,
		"stats": map[string]any{
			"total_plans":       len(plans),
			"active_plans":      activeCount,
			"total_subscribers": totalSubs,
		},
		"filters": map[string]any{
			"search": r.URL.Query().Get("search"),
			"status": r.URL.Query().Get("status"),
		},
	})
}

func SubscriptionsIndex(r *web.Request) *web.Response {
	subs, err := model.Query[models.Subscription]().OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if subs == nil {
		subs = []models.Subscription{}
	}
	plans, _ := model.Query[models.Plan]().OrderBy("sort_order").Get(r)
	return inertia.Render("Admin/Subscriptions", inertia.Props{
		"subscriptions": map[string]any{
			"data":         subs,
			"current_page": 1,
			"last_page":    1,
			"per_page":     15,
			"total":        len(subs),
			"links":        []any{},
		},
		"plans": plans,
		"filters": map[string]any{
			"search":         "",
			"status":         "",
			"plan_id":        "",
			"payment_method": "",
		},
	})
}

func SubscriptionsStore(r *web.Request) *web.Response {
	input, err := r.Validate[StoreSubscriptionForm]()
	if err != nil {
		return web.Fail(err)
	}
	plan, err := model.Query[models.Plan]().Where("id", "=", input.PlanID).First(r)
	if err != nil {
		return web.Fail(err)
	}
	user, err := model.Query[models.User]().Where("id", "=", input.UserID).First(r)
	if err != nil {
		return web.Fail(err)
	}

	now := time.Now().UTC()
	renewal := now.AddDate(0, 1, 0)
	sub := models.Subscription{
		UserID:     user.ID,
		PlanID:     plan.ID,
		Status:     input.Status,
		Amount:     plan.Price,
		AdminNotes: input.AdminNotes,
		StartsAt:   &now,
		RenewalAt:  &renewal,
	}
	if err := model.Create(r, &sub); err != nil {
		return web.Fail(err)
	}

	user.PlanID = &plan.ID
	user.BuildCredits = plan.MonthlyBuildCredits
	if err := model.Save(r, &user); err != nil {
		return web.Fail(err)
	}
	return web.Back().With("status", "subscription-created")
}

func AiProvidersIndex(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	providers, err := model.Query[models.AiProvider]().OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	formatted := make([]map[string]any, 0, len(providers))
	for _, p := range providers {
		cfg := map[string]any{
			"base_url":              p.BaseURL(),
			"default_model":         p.DefaultModel(),
			"max_tokens":            16384,
			"summarizer_max_tokens": 3000,
		}
		if p.Config != nil && *p.Config != "" {
			_ = json.Unmarshal([]byte(*p.Config), &cfg)
		}
		var availModels []string
		if p.AvailableModels != nil && *p.AvailableModels != "" {
			_ = json.Unmarshal([]byte(*p.AvailableModels), &availModels)
		}
		if len(availModels) == 0 {
			availModels = models.DefaultModels[models.TypeWolinet]
		}
		plansCount, _ := model.Query[models.Plan]().Where("ai_provider_id", "=", p.ID).Count(r)
		formatted = append(formatted, map[string]any{
			"id":               p.ID,
			"name":             p.Name,
			"type":             p.Type,
			"type_label":       models.ProviderTypes[p.Type],
			"has_credentials":  p.APIKey() != "",
			"config":           cfg,
			"available_models": availModels,
			"status":           p.Status,
			"is_default":       p.IsDefault,
			"total_requests":   p.TotalRequests,
			"last_used_at":     p.LastUsedAt,
			"plans_count":      plansCount,
			"created_at":       p.CreatedAt,
		})
	}
	return inertia.Render("Admin/AiProviders", inertia.Props{
		"user":             user,
		"providers":        formatted,
		"providerTypes":    models.ProviderTypes,
		"defaultBaseUrls":  models.DefaultBaseURLs,
		"defaultModels":    models.DefaultModels,
		"modelPricing":     map[string]any{},
		"tokensPerProject": 300000,
	})
}

func AiProvidersStore(r *web.Request) *web.Response {
	input, err := r.Validate[StoreAiProviderForm]()
	if err != nil {
		return web.Fail(err)
	}
	p := models.AiProvider{
		Name:        input.Name,
		Type:        input.Type,
		Credentials: &crypt.Encrypted[map[string]any]{Value: map[string]any{"api_key": input.APIKey}},
		Status:      "active",
		IsDefault:   input.IsDefault,
	}
	if err := model.Create(r, &p); err != nil {
		return web.Fail(err)
	}
	return web.Back().With("status", "ai-provider-created")
}

func AiProvidersTest(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("aiProvider"), 10, 64)
	if err != nil {
		return web.Fail(err)
	}
	p, err := model.Query[models.AiProvider]().Where("id", "=", id).First(r)
	if err != nil {
		return web.Fail(err)
	}
	list, err := services.From(r).Lango.Models(r, p.APIKey())
	if err != nil {
		return web.JSON(map[string]any{"success": false, "message": err.Error()}).WithStatus(http.StatusUnprocessableEntity)
	}
	return web.JSON(map[string]any{
		"success": true,
		"message": fmt.Sprintf("Connected to Wolinet Lango (%d models available)", len(list)),
		"models":  list,
	})
}

func BuildersIndex(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	builders, err := model.Query[models.Builder]().OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if builders == nil {
		builders = []models.Builder{}
	}
	return inertia.Render("Admin/Builders", inertia.Props{
		"user":     user,
		"builders": builders,
	})
}

func SettingsIndex(r *web.Request) *web.Response {
	rows, err := model.Query[models.SystemSetting]().Get(r)
	if err != nil {
		return web.Fail(err)
	}
	flat := map[string]string{}
	for _, s := range rows {
		if s.Value != nil {
			flat[s.Key] = *s.Value
		}
	}
	getStr := func(k, def string) string {
		if v, ok := flat[k]; ok && v != "" {
			return v
		}
		return def
	}
	getBool := func(k string, def bool) bool {
		if v, ok := flat[k]; ok {
			return v == "1" || v == "true"
		}
		return def
	}

	grouped := map[string]any{
		"general": map[string]any{
			"site_name":            getStr("site_name", "Wolicode"),
			"site_tagline":         getStr("site_tagline", "Autonomous AI App Builder by Wolinet"),
			"site_description":     getStr("site_description", "Build full-stack websites and autonomous AI applications with Wolinet AI."),
			"default_theme":        getStr("default_theme", "system"),
			"color_theme":          getStr("color_theme", "blue"),
			"default_locale":       getStr("default_locale", "en"),
			"timezone":             getStr("timezone", "UTC"),
			"date_format":          getStr("date_format", "Y-m-d"),
			"landing_page_enabled": getBool("landing_page_enabled", true),
			"default_currency":     getStr("default_currency", "USD"),
		},
		"plans": map[string]any{
			"default_plan_id": getStr("default_plan_id", ""),
		},
		"referral": map[string]any{
			"referral_enabled":         getBool("referral_enabled", true),
			"referral_commission_rate": getStr("referral_commission_rate", "20"),
			"referral_signup_bonus":    getStr("referral_signup_bonus", "5"),
		},
		"domains": map[string]any{
			"domain_enable_subdomains":     getBool("domain_enable_subdomains", false),
			"domain_enable_custom_domains": getBool("domain_enable_custom_domains", false),
			"domain_base_domain":           getStr("domain_base_domain", ""),
		},
		"auth": map[string]any{
			"enable_registration":        getBool("enable_registration", true),
			"require_email_verification": getBool("require_email_verification", false),
			"recaptcha_enabled":          getBool("recaptcha_enabled", false),
		},
		"email": map[string]any{
			"mail_mailer":       getStr("mail_mailer", "log"),
			"mail_from_address": getStr("mail_from_address", "hello@example.com"),
			"mail_from_name":    getStr("mail_from_name", "Wolicode"),
		},
		"gdpr": map[string]any{
			"cookie_consent_enabled": getBool("cookie_consent_enabled", false),
			"data_retention_days":    getStr("data_retention_days", "365"),
		},
		"integrations": map[string]any{
			"broadcast_driver":    getStr("broadcast_driver", "reverb"),
			"reverb_host":         getStr("reverb_host", "127.0.0.1"),
			"reverb_port":         getStr("reverb_port", "8002"),
			"reverb_scheme":       getStr("reverb_scheme", "http"),
			"reverb_app_id":       getStr("reverb_app_id", "wolicode-local"),
			"reverb_key":          getStr("reverb_key", "wolicode-reverb-key"),
			"default_ai_provider": getStr("default_ai_provider", ""),
		},
		"prompts": map[string]any{
			"builder_system_prompt":  getStr("builder_system_prompt", ""),
			"builder_compact_prompt": getStr("builder_compact_prompt", ""),
		},
	}

	plans, _ := model.Query[models.Plan]().OrderBy("sort_order").Get(r)
	providers, _ := model.Query[models.AiProvider]().OrderByDesc("id").Get(r)
	builders, _ := model.Query[models.Builder]().OrderBy("id").Get(r)
	languages, _ := model.Query[models.Language]().OrderBy("sort_order").Get(r)

	return inertia.Render("Admin/Settings", inertia.Props{
		"settings":           grouped,
		"plans":              plans,
		"aiProviders":        providers,
		"builders":           builders,
		"languages":          languages,
		"notificationEvents": []any{},
	})
}

func DefaultPrompts(r *web.Request) *web.Response {
	sysBytes, _ := os.ReadFile(filepath.Join("..", "builder", "prompts", "system.md"))
	cmpBytes, _ := os.ReadFile(filepath.Join("..", "builder", "prompts", "compact.md"))
	return web.JSON(map[string]any{
		"system_prompt":  string(sysBytes),
		"compact_prompt": string(cmpBytes),
	})
}

func TransactionsIndex(r *web.Request) *web.Response {
	txs, _ := model.Query[models.Transaction]().OrderByDesc("id").Get(r)
	if txs == nil {
		txs = []models.Transaction{}
	}
	return inertia.Render("Admin/Transactions", inertia.Props{
		"transactions": map[string]any{
			"data":         txs,
			"current_page": 1,
			"last_page":    1,
			"per_page":     15,
			"total":        len(txs),
			"links":        []any{},
		},
		"filters": map[string]any{
			"search":    "",
			"status":    "",
			"date_from": "",
			"date_to":   "",
		},
	})
}

func ReferralsIndex(r *web.Request) *web.Response {
	txs, _ := model.Query[models.ReferralCreditTransaction]().OrderByDesc("id").Get(r)
	if txs == nil {
		txs = []models.ReferralCreditTransaction{}
	}
	return inertia.Render("Admin/Referrals", inertia.Props{
		"transactions": map[string]any{
			"data":         txs,
			"current_page": 1,
			"last_page":    1,
			"per_page":     15,
			"total":        len(txs),
			"links":        []any{},
		},
		"filters": map[string]any{
			"search": "",
			"type":   "",
		},
		"types": []string{"signup_bonus", "purchase_commission", "credit_redemption", "admin_adjustment"},
	})
}

func LanguagesIndex(r *web.Request) *web.Response {
	langs, _ := model.Query[models.Language]().OrderBy("sort_order").Get(r)
	if langs == nil {
		langs = []models.Language{}
	}
	return inertia.Render("Admin/Languages/Index", inertia.Props{
		"languages":        langs,
		"availableLocales": []string{"en", "es", "fr", "de", "ar", "sw", "zh"},
	})
}

func RefreshStats(r *web.Request) *web.Response {
	return web.Back()
}

func UpdateSettings(r *web.Request) *web.Response {
	group := r.PathValue("group")
	if group == "" {
		group = "general"
	}
	if payload, err := r.Bind[map[string]any](); err == nil {
		for k, v := range payload {
			if v == nil {
				continue
			}
			typ := "string"
			switch v.(type) {
			case bool:
				typ = "boolean"
			case float64, int, int64:
				typ = "integer"
			}
			_ = models.SetSetting(r, k, v, typ, group)
		}
	}
	return web.Back().With("status", "settings-updated")
}

func AiProvidersDestroy(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("aiProvider"), 10, 64)
	if err != nil {
		return web.Fail(err)
	}
	if p, err := model.Query[models.AiProvider]().Where("id", "=", id).First(r); err == nil {
		_ = model.Delete(r, &p)
	}
	return web.Back()
}

func SubscriptionsApprove(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("subscription"), 10, 64)
	if err != nil {
		return web.Fail(err)
	}
	if sub, err := model.Query[models.Subscription]().Where("id", "=", id).First(r); err == nil {
		now := time.Now().UTC()
		sub.Status = "active"
		sub.ApprovedAt = &now
		sub.StartsAt = &now
		_ = model.Save(r, &sub)
	}
	return web.Back()
}

func SubscriptionsCancel(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("subscription"), 10, 64)
	if err != nil {
		return web.Fail(err)
	}
	if sub, err := model.Query[models.Subscription]().Where("id", "=", id).First(r); err == nil {
		now := time.Now().UTC()
		sub.Status = "cancelled"
		sub.CancelledAt = &now
		_ = model.Save(r, &sub)
	}
	return web.Back()
}

func domainSettingsProp(r *web.Request) map[string]any {
	return map[string]any{
		"subdomainsEnabled":    models.GetSettingBool(r, "domain_enable_subdomains", true),
		"customDomainsEnabled": models.GetSettingBool(r, "domain_enable_custom_domains", true),
		"baseDomain":           models.GetSetting(r, "domain_base_domain", "example.com"),
	}
}

func PlansCreate(r *web.Request) *web.Response {
	providers, _ := model.Query[models.AiProvider]().Get(r)
	builders, _ := model.Query[models.Builder]().Get(r)
	return inertia.Render("Admin/Plans/Create", inertia.Props{
		"aiProviders":    providers,
		"builders":       builders,
		"domainSettings": domainSettingsProp(r),
	})
}

func PlansEdit(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("plan"), 10, 64)
	if err != nil {
		return web.Fail(err)
	}
	plan, err := model.Query[models.Plan]().Where("id", "=", id).First(r)
	if err != nil {
		return web.Fail(err)
	}
	providers, _ := model.Query[models.AiProvider]().Get(r)
	builders, _ := model.Query[models.Builder]().Get(r)
	return inertia.Render("Admin/Plans/Edit", inertia.Props{
		"plan":           plan,
		"aiProviders":    providers,
		"builders":       builders,
		"domainSettings": domainSettingsProp(r),
	})
}

func SubscriptionShow(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("subscription"), 10, 64)
	if err != nil {
		return web.Fail(err)
	}
	sub, err := model.Query[models.Subscription]().Where("id", "=", id).First(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Admin/SubscriptionDetails", inertia.Props{
		"subscription": sub,
	})
}

func TransactionShow(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("transaction"), 10, 64)
	if err != nil {
		return web.Fail(err)
	}
	tx, err := model.Query[models.Transaction]().Where("id", "=", id).First(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Admin/TransactionDetails", inertia.Props{
		"transaction": tx,
	})
}
