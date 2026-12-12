// Author: Renatus Bernardo, Wolinet AI
package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCorePlatformTables(ctx context.Context) error {
	if err := schema.Create(ctx, "ai_providers", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("type").Length(50)
		table.Text("credentials").Nullable()
		table.JSON("config").Nullable()
		table.JSON("available_models").Nullable()
		table.JSON("model_pricing").Nullable()
		table.String("status").Default("active")
		table.Boolean("is_default").Default(false)
		table.Timestamp("last_used_at").Nullable()
		table.Integer("total_requests").Default(0)
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "builders", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("url")
		table.Integer("port")
		table.String("server_key")
		table.String("status").Default("active")
		table.Integer("max_iterations").Default(100)
		table.Timestamp("last_triggered_at").Nullable()
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "templates", func(table *schema.Blueprint) {
		table.ID()
		table.String("slug").Nullable().Unique()
		table.String("name")
		table.Text("description").Nullable()
		table.String("thumbnail").Nullable()
		table.String("zip_path").Nullable()
		table.JSON("metadata").Nullable()
		table.String("category").Nullable()
		table.JSON("keywords").Nullable()
		table.String("version").Default("1.0.0")
		table.Boolean("is_system").Default(false)
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "plans", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("slug").Unique()
		table.Text("description").Nullable()
		table.Decimal("price", 10, 2).Default(0)
		table.String("billing_period").Default("monthly")
		table.JSON("features").Nullable()
		table.Boolean("is_active").Default(true)
		table.Boolean("is_popular").Default(false)
		table.Integer("sort_order").Default(0)
		table.BigInteger("ai_provider_id").Nullable()
		table.JSON("fallback_ai_provider_ids").Nullable()
		table.BigInteger("builder_id").Nullable()
		table.BigInteger("monthly_build_credits").Default(0)
		table.Boolean("allow_user_ai_api_key").Default(false)
		table.Integer("max_projects").Nullable()
		table.Boolean("enable_subdomains").Default(false)
		table.Integer("max_subdomains_per_user").Nullable()
		table.Boolean("allow_private_visibility").Default(false)
		table.Boolean("enable_custom_domains").Default(false)
		table.Integer("max_custom_domains_per_user").Nullable()
		table.Boolean("enable_firebase").Default(false)
		table.Boolean("allow_user_firebase_config").Default(false)
		table.Boolean("enable_file_storage").Default(false)
		table.BigInteger("max_storage_mb").Nullable()
		table.Integer("max_file_size_mb").Default(10)
		table.JSON("allowed_file_types").Nullable()
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "plan_template", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("plan_id").Constrained().CascadeOnDelete()
		table.ForeignID("template_id").Constrained().CascadeOnDelete()
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "system_settings", func(table *schema.Blueprint) {
		table.ID()
		table.String("key").Unique()
		table.Text("value").Nullable()
		table.String("type").Default("string")
		table.String("group").Default("general")
		table.Timestamps()
		table.Index("group")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "languages", func(table *schema.Blueprint) {
		table.ID()
		table.String("code").Length(10).Unique()
		table.String("country_code").Length(2).Nullable()
		table.String("name")
		table.String("native_name")
		table.Boolean("is_rtl").Default(false)
		table.Boolean("is_active").Default(true)
		table.Boolean("is_default").Default(false)
		table.Integer("sort_order").Default(0)
		table.Timestamps()
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "plugins", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("slug").Unique()
		table.String("type")
		table.String("class")
		table.String("version")
		table.String("status").Default("inactive")
		table.Text("config").Nullable()
		table.JSON("metadata").Nullable()
		table.JSON("migrations").Nullable()
		table.Timestamp("installed_at")
		table.Timestamps()
	})
}
