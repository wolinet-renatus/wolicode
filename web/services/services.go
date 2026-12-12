// Author: Renatus Bernardo, Wolinet AI
package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/services/lango"
	"app/services/wolinex"
)

type Services struct {
	Lango   *lango.Client
	Wolinex *wolinex.Client
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		Lango:   lango.NewClient(env.String("LANGO_BASE_URL", "")),
		Wolinex: wolinex.NewClient(env.String("WOLINEX_BASE_URL", "")),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
