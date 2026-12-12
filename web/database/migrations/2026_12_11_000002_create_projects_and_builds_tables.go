// Author: Renatus Bernardo, Wolinet AI
package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createProjectsAndBuildsTables(ctx context.Context) error {
	if err := schema.Create(ctx, "projects", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.BigInteger("template_id").Nullable()
		table.String("name")
		table.Text("description").Nullable()
		table.Text("initial_prompt").Nullable()
		table.String("thumbnail").Nullable()
		table.Boolean("is_public").Default(false)
		table.Boolean("is_starred").Default(false)
		table.String("subdomain").Length(63).Nullable().Unique()
		table.String("custom_domain").Nullable().Unique()
		table.Boolean("custom_domain_verified").Default(false)
		table.String("custom_domain_ssl_status").Length(20).Nullable()
		table.Timestamp("custom_domain_verified_at").Nullable()
		table.String("published_title").Nullable()
		table.String("published_description").Length(150).Nullable()
		table.String("published_visibility").Length(10).Default("public")
		table.String("share_image").Nullable()
		table.Timestamp("published_at").Nullable()
		table.String("custom_instructions").Length(500).Nullable()
		table.String("theme_preset").Length(50).Nullable()
		table.String("api_token").Length(64).Nullable().Unique()
		table.Text("firebase_config").Nullable()
		table.Boolean("uses_system_firebase").Default(true)
		table.Text("firebase_admin_service_account").Nullable()
		table.BigInteger("storage_used_bytes").Default(0)
		table.Timestamp("last_viewed_at").Nullable()
		table.BigInteger("builder_id").Nullable()
		table.String("build_session_id").Nullable()
		table.String("build_status").Nullable()
		table.String("build_path").Nullable()
		table.Timestamp("build_started_at").Nullable()
		table.Timestamp("build_completed_at").Nullable()
		table.JSON("conversation_history").Nullable()
		table.JSON("compacted_history").Nullable()
		table.Integer("estimated_tokens").Default(0)
		table.SoftDeletes()
		table.Timestamps()
		table.Index("user_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "project_files", func(table *schema.Blueprint) {
		table.ID()
		table.UUID("project_id")
		table.String("filename")
		table.String("original_filename")
		table.String("path")
		table.String("mime_type")
		table.BigInteger("size")
		table.String("source").Default("upload")
		table.String("checksum").Nullable()
		table.Timestamps()
		table.Index("project_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "project_shares", func(table *schema.Blueprint) {
		table.ID()
		table.UUID("project_id")
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("permission").Default("view")
		table.Timestamps()
		table.Unique("project_id", "user_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "build_credit_usage", func(table *schema.Blueprint) {
		table.ID()
		table.String("builder_event_id").Length(64).Nullable().Unique()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.UUID("project_id").Nullable()
		table.BigInteger("ai_provider_id").Nullable()
		table.String("model")
		table.Integer("prompt_tokens").Default(0)
		table.Integer("completion_tokens").Default(0)
		table.Integer("total_tokens").Default(0)
		table.Decimal("estimated_cost", 10, 6).Default(0)
		table.String("action").Nullable()
		table.Boolean("used_own_api_key").Default(false)
		table.Timestamps()
		table.Index("user_id")
		table.Index("project_id")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "user_ai_settings", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Unique().Constrained().CascadeOnDelete()
		table.String("preferred_provider").Default("system")
		table.String("preferred_model").Nullable()
		table.Text("openai_api_key").Nullable()
		table.Text("anthropic_api_key").Nullable()
		table.Text("grok_api_key").Nullable()
		table.Text("deepseek_api_key").Nullable()
		table.Text("zhipu_api_key").Nullable()
		table.Text("wolinet_api_key").Nullable()
		table.Boolean("sounds_enabled").Default(false)
		table.String("sound_style").Default("minimal")
		table.Integer("sound_volume").Default(50)
		table.Timestamps()
	})
}
