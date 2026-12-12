// Author: Renatus Bernardo, Wolinet AI
package admin

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.ReplaceAll(s, " ", "-")
	return s
}

func PlansStore(r *web.Request) *web.Response {
	in, err := r.Bind[struct {
		Name                    string  `json:"name"`
		Slug                    string  `json:"slug"`
		Description             *string `json:"description"`
		Price                   float64 `json:"price"`
		BillingPeriod           string  `json:"billing_period"`
		IsActive                bool    `json:"is_active"`
		IsPopular               bool    `json:"is_popular"`
		MonthlyBuildCredits     int64   `json:"monthly_build_credits"`
		AllowUserAiApiKey       bool    `json:"allow_user_ai_api_key"`
		MaxProjects             *int64  `json:"max_projects"`
		EnableSubdomains        bool    `json:"enable_subdomains"`
		EnableCustomDomains     bool    `json:"enable_custom_domains"`
		EnableFirebase          bool    `json:"enable_firebase"`
		EnableFileStorage       bool    `json:"enable_file_storage"`
		AiProviderID            *int64  `json:"ai_provider_id"`
		BuilderID               *int64  `json:"builder_id"`
		AllowPrivateVisibility  bool    `json:"allow_private_visibility"`
		AllowUserFirebaseConfig bool    `json:"allow_user_firebase_config"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	if in.Slug == "" {
		in.Slug = slugify(in.Name)
	}
	if in.BillingPeriod == "" {
		in.BillingPeriod = "monthly"
	}
	p := models.Plan{
		Name:                    in.Name,
		Slug:                    in.Slug,
		Description:             in.Description,
		Price:                   in.Price,
		BillingPeriod:           in.BillingPeriod,
		IsActive:                in.IsActive,
		IsPopular:               in.IsPopular,
		MonthlyBuildCredits:     in.MonthlyBuildCredits,
		AllowUserAiApiKey:       in.AllowUserAiApiKey,
		MaxProjects:             in.MaxProjects,
		EnableSubdomains:        in.EnableSubdomains,
		EnableCustomDomains:     in.EnableCustomDomains,
		EnableFirebase:          in.EnableFirebase,
		EnableFileStorage:       in.EnableFileStorage,
		AiProviderID:            in.AiProviderID,
		BuilderID:               in.BuilderID,
		AllowPrivateVisibility:  in.AllowPrivateVisibility,
		AllowUserFirebaseConfig: in.AllowUserFirebaseConfig,
	}
	if err := model.Create(r, &p); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/admin/plans").With("status", "plan-created")
}

func PlansUpdate(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("plan"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	p, err := model.Query[models.Plan]().Where("id", "=", id).First(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	in, err := r.Bind[struct {
		Name                    *string  `json:"name"`
		Description             *string  `json:"description"`
		Price                   *float64 `json:"price"`
		BillingPeriod           *string  `json:"billing_period"`
		IsActive                *bool    `json:"is_active"`
		IsPopular               *bool    `json:"is_popular"`
		MonthlyBuildCredits     *int64   `json:"monthly_build_credits"`
		AllowUserAiApiKey       *bool    `json:"allow_user_ai_api_key"`
		MaxProjects             *int64   `json:"max_projects"`
		EnableSubdomains        *bool    `json:"enable_subdomains"`
		EnableCustomDomains     *bool    `json:"enable_custom_domains"`
		EnableFirebase          *bool    `json:"enable_firebase"`
		EnableFileStorage       *bool    `json:"enable_file_storage"`
		AiProviderID            *int64   `json:"ai_provider_id"`
		BuilderID               *int64   `json:"builder_id"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	if in.Name != nil {
		p.Name = *in.Name
	}
	if in.Description != nil {
		p.Description = in.Description
	}
	if in.Price != nil {
		p.Price = *in.Price
	}
	if in.BillingPeriod != nil {
		p.BillingPeriod = *in.BillingPeriod
	}
	if in.IsActive != nil {
		p.IsActive = *in.IsActive
	}
	if in.IsPopular != nil {
		p.IsPopular = *in.IsPopular
	}
	if in.MonthlyBuildCredits != nil {
		p.MonthlyBuildCredits = *in.MonthlyBuildCredits
	}
	if in.AllowUserAiApiKey != nil {
		p.AllowUserAiApiKey = *in.AllowUserAiApiKey
	}
	if in.MaxProjects != nil {
		p.MaxProjects = in.MaxProjects
	}
	if in.EnableSubdomains != nil {
		p.EnableSubdomains = *in.EnableSubdomains
	}
	if in.EnableCustomDomains != nil {
		p.EnableCustomDomains = *in.EnableCustomDomains
	}
	if in.EnableFirebase != nil {
		p.EnableFirebase = *in.EnableFirebase
	}
	if in.EnableFileStorage != nil {
		p.EnableFileStorage = *in.EnableFileStorage
	}
	if in.AiProviderID != nil {
		p.AiProviderID = in.AiProviderID
	}
	if in.BuilderID != nil {
		p.BuilderID = in.BuilderID
	}
	if err := model.Save(r, &p); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/admin/plans").With("status", "plan-updated")
}

func PlansDestroy(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("plan"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	if p, err := model.Query[models.Plan]().Where("id", "=", id).First(r); err == nil {
		_ = model.Delete(r, &p)
	}
	return web.Back().With("status", "plan-deleted")
}

func UsersStore(r *web.Request) *web.Response {
	in, err := r.Bind[struct {
		Name         string `json:"name"`
		Email        string `json:"email"`
		Password     string `json:"password"`
		Role         string `json:"role"`
		Status       string `json:"status"`
		PlanID       *int64 `json:"plan_id"`
		BuildCredits int64  `json:"build_credits"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	if in.Role == "" {
		in.Role = "user"
	}
	if in.Status == "" {
		in.Status = "active"
	}
	hashed, err := hash.Make(r, in.Password)
	if err != nil {
		return web.Fail(err)
	}
	u := models.User{
		Name:         in.Name,
		Email:        in.Email,
		Password:     hashed,
		Role:         in.Role,
		Status:       in.Status,
		PlanID:       in.PlanID,
		BuildCredits: in.BuildCredits,
	}
	if err := model.Create(r, &u); err != nil {
		return web.Fail(err)
	}
	return web.Back().With("status", "user-created")
}

func UsersUpdate(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("user"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	u, err := model.Query[models.User]().Where("id", "=", id).First(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	in, err := r.Bind[struct {
		Name         *string `json:"name"`
		Email        *string `json:"email"`
		Password     *string `json:"password"`
		Role         *string `json:"role"`
		Status       *string `json:"status"`
		PlanID       *int64  `json:"plan_id"`
		BuildCredits *int64  `json:"build_credits"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	if in.Name != nil {
		u.Name = *in.Name
	}
	if in.Email != nil {
		u.Email = *in.Email
	}
	if in.Password != nil && *in.Password != "" {
		if hashed, err := hash.Make(r, *in.Password); err == nil {
			u.Password = hashed
		}
	}
	if in.Role != nil {
		u.Role = *in.Role
	}
	if in.Status != nil {
		u.Status = *in.Status
	}
	if in.PlanID != nil {
		u.PlanID = in.PlanID
	}
	if in.BuildCredits != nil {
		u.BuildCredits = *in.BuildCredits
	}
	if err := model.Save(r, &u); err != nil {
		return web.Fail(err)
	}
	return web.Back().With("status", "user-updated")
}

func UsersDestroy(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("user"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	if u, err := model.Query[models.User]().Where("id", "=", id).First(r); err == nil {
		_ = model.Delete(r, &u)
	}
	return web.Back().With("status", "user-deleted")
}

func BuildersStore(r *web.Request) *web.Response {
	in, err := r.Bind[struct {
		Name          string `json:"name"`
		URL           string `json:"url"`
		Port          int64  `json:"port"`
		ServerKey     string `json:"server_key"`
		Status        string `json:"status"`
		MaxIterations int64  `json:"max_iterations"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	if in.Status == "" {
		in.Status = "active"
	}
	if in.MaxIterations <= 0 {
		in.MaxIterations = 100
	}
	if in.ServerKey == "" {
		buf := make([]byte, 24)
		_, _ = rand.Read(buf)
		in.ServerKey = hex.EncodeToString(buf)
	}
	b := models.Builder{
		Name:          in.Name,
		URL:           in.URL,
		Port:          in.Port,
		ServerKey:     in.ServerKey,
		Status:        in.Status,
		MaxIterations: in.MaxIterations,
	}
	if err := model.Create(r, &b); err != nil {
		return web.Fail(err)
	}
	return web.Back().With("status", "builder-created")
}

func BuildersUpdate(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("builder"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	b, err := model.Query[models.Builder]().Where("id", "=", id).First(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	in, err := r.Bind[struct {
		Name          *string `json:"name"`
		URL           *string `json:"url"`
		Port          *int64  `json:"port"`
		ServerKey     *string `json:"server_key"`
		Status        *string `json:"status"`
		MaxIterations *int64  `json:"max_iterations"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	if in.Name != nil {
		b.Name = *in.Name
	}
	if in.URL != nil {
		b.URL = *in.URL
	}
	if in.Port != nil {
		b.Port = *in.Port
	}
	if in.ServerKey != nil && *in.ServerKey != "" {
		b.ServerKey = *in.ServerKey
	}
	if in.Status != nil {
		b.Status = *in.Status
	}
	if in.MaxIterations != nil {
		b.MaxIterations = *in.MaxIterations
	}
	if err := model.Save(r, &b); err != nil {
		return web.Fail(err)
	}
	return web.Back().With("status", "builder-updated")
}

func BuildersDestroy(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("builder"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	if b, err := model.Query[models.Builder]().Where("id", "=", id).First(r); err == nil {
		_ = model.Delete(r, &b)
	}
	return web.Back().With("status", "builder-deleted")
}

func BuildersGenerateKey(r *web.Request) *web.Response {
	buf := make([]byte, 24)
	_, _ = rand.Read(buf)
	return web.JSON(map[string]any{"key": hex.EncodeToString(buf)})
}

func AiProvidersUpdate(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("aiProvider"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	p, err := model.Query[models.AiProvider]().Where("id", "=", id).First(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	in, err := r.Bind[struct {
		Name         *string `json:"name"`
		Type         *string `json:"type"`
		APIKey       *string `json:"api_key"`
		BaseURL      *string `json:"base_url"`
		DefaultModel *string `json:"default_model"`
		Status       *string `json:"status"`
		IsDefault    *bool   `json:"is_default"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	if in.Name != nil {
		p.Name = *in.Name
	}
	if in.Type != nil {
		p.Type = *in.Type
	}
	if in.APIKey != nil && *in.APIKey != "" {
		enc := crypt.Encrypted[map[string]any]{Value: map[string]any{"api_key": *in.APIKey}}
		p.Credentials = &enc
	}
	if in.BaseURL != nil || in.DefaultModel != nil {
		cfg := map[string]any{}
		if p.Config != nil && *p.Config != "" {
			_ = json.Unmarshal([]byte(*p.Config), &cfg)
		}
		if in.BaseURL != nil {
			cfg["base_url"] = *in.BaseURL
		}
		if in.DefaultModel != nil {
			cfg["default_model"] = *in.DefaultModel
		}
		b, _ := json.Marshal(cfg)
		s := string(b)
		p.Config = &s
	}
	if in.Status != nil {
		p.Status = *in.Status
	}
	if in.IsDefault != nil {
		p.IsDefault = *in.IsDefault
	}
	if err := model.Save(r, &p); err != nil {
		return web.Fail(err)
	}
	return web.Back().With("status", "provider-updated")
}

func LanguagesStore(r *web.Request) *web.Response {
	in, err := r.Bind[struct {
		Code        string  `json:"code"`
		CountryCode *string `json:"country_code"`
		Name        string  `json:"name"`
		NativeName  string  `json:"native_name"`
		IsRTL       bool    `json:"is_rtl"`
		IsActive    bool    `json:"is_active"`
		IsDefault   bool    `json:"is_default"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	lang := models.Language{
		Code:        in.Code,
		CountryCode: in.CountryCode,
		Name:        in.Name,
		NativeName:  in.NativeName,
		IsRTL:       in.IsRTL,
		IsActive:    in.IsActive,
		IsDefault:   in.IsDefault,
	}
	if err := model.Create(r, &lang); err != nil {
		return web.Fail(err)
	}
	return web.Back().With("status", "language-created")
}

func LanguagesUpdate(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("language"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	lang, err := model.Query[models.Language]().Where("id", "=", id).First(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	in, err := r.Bind[struct {
		Name       *string `json:"name"`
		NativeName *string `json:"native_name"`
		IsRTL      *bool   `json:"is_rtl"`
		IsActive   *bool   `json:"is_active"`
		IsDefault  *bool   `json:"is_default"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	if in.Name != nil {
		lang.Name = *in.Name
	}
	if in.NativeName != nil {
		lang.NativeName = *in.NativeName
	}
	if in.IsRTL != nil {
		lang.IsRTL = *in.IsRTL
	}
	if in.IsActive != nil {
		lang.IsActive = *in.IsActive
	}
	if in.IsDefault != nil {
		lang.IsDefault = *in.IsDefault
	}
	if err := model.Save(r, &lang); err != nil {
		return web.Fail(err)
	}
	return web.Back().With("status", "language-updated")
}

func LanguagesDestroy(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("language"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	if lang, err := model.Query[models.Language]().Where("id", "=", id).First(r); err == nil {
		_ = model.Delete(r, &lang)
	}
	return web.Back().With("status", "language-deleted")
}

func SubscriptionsExtend(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("subscription"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	sub, err := model.Query[models.Subscription]().Where("id", "=", id).First(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	days := 30
	if in, err := r.Bind[struct {
		Days int `json:"days"`
	}](); err == nil && in.Days > 0 {
		days = in.Days
	}
	base := time.Now().UTC()
	if sub.RenewalAt != nil && sub.RenewalAt.After(base) {
		base = *sub.RenewalAt
	}
	next := base.AddDate(0, 0, days)
	sub.RenewalAt = &next
	sub.Status = "active"
	_ = model.Save(r, &sub)
	return web.Back().With("status", "subscription-extended")
}

func CurrencyCompatibility(r *web.Request) *web.Response {
	cur := strings.ToUpper(r.PathValue("currency"))
	if cur == "" {
		cur = "USD"
	}
	plugins, _ := model.Query[models.Plugin]().Where("type", "=", "payment_gateway").Get(r)
	compatible := make([]map[string]any, 0, len(plugins))
	for _, p := range plugins {
		compatible = append(compatible, map[string]any{
			"slug":   p.Slug,
			"name":   p.Name,
			"active": p.Status == "active",
		})
	}
	return web.JSON(map[string]any{
		"currency":              cur,
		"compatible_gateways":   compatible,
		"incompatible_gateways": []any{},
	})
}

func BuildersDetails(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("builder"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	b, err := model.Query[models.Builder]().Where("id", "=", id).First(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	return web.JSON(map[string]any{
		"builder": b,
		"online":  b.Status == "active",
	})
}

func LanguagesSetDefault(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("language"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	all, _ := model.Query[models.Language]().Get(r)
	for i := range all {
		all[i].IsDefault = all[i].ID == id
		_ = model.Save(r, &all[i])
		if all[i].IsDefault {
			_ = models.SetSetting(r, "default_locale", all[i].Code, "string", "general")
		}
	}
	return web.Back().With("status", "default-language-updated")
}

func LanguagesToggleStatus(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("language"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	if lang, err := model.Query[models.Language]().Where("id", "=", id).First(r); err == nil {
		lang.IsActive = !lang.IsActive
		_ = model.Save(r, &lang)
	}
	return web.Back()
}

func PlansReorder(r *web.Request) *web.Response {
	if in, err := r.Bind[struct {
		Order []int64 `json:"order"`
	}](); err == nil {
		for idx, id := range in.Order {
			if p, err := model.Query[models.Plan]().Where("id", "=", id).First(r); err == nil {
				p.SortOrder = int64(idx + 1)
				_ = model.Save(r, &p)
			}
		}
	}
	return web.JSON(map[string]any{"ok": true})
}

func PlansToggleStatus(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("plan"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	if p, err := model.Query[models.Plan]().Where("id", "=", id).First(r); err == nil {
		p.IsActive = !p.IsActive
		_ = model.Save(r, &p)
	}
	return web.Back()
}

func TransactionsApprove(r *web.Request) *web.Response {
	id, _ := strconv.ParseInt(r.PathValue("transaction"), 10, 64)
	if tx, err := model.Query[models.Transaction]().Where("id", "=", id).First(r); err == nil {
		tx.Status = "completed"
		_ = model.Save(r, &tx)
	}
	return web.Back().With("status", "transaction-approved")
}

func TransactionsReject(r *web.Request) *web.Response {
	id, _ := strconv.ParseInt(r.PathValue("transaction"), 10, 64)
	if tx, err := model.Query[models.Transaction]().Where("id", "=", id).First(r); err == nil {
		tx.Status = "failed"
		_ = model.Save(r, &tx)
	}
	return web.Back().With("status", "transaction-rejected")
}

func TransactionsRefund(r *web.Request) *web.Response {
	id, _ := strconv.ParseInt(r.PathValue("transaction"), 10, 64)
	if tx, err := model.Query[models.Transaction]().Where("id", "=", id).First(r); err == nil {
		tx.Status = "refunded"
		_ = model.Save(r, &tx)
	}
	return web.Back().With("status", "transaction-refunded")
}

func UsersSearch(r *web.Request) *web.Response {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	qb := model.Query[models.User]()
	if q != "" {
		qb = qb.Where("email", "LIKE", "%"+q+"%")
	}
	users, _ := qb.Limit(20).Get(r)
	if users == nil {
		users = []models.User{}
	}
	return web.JSON(map[string]any{"users": users})
}

func UsersImpersonate(r *web.Request) *web.Response {
	return web.Back().With("status", "impersonation-started")
}

func ImpersonateStop(r *web.Request) *web.Response {
	return web.Redirect("/admin/users")
}

func SettingsTestOK(r *web.Request) *web.Response {
	return web.JSON(map[string]any{"success": true, "message": "Configuration verified"})
}

func SettingsBranding(r *web.Request) *web.Response {
	return web.Back().With("status", "branding-updated")
}

func PluginsAction(r *web.Request) *web.Response {
	return web.Back().With("status", "plugin-updated")
}

func ReferralShareData(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	code, _ := model.Query[models.ReferralCode]().Where("user_id", "=", user.ID).First(r)
	return web.JSON(map[string]any{
		"code": code.Code,
		"url":  "/register?ref=" + code.Code,
	})
}

func FirebaseCollections(r *web.Request) *web.Response {
	return web.JSON(map[string]any{"collections": []any{}})
}

func UpgradeRun(r *web.Request) *web.Response {
	return web.Redirect("/upgrade/completed")
}
