// Author: Renatus Bernardo, Wolinet AI
package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createLandingAndComplianceTables(ctx context.Context) error {
	if err := schema.Create(ctx, "landing_sections", func(table *schema.Blueprint) {
		table.ID()
		table.String("type").Length(50)
		table.Integer("sort_order").Default(0)
		table.Boolean("is_enabled").Default(true)
		table.JSON("settings").Nullable()
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "landing_contents", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("section_id")
		table.Foreign("section_id").References("landing_sections", "id").CascadeOnDelete()
		table.String("locale").Length(10)
		table.String("field").Length(100)
		table.Text("value").Nullable()
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "landing_items", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("section_id")
		table.Foreign("section_id").References("landing_sections", "id").CascadeOnDelete()
		table.String("locale").Length(10)
		table.UUID("item_key")
		table.Integer("sort_order").Default(0)
		table.Boolean("is_enabled").Default(true)
		table.JSON("data")
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "user_notifications", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("type")
		table.String("title")
		table.Text("message")
		table.JSON("data").Nullable()
		table.String("action_url").Nullable()
		table.Timestamp("read_at").Nullable()
		table.Timestamps()
		table.Index("user_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "user_consents", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("consent_type")
		table.Boolean("consented").Default(false)
		table.String("version").Nullable()
		table.IPAddress("ip_address").Nullable()
		table.Text("user_agent").Nullable()
		table.Timestamp("consented_at").Nullable()
		table.Timestamp("withdrawn_at").Nullable()
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "audit_logs", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("user_id").Nullable()
		table.BigInteger("actor_id").Nullable()
		table.String("action")
		table.String("entity_type").Nullable()
		table.BigInteger("entity_id").Nullable()
		table.JSON("old_values").Nullable()
		table.JSON("new_values").Nullable()
		table.JSON("metadata").Nullable()
		table.IPAddress("ip_address").Nullable()
		table.Text("user_agent").Nullable()
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "data_export_requests", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("status").Default("pending")
		table.String("file_path").Nullable()
		table.BigInteger("file_size").Nullable()
		table.String("download_token").Length(64).Nullable().Unique()
		table.Timestamp("expires_at").Nullable()
		table.Timestamp("completed_at").Nullable()
		table.Text("error_message").Nullable()
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "account_deletion_requests", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("status").Default("pending")
		table.String("confirmation_token").Length(64)
		table.String("cancellation_token").Length(64)
		table.Timestamp("scheduled_at")
		table.Timestamp("confirmed_at").Nullable()
		table.Timestamp("cancelled_at").Nullable()
		table.Timestamp("completed_at").Nullable()
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "cron_logs", func(table *schema.Blueprint) {
		table.ID()
		table.String("job_name")
		table.String("job_class")
		table.String("status")
		table.Timestamp("started_at")
		table.Timestamp("completed_at").Nullable()
		table.Integer("duration").Nullable()
		table.String("triggered_by").Length(50).Default("scheduler")
		table.Text("message").Nullable()
		table.Text("exception").Nullable()
		table.Timestamps()
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "sentry_pending_reports", func(table *schema.Blueprint) {
		table.ID()
		table.JSON("payload")
		table.Integer("attempts").Default(0)
		table.Timestamps()
	})
}
