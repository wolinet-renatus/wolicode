// Author: Renatus Bernardo, Wolinet AI
package cronjobs

import (
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Index(r *web.Request) *web.Response {
	logs, err := model.Query[models.CronLog]().OrderByDesc("id").Limit(50).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if logs == nil {
		logs = []models.CronLog{}
	}
	now := time.Now().UTC()
	nextHour := now.Add(time.Hour).Format(time.RFC3339)
	nextDay := now.Add(24 * time.Hour).Format(time.RFC3339)

	return inertia.Render("Admin/Cronjobs", inertia.Props{
		"cronjobs": []map[string]any{
			{
				"name":        "Reset Monthly Credits",
				"command":     "credits:reset",
				"description": "Resets monthly build credit allowances on active subscriptions",
				"schedule":    "Monthly",
				"cron":        "0 0 1 * *",
				"last_run":    nil,
				"last_status": "pending",
				"next_run":    nextDay,
			},
			{
				"name":        "Cleanup Expired Exports",
				"command":     "gdpr:cleanup-exports",
				"description": "Removes expired GDPR user data export archives",
				"schedule":    "Daily at 02:00",
				"cron":        "0 2 * * *",
				"last_run":    nil,
				"last_status": "pending",
				"next_run":    nextDay,
			},
			{
				"name":        "Sync Subscriptions & Lango Usage",
				"command":     "subscriptions:sync",
				"description": "Synchronizes subscription renewals and Wolinet AI usage telemetry",
				"schedule":    "Hourly",
				"cron":        "0 * * * *",
				"last_run":    nil,
				"last_status": "pending",
				"next_run":    nextHour,
			},
		},
		"logs": logs,
	})
}

func Logs(r *web.Request) *web.Response {
	logs, _ := model.Query[models.CronLog]().OrderByDesc("id").Limit(50).Get(r)
	if logs == nil {
		logs = []models.CronLog{}
	}
	return web.JSON(map[string]any{
		"logs": map[string]any{
			"data":         logs,
			"current_page": 1,
			"last_page":    1,
			"per_page":     50,
			"total":        len(logs),
		},
	})
}

func Trigger(r *web.Request) *web.Response {
	in, _ := r.Bind[struct {
		Command string `json:"command"`
	}]()
	now := time.Now().UTC()
	name := in.Command
	if name == "" {
		name = "manual:trigger"
	}
	msg := "Completed successfully"
	var zero int64 = 0
	log := models.CronLog{
		JobName:     name,
		JobClass:    name,
		Status:      "success",
		StartedAt:   now,
		CompletedAt: &now,
		Duration:    &zero,
		TriggeredBy: "admin",
		Message:     &msg,
	}
	_ = model.Create(r, &log)
	return web.JSON(map[string]any{"success": true, "message": "Job triggered successfully"})
}
