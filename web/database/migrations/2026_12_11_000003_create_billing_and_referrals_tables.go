// Author: Renatus Bernardo, Wolinet AI
package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createBillingAndReferralsTables(ctx context.Context) error {
	if err := schema.Create(ctx, "subscriptions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("plan_id").Constrained().CascadeOnDelete()
		table.String("status").Default("pending")
		table.Decimal("amount", 10, 2).Default(0)
		table.String("payment_method").Nullable()
		table.String("external_subscription_id").Nullable()
		table.JSON("billing_info").Nullable()
		table.BigInteger("approved_by").Nullable()
		table.Timestamp("approved_at").Nullable()
		table.Text("admin_notes").Nullable()
		table.String("payment_proof").Nullable()
		table.Timestamp("starts_at").Nullable()
		table.Timestamp("renewal_at").Nullable()
		table.Timestamp("ends_at").Nullable()
		table.Timestamp("cancelled_at").Nullable()
		table.JSON("metadata").Nullable()
		table.Timestamps()
		table.Index("user_id")
		table.Index("status")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "transactions", func(table *schema.Blueprint) {
		table.ID()
		table.String("transaction_id").Unique()
		table.String("external_transaction_id").Nullable()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.BigInteger("subscription_id").Nullable()
		table.Decimal("amount", 10, 2)
		table.String("currency").Length(3).Default("USD")
		table.String("status")
		table.String("type")
		table.String("payment_method")
		table.Timestamp("transaction_date")
		table.JSON("metadata").Nullable()
		table.BigInteger("processed_by").Nullable()
		table.Text("notes").Nullable()
		table.Timestamps()
		table.Index("user_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "referral_codes", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("code").Length(20).Unique()
		table.String("slug").Length(50).Nullable().Unique()
		table.Boolean("is_active").Default(true)
		table.Integer("total_clicks").Default(0)
		table.Integer("total_signups").Default(0)
		table.Integer("total_conversions").Default(0)
		table.Decimal("total_earnings", 12, 2).Default(0)
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "referrals", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("referrer_id")
		table.BigInteger("referee_id")
		table.BigInteger("referral_code_id")
		table.String("status").Default("pending")
		table.IPAddress("ip_address").Nullable()
		table.String("user_agent").Nullable()
		table.Timestamp("converted_at").Nullable()
		table.Timestamp("credited_at").Nullable()
		table.BigInteger("transaction_id").Nullable()
		table.Decimal("commission_amount", 10, 2).Nullable()
		table.Timestamps()
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "referral_credit_transactions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.BigInteger("referral_id").Nullable()
		table.Decimal("amount", 10, 2)
		table.Decimal("balance_after", 10, 2)
		table.String("type")
		table.String("description").Nullable()
		table.JSON("metadata").Nullable()
		table.Timestamps()
	})
}
