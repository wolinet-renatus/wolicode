// Author: Renatus Bernardo, Wolinet AI
package plugins

import (
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Index(r *web.Request) *web.Response {
	items, err := model.Query[models.Plugin]().OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Admin/Plugins", inertia.Props{
		"plugins": items,
	})
}

func Toggle(r *web.Request) *web.Response {
	p, err := model.Query[models.Plugin]().Where("slug", "=", r.PathValue("slug")).First(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	if p.Status == "active" {
		p.Status = "inactive"
	} else {
		p.Status = "active"
	}
	if err := model.Save(r, &p); err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"plugin": p})
}
