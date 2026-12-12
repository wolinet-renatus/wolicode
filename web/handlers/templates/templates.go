// Author: Renatus Bernardo, Wolinet AI
package templates

import (
	"net/http"
	"os"
	"path/filepath"
	"strconv"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Index(r *web.Request) *web.Response {
	items, err := model.Query[models.Template]().OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	plans, _ := model.Query[models.Plan]().OrderBy("sort_order").Get(r)
	if plans == nil {
		plans = []models.Plan{}
	}
	planByID := map[int64]models.Plan{}
	for _, p := range plans {
		planByID[p.ID] = p
	}
	pivots, _ := model.Query[models.PlanTemplate]().Get(r)
	plansByTemplate := map[int64][]map[string]any{}
	for _, pt := range pivots {
		if p, ok := planByID[pt.PlanID]; ok {
			plansByTemplate[pt.TemplateID] = append(plansByTemplate[pt.TemplateID], map[string]any{
				"id":   p.ID,
				"name": p.Name,
			})
		}
	}
	formatted := make([]map[string]any, 0, len(items))
	for _, t := range items {
		tplPlans := plansByTemplate[t.ID]
		if tplPlans == nil {
			tplPlans = []map[string]any{}
		}
		formatted = append(formatted, map[string]any{
			"id":          t.ID,
			"slug":        t.Slug,
			"name":        t.Name,
			"description": t.Description,
			"thumbnail":   t.Thumbnail,
			"category":    t.Category,
			"version":     t.Version,
			"is_system":   t.IsSystem,
			"plans":       tplPlans,
			"created_at":  t.CreatedAt,
		})
	}
	return inertia.Render("Admin/Templates/Index", inertia.Props{
		"templates": map[string]any{
			"data":         formatted,
			"current_page": 1,
			"last_page":    1,
			"per_page":     10,
			"total":        len(formatted),
			"from":         1,
			"to":           len(formatted),
			"links":        []any{},
		},
		"plans": plans,
		"filters": map[string]any{
			"search": "",
		},
	})
}

func BuilderList(r *web.Request) *web.Response {
	items, err := model.Query[models.Template]().OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if items == nil {
		items = []models.Template{}
	}
	return web.JSON(map[string]any{"templates": items})
}

func Show(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	t, err := model.Query[models.Template]().Where("id", "=", id).First(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	return web.JSON(map[string]any{"template": t})
}

func Download(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	t, err := model.Query[models.Template]().Where("id", "=", id).First(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	zipPath := filepath.Join("storage", "app", "private", "templates", "default-template.zip")
	if t.ZipPath != nil && *t.ZipPath != "" {
		if _, err := os.Stat(*t.ZipPath); err == nil {
			zipPath = *t.ZipPath
		}
	}
	if _, err := os.Stat(zipPath); err != nil {
		return web.Abort(http.StatusNotFound)
	}
	return web.Download(zipPath, filepath.Base(zipPath))
}

func Store(r *web.Request) *web.Response {
	in, err := r.Bind[struct {
		Name        string  `json:"name"`
		Slug        *string `json:"slug"`
		Description *string `json:"description"`
		Category    *string `json:"category"`
		Version     string  `json:"version"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	if in.Version == "" {
		in.Version = "1.0.0"
	}
	t := models.Template{
		Name:        in.Name,
		Slug:        in.Slug,
		Description: in.Description,
		Category:    in.Category,
		Version:     in.Version,
	}
	if err := model.Create(r, &t); err != nil {
		return web.Fail(err)
	}
	return web.Back().With("status", "template-created")
}

func Update(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("template"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	t, err := model.Query[models.Template]().Where("id", "=", id).First(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	in, err := r.Bind[struct {
		Name        *string `json:"name"`
		Description *string `json:"description"`
		Category    *string `json:"category"`
		Version     *string `json:"version"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	if in.Name != nil {
		t.Name = *in.Name
	}
	if in.Description != nil {
		t.Description = in.Description
	}
	if in.Category != nil {
		t.Category = in.Category
	}
	if in.Version != nil {
		t.Version = *in.Version
	}
	_ = model.Save(r, &t)
	return web.Back().With("status", "template-updated")
}

func Destroy(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("template"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	if t, err := model.Query[models.Template]().Where("id", "=", id).First(r); err == nil {
		_ = model.Delete(r, &t)
	}
	return web.Back().With("status", "template-deleted")
}
