// Author: Renatus Bernardo, Wolinet AI
package migrations

import (
	"context"

	"go.laravel.com/schema"
	"go.laravel.com/session"
)

func createUsersTable(ctx context.Context) error {
	err := schema.Create(ctx, "users", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("email").Unique()
		table.String("avatar").Nullable()
		table.String("role").Default("user")
		table.String("status").Default("active")
		table.String("locale").Length(10).Nullable()
		table.Timestamp("email_verified_at").Nullable()
		table.String("password")
		table.BigInteger("plan_id").Nullable()
		table.BigInteger("build_credits").Default(0)
		table.Decimal("referral_credit_balance", 10, 2).Default(0)
		table.BigInteger("referred_by_user_id").Nullable()
		table.BigInteger("referral_code_id_used").Nullable()
		table.Timestamp("credits_reset_at").Nullable()
		table.RememberToken()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "password_reset_tokens", func(table *schema.Blueprint) {
		table.String("email").Primary()
		table.String("token")
		table.Timestamp("created_at").Nullable()
	})
	if err != nil {
		return err
	}

	return session.CreateTable(ctx)
}
