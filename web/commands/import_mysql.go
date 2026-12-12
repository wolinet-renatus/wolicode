// Author: Renatus Bernardo, Wolinet AI
package commands

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"go.laravel.com/console"
	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type ImportMySQL struct{}

func (*ImportMySQL) Name() string        { return "import:mysql" }
func (*ImportMySQL) Description() string { return "Import exported MySQL data into the current database" }

func (*ImportMySQL) Run(ctx context.Context, c *console.Console) error {
	path := "/Users/apple/.gemini/antigravity/brain/9458b2b1-acbd-464b-b2cb-6897ac13c064/scratch/mysql_export.json"
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	var data map[string][]map[string]any
	if err := json.Unmarshal(raw, &data); err != nil {
		return err
	}

	order := []string{
		"builders", "templates", "plans", "plan_template",
		"users", "system_settings", "languages", "plugins",
		"subscriptions", "transactions", "projects", "project_files",
		"project_shares", "build_credit_usage", "referral_codes", "referrals",
		"referral_credit_transactions", "landing_sections", "landing_contents",
		"landing_items", "user_notifications", "user_consents", "audit_logs",
		"cron_logs",
	}

	// Clear in reverse dependency order
	for i := len(order) - 1; i >= 0; i-- {
		_, _ = db.Table(order[i]).Delete(ctx)
	}
	_, _ = db.Table("ai_providers").Delete(ctx)
	_, _ = db.Table("user_ai_settings").Delete(ctx)

	// Insert plain tables
	for _, table := range order {
		rows := data[table]
		for _, row := range rows {
			if err := db.Table(table).Insert(ctx, db.Values(row)); err != nil {
				return fmt.Errorf("insert %s: %w", table, err)
			}
		}
		if len(rows) > 0 {
			c.Line(fmt.Sprintf("Imported %s: %d rows", table, len(rows)))
		}
	}

	// Import ai_providers with Go encryption
	for _, row := range data["ai_providers"] {
		var creds *crypt.Encrypted[map[string]any]
		if dc, ok := row["decrypted_credentials"].(map[string]any); ok && len(dc) > 0 {
			creds = &crypt.Encrypted[map[string]any]{Value: dc}
		}
		p := models.AiProvider{
			Name:          asString(row["name"]),
			Type:          asString(row["type"]),
			Credentials:   creds,
			Config:        asStrPtr(row["config"]),
			AvailableModels: asStrPtr(row["available_models"]),
			ModelPricing:  asStrPtr(row["model_pricing"]),
			Status:        asString(row["status"]),
			IsDefault:     asBool(row["is_default"]),
			TotalRequests: asInt64(row["total_requests"]),
		}
		if err := model.Create(ctx, &p); err != nil {
			return fmt.Errorf("create ai_provider: %w", err)
		}
	}
	c.Line(fmt.Sprintf("Imported ai_providers (encrypted): %d rows", len(data["ai_providers"])))

	// Import user_ai_settings with Go encryption
	for _, row := range data["user_ai_settings"] {
		keys, _ := row["decrypted_keys"].(map[string]any)
		s := models.UserAiSettings{
			UserID:            asInt64(row["user_id"]),
			PreferredProvider: asString(row["preferred_provider"]),
			PreferredModel:    asStrPtr(row["preferred_model"]),
			OpenaiAPIKey:      encPtr(keys["openai"]),
			AnthropicAPIKey:   encPtr(keys["anthropic"]),
			GrokAPIKey:        encPtr(keys["grok"]),
			DeepseekAPIKey:    encPtr(keys["deepseek"]),
			ZhipuAPIKey:       encPtr(keys["zhipu"]),
			WolinetAPIKey:     encPtr(keys["wolinet"]),
			SoundsEnabled:     asBool(row["sounds_enabled"]),
			SoundStyle:        asString(row["sound_style"]),
			SoundVolume:       asInt64(row["sound_volume"]),
		}
		if err := model.Create(ctx, &s); err != nil {
			return fmt.Errorf("create user_ai_settings: %w", err)
		}
	}
	c.Line(fmt.Sprintf("Imported user_ai_settings (encrypted): %d rows", len(data["user_ai_settings"])))

	return nil
}

func encPtr(v any) *crypt.Encrypted[string] {
	s, ok := v.(string)
	if !ok || s == "" {
		return nil
	}
	return &crypt.Encrypted[string]{Value: s}
}

func asString(v any) string {
	s, _ := v.(string)
	return s
}

func asStrPtr(v any) *string {
	s, ok := v.(string)
	if !ok {
		return nil
	}
	return &s
}

func asBool(v any) bool {
	switch t := v.(type) {
	case bool:
		return t
	case float64:
		return t != 0
	}
	return false
}

func asInt64(v any) int64 {
	if f, ok := v.(float64); ok {
		return int64(f)
	}
	return 0
}
