// Author: Renatus Bernardo, Wolinet AI
package seeders

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/model"

	"app/models"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database, WithoutEvents: true},
}

func database(ctx context.Context) error {
	if err := seedBuilders(ctx); err != nil {
		return err
	}
	if err := seedPlans(ctx); err != nil {
		return err
	}
	if err := seedLanguages(ctx); err != nil {
		return err
	}
	if err := seedTemplates(ctx); err != nil {
		return err
	}
	return seedSystemSettings(ctx)
}

func seedBuilders(ctx context.Context) error {
	if _, err := model.Query[models.Builder]().First(ctx); err == nil {
		return nil
	}
	return model.Create(ctx, &models.Builder{
		Name:          "Local Builder",
		URL:           "http://127.0.0.1",
		Port:          8891,
		ServerKey:     "wolicode-local-dev-key",
		Status:        "active",
		MaxIterations: 100,
	})
}

func seedPlans(ctx context.Context) error {
	if _, err := model.Query[models.Plan]().First(ctx); err == nil {
		return nil
	}

	plans := []models.Plan{
		{
			Name:                "Free",
			Slug:                "free",
			Price:               0,
			BillingPeriod:       "monthly",
			IsActive:            true,
			SortOrder:           1,
			MonthlyBuildCredits: 10000,
			MaxFileSizeMB:       5,
		},
		{
			Name:                   "Pro",
			Slug:                   "pro",
			Price:                  19.99,
			BillingPeriod:          "monthly",
			IsActive:               true,
			IsPopular:              true,
			SortOrder:              2,
			MonthlyBuildCredits:    500000,
			AllowUserAiApiKey:      true,
			EnableSubdomains:       true,
			AllowPrivateVisibility: true,
			EnableCustomDomains:    true,
			EnableFirebase:         true,
			EnableFileStorage:      true,
			MaxFileSizeMB:          10,
		},
		{
			Name:                    "Enterprise",
			Slug:                    "enterprise",
			Price:                   99.99,
			BillingPeriod:           "monthly",
			IsActive:                true,
			SortOrder:               3,
			MonthlyBuildCredits:     -1,
			AllowUserAiApiKey:       true,
			EnableSubdomains:        true,
			AllowPrivateVisibility:  true,
			EnableCustomDomains:     true,
			EnableFirebase:          true,
			AllowUserFirebaseConfig: true,
			EnableFileStorage:       true,
			MaxFileSizeMB:           50,
		},
	}

	for i := range plans {
		if err := model.Create(ctx, &plans[i]); err != nil {
			return err
		}
	}
	return nil
}

func seedLanguages(ctx context.Context) error {
	if _, err := model.Query[models.Language]().Where("code", "=", "en").First(ctx); err == nil {
		return nil
	}
	cc := "US"
	return model.Create(ctx, &models.Language{
		Code:        "en",
		CountryCode: &cc,
		Name:        "English",
		NativeName:  "English",
		IsActive:    true,
		IsDefault:   true,
		SortOrder:   1,
	})
}

func seedTemplates(ctx context.Context) error {
	if _, err := model.Query[models.Template]().Where("slug", "=", "default").First(ctx); err == nil {
		return nil
	}
	slug := "default"
	cat := "Starter"
	return model.Create(ctx, &models.Template{
		Slug:     &slug,
		Name:     "Default",
		Category: &cat,
		Version:  "1.0.0",
		IsSystem: true,
	})
}

func seedSystemSettings(ctx context.Context) error {
	defaults := []struct {
		key   string
		val   any
		typ   string
		group string
	}{
		{"site_name", "Wolicode", "string", "general"},
		{"site_tagline", "Autonomous AI Web & App Builder by Wolinet", "string", "general"},
		{"color_theme", "blue", "string", "general"},
		{"broadcast_driver", "reverb", "string", "integrations"},
		{"domain_enable_subdomains", true, "boolean", "domains"},
		{"domain_enable_custom_domains", true, "boolean", "domains"},
	}
	for _, d := range defaults {
		if models.GetSetting(ctx, d.key, "") == "" {
			if err := models.SetSetting(ctx, d.key, d.val, d.typ, d.group); err != nil {
				return err
			}
		}
	}
	return nil
}
