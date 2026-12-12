// Author: Renatus Bernardo, Wolinet AI
package plans

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Index(r *web.Request) *web.Response {
	plans, err := model.Query[models.Plan]().Where("is_active", "=", true).OrderBy("sort_order").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if plans == nil {
		plans = []models.Plan{}
	}
	var currentPlanID any
	var referralBalance float64
	if u := models.CurrentUser(r); u != nil {
		currentPlanID = u.PlanID
		referralBalance = u.ReferralCreditBalance
	}
	return inertia.Render("Billing/Plans", inertia.Props{
		"plans":                 plans,
		"paymentGateways":       []any{},
		"currentPlanId":         currentPlanID,
		"referralCreditBalance": referralBalance,
	})
}
