// Author: Renatus Bernardo, Wolinet AI
package referrals

import (
	"crypto/rand"
	"encoding/hex"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	codes, _ := model.Query[models.ReferralCode]().Where("user_id", "=", user.ID).Get(r)
	referrals, _ := model.Query[models.Referral]().Where("referrer_id", "=", user.ID).OrderByDesc("id").Get(r)
	txs, _ := model.Query[models.ReferralCreditTransaction]().Where("user_id", "=", user.ID).OrderByDesc("id").Get(r)
	if txs == nil {
		txs = []models.ReferralCreditTransaction{}
	}

	var codeStr string
	if len(codes) > 0 {
		codeStr = codes[0].Code
	}

	return inertia.Render("Billing/Referral", inertia.Props{
		"referralEnabled": true,
		"stats": map[string]any{
			"code":              codeStr,
			"total_clicks":      0,
			"total_signups":     len(referrals),
			"total_conversions": 0,
			"total_earnings":    0,
			"credit_balance":    user.ReferralCreditBalance,
		},
		"transactions": map[string]any{
			"data":         txs,
			"current_page": 1,
			"last_page":    1,
			"per_page":     15,
			"total":        len(txs),
			"links":        []any{},
		},
	})
}

func StoreCode(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	b := make([]byte, 4)
	_, _ = rand.Read(b)
	code := strings.ToUpper(hex.EncodeToString(b))

	rc := models.ReferralCode{
		UserID:   user.ID,
		Code:     code,
		IsActive: true,
	}
	if err := model.Create(r, &rc); err != nil {
		return web.Fail(err)
	}
	return web.Back().With("status", "referral-code-created")
}
