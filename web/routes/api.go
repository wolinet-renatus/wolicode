// Author: Renatus Bernardo, Wolinet AI
package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/templates"
	"app/handlers/webhooks"
	"app/services"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)
	route.Get("/lango/health", langoHealth)
	route.Post("/builder/webhook", webhooks.BuilderWebhook).Name("builder.webhook")
	route.Get("/builder/templates", templates.BuilderList).Name("builder.templates")
	route.Get("/templates", templates.BuilderList).Name("api.templates.index")
	route.Get("/templates/{id}", templates.Show).Name("api.templates.show")
	route.Get("/templates/{id}/download", templates.Download).Name("api.templates.download")
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}

func langoHealth(r *web.Request) *web.Response {
	ok, err := services.From(r).Lango.Health(r)
	if err != nil {
		return web.JSON(map[string]any{"healthy": false, "error": err.Error()})
	}
	return web.JSON(map[string]any{"healthy": ok})
}
