// Author: Renatus Bernardo, Wolinet AI
package bootstrap

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/mysql"
	"go.laravel.com/db/postgres"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Web.Append(auth.Session[models.User]{})

			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
			})
		},
		Views: resources.Views,

		Drivers:    []db.Driver{postgres.Driver, mysql.Driver, sqlite.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}

var (
	transMu    sync.RWMutex
	transCache = map[string]map[string]string{}
)

func loadTranslations(locale string) map[string]string {
	if locale == "" {
		locale = "en"
	}
	transMu.RLock()
	if cached, ok := transCache[locale]; ok {
		transMu.RUnlock()
		return cached
	}
	transMu.RUnlock()

	merged := map[string]string{}
	loadDir := func(loc string) {
		files, _ := filepath.Glob(filepath.Join("lang", loc, "*.json"))
		for _, f := range files {
			raw, err := os.ReadFile(f)
			if err != nil {
				continue
			}
			var m map[string]string
			if json.Unmarshal(raw, &m) == nil {
				for k, v := range m {
					merged[k] = v
				}
			}
		}
	}
	loadDir("en")
	if locale != "en" {
		loadDir(locale)
	}

	transMu.Lock()
	transCache[locale] = merged
	transMu.Unlock()
	return merged
}

func share(r *web.Request) (inertia.Props, error) {
	cfg := config.From(r)
	user := models.CurrentUser(r)

	siteName := cfg.App.Name
	if s := models.GetSetting(r, "site_name", ""); s != "" {
		siteName = s
	}

	var recentProjects any
	var userCredits any
	var unreadCount int
	if user != nil {
		if projs, err := model.Query[models.Project]().
			Where("user_id", "=", user.ID).
			WhereNull("deleted_at").
			OrderByDesc("updated_at").
			Limit(5).
			Get(r); err == nil {
			recentProjects = projs
		}
		unlimited := user.HasUnlimitedCredits(r)
		var monthlyLimit int64 = 10000
		if plan, err := user.CurrentPlan(r); err == nil && plan != nil {
			monthlyLimit = plan.MonthlyBuildCredits
		}
		var usingOwnKey bool
		if aiSettings, err := model.Query[models.UserAiSettings]().Where("user_id", "=", user.ID).First(r); err == nil {
			usingOwnKey = aiSettings.PreferredProvider != "" && aiSettings.PreferredProvider != "system" && aiSettings.HasAPIKeyFor(aiSettings.PreferredProvider)
		}
		userCredits = map[string]any{
			"remaining":    user.BuildCredits,
			"monthlyLimit": monthlyLimit,
			"isUnlimited":  unlimited,
			"usingOwnKey":  usingOwnKey,
		}
		unreadCount, _ = model.Query[models.UserNotification]().
			Where("user_id", "=", user.ID).
			WhereNull("read_at").
			Count(r)
	}

	langs, _ := model.Query[models.Language]().Where("is_active", "=", true).OrderBy("sort_order").Get(r)

	driver := models.GetSetting(r, "broadcast_driver", "reverb")
	var broadcastConfig map[string]any
	if driver == "reverb" {
		broadcastConfig = map[string]any{
			"provider": "reverb",
			"key":      models.GetSetting(r, "reverb_key", "wolicode-reverb-key"),
			"host":     models.GetSetting(r, "reverb_host", "127.0.0.1"),
			"port":     models.GetSetting(r, "reverb_port", "8002"),
			"scheme":   models.GetSetting(r, "reverb_scheme", "http"),
		}
	} else {
		broadcastConfig = map[string]any{
			"provider": "pusher",
			"key":      models.GetSetting(r, "pusher_key", ""),
			"cluster":  models.GetSetting(r, "pusher_cluster", "mt1"),
		}
	}

	activeLocale := models.GetSetting(r, "default_locale", "en")
	if user != nil && user.Locale != nil && *user.Locale != "" {
		activeLocale = *user.Locale
	}

	return inertia.Props{
		"name":            siteName,
		"status":          r.Session().Get("status"),
		"auth":            map[string]any{"user": user},
		"recentProjects":  recentProjects,
		"broadcastConfig": broadcastConfig,
		"appSettings": map[string]any{
			"site_name":              siteName,
			"site_tagline":           models.GetSetting(r, "site_tagline", "Autonomous AI Web & App Builder by Wolinet"),
			"site_description":       models.GetSetting(r, "site_description", "Wolicode is an open-source Go platform for autonomously designing, coding, verifying, and deploying full-stack web applications — powered natively by Wolinet AI."),
			"default_theme":          models.GetSetting(r, "default_theme", "system"),
			"color_theme":            models.GetSetting(r, "color_theme", "blue"),
			"default_locale":         models.GetSetting(r, "default_locale", "en"),
			"timezone":               "UTC",
			"date_format":            "Y-m-d",
			"landing_page_enabled":   models.GetSettingBool(r, "landing_page_enabled", true),
			"cookie_consent_enabled": models.GetSettingBool(r, "cookie_consent_enabled", false),
			"enable_registration":    models.GetSettingBool(r, "enable_registration", true),
			"recaptcha_enabled":      false,
			"default_currency":       models.GetSetting(r, "default_currency", "USD"),
			"currency_symbol":        "$",
		},
		"locale": map[string]any{
			"current":   activeLocale,
			"isRtl":     activeLocale == "ar",
			"is_rtl":    activeLocale == "ar",
			"available": langs,
		},
		"flash": map[string]any{
			"success":      r.Session().Get("status"),
			"error":        r.Session().Get("error"),
			"bankTransfer": nil,
		},
		"translations":            loadTranslations(activeLocale),
		"userCredits":             userCredits,
		"unreadNotificationCount": unreadCount,
		"impersonating":           nil,
	}, nil
}
