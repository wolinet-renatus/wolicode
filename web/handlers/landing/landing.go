// Author: Renatus Bernardo, Wolinet AI
package landing

import (
	"encoding/json"
	"net/http"
	"strconv"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func formatSection(r *web.Request, sec models.LandingSection, locale string) map[string]any {
	var settings map[string]any
	if sec.Settings != nil && *sec.Settings != "" {
		_ = json.Unmarshal([]byte(*sec.Settings), &settings)
	}
	if settings == nil {
		settings = map[string]any{}
	}

	contents, _ := model.Query[models.LandingContent]().
		Where("section_id", "=", sec.ID).
		Where("locale", "=", locale).
		Get(r)
	if len(contents) == 0 && locale != "en" {
		contents, _ = model.Query[models.LandingContent]().
			Where("section_id", "=", sec.ID).
			Where("locale", "=", "en").
			Get(r)
	}
	contentMap := map[string]any{}
	for _, c := range contents {
		if c.Value != nil {
			contentMap[c.Field] = *c.Value
		}
	}

	rawItems, _ := model.Query[models.LandingItem]().
		Where("section_id", "=", sec.ID).
		Where("locale", "=", locale).
		Where("is_enabled", "=", true).
		OrderBy("sort_order").
		Get(r)
	if len(rawItems) == 0 && locale != "en" {
		rawItems, _ = model.Query[models.LandingItem]().
			Where("section_id", "=", sec.ID).
			Where("locale", "=", "en").
			Where("is_enabled", "=", true).
			OrderBy("sort_order").
			Get(r)
	}
	items := make([]map[string]any, 0, len(rawItems))
	for _, it := range rawItems {
		var m map[string]any
		if json.Unmarshal([]byte(it.Data), &m) == nil {
			items = append(items, m)
		}
	}

	return map[string]any{
		"id":         sec.ID,
		"type":       sec.Type,
		"is_enabled": sec.IsEnabled,
		"sort_order": sec.SortOrder,
		"settings":   settings,
		"content":    contentMap,
		"items":      items,
	}
}

func formatPlansForLanding(r *web.Request) []map[string]any {
	plans, _ := model.Query[models.Plan]().Where("is_active", "=", true).OrderBy("sort_order").Get(r)
	out := make([]map[string]any, 0, len(plans))
	for _, p := range plans {
		var features []any
		if p.Features != nil && *p.Features != "" {
			_ = json.Unmarshal([]byte(*p.Features), &features)
		}
		if features == nil {
			features = []any{}
		}
		out = append(out, map[string]any{
			"id":                    p.ID,
			"name":                  p.Name,
			"slug":                  p.Slug,
			"description":           p.Description,
			"price":                 p.Price,
			"billing_period":        p.BillingPeriod,
			"monthly_build_credits": p.MonthlyBuildCredits,
			"max_projects":          p.MaxProjects,
			"enable_firebase":       p.EnableFirebase,
			"enable_file_storage":   p.EnableFileStorage,
			"max_storage_mb":        p.MaxStorageMB,
			"features":              features,
			"is_popular":            p.IsPopular,
			"allow_user_ai_api_key": p.AllowUserAiApiKey,
		})
	}
	return out
}

func ShowPublic(r *web.Request) *web.Response {
	locale := models.GetSetting(r, "default_locale", "en")
	if u := models.CurrentUser(r); u != nil && u.Locale != nil && *u.Locale != "" {
		locale = *u.Locale
	}

	dbSections, _ := model.Query[models.LandingSection]().
		Where("is_enabled", "=", true).
		OrderBy("sort_order").
		Get(r)
	sections := make([]map[string]any, 0, len(dbSections))
	for _, s := range dbSections {
		sections = append(sections, formatSection(r, s, locale))
	}

	usersCount, _ := model.Query[models.User]().Count(r)
	projectsCount, _ := model.Query[models.Project]().Count(r)

	return inertia.Render("Landing", inertia.Props{
		"canLogin":           true,
		"canRegister":        models.GetSettingBool(r, "enable_registration", true),
		"isPusherConfigured": true,
		"canCreateProject":   true,
		"cannotCreateReason": nil,
		"hasUpgradablePlans": false,
		"isPreview":          false,
		"headline":           "What will you build today?",
		"subtitle":           "Create stunning websites by chatting with AI.",
		"suggestions": []string{
			"Build a task management app",
			"Create a portfolio website",
			"Design a landing page",
			"Make an e-commerce store",
		},
		"typingPrompts": []string{
			"Build me a modern portfolio website with dark mode...",
			"Create a task management app with drag and drop...",
			"Design a landing page for my SaaS startup...",
			"Make an e-commerce store with cart functionality...",
		},
		"plans":    formatPlansForLanding(r),
		"sections": sections,
		"statistics": map[string]any{
			"users":    usersCount,
			"projects": projectsCount,
		},
	})
}

func Preview(r *web.Request) *web.Response {
	locale := models.GetSetting(r, "default_locale", "en")
	dbSections, _ := model.Query[models.LandingSection]().OrderBy("sort_order").Get(r)
	sections := make([]map[string]any, 0, len(dbSections))
	for _, s := range dbSections {
		sections = append(sections, formatSection(r, s, locale))
	}
	return inertia.Render("Landing", inertia.Props{
		"canLogin":           true,
		"canRegister":        true,
		"isPusherConfigured": true,
		"isPreview":          true,
		"plans":              formatPlansForLanding(r),
		"sections":           sections,
		"statistics":         map[string]any{"users": 0, "projects": 0},
	})
}

func formatSectionForBuilder(r *web.Request, sec models.LandingSection) map[string]any {
	var settings map[string]any
	if sec.Settings != nil && *sec.Settings != "" {
		_ = json.Unmarshal([]byte(*sec.Settings), &settings)
	}
	if settings == nil {
		settings = map[string]any{}
	}

	contents, _ := model.Query[models.LandingContent]().Where("section_id", "=", sec.ID).Get(r)
	contentByLocale := map[string]map[string]any{}
	for _, c := range contents {
		if contentByLocale[c.Locale] == nil {
			contentByLocale[c.Locale] = map[string]any{}
		}
		if c.Value != nil {
			var parsed any
			if json.Unmarshal([]byte(*c.Value), &parsed) == nil {
				contentByLocale[c.Locale][c.Field] = parsed
			} else {
				contentByLocale[c.Locale][c.Field] = *c.Value
			}
		}
	}

	dbItems, _ := model.Query[models.LandingItem]().Where("section_id", "=", sec.ID).OrderBy("sort_order").Get(r)
	itemsByLocale := map[string][]map[string]any{}
	for _, it := range dbItems {
		var data map[string]any
		_ = json.Unmarshal([]byte(it.Data), &data)
		if data == nil {
			data = map[string]any{}
		}
		itemsByLocale[it.Locale] = append(itemsByLocale[it.Locale], map[string]any{
			"id":         it.ID,
			"key":        it.ItemKey,
			"sort_order": it.SortOrder,
			"is_enabled": it.IsEnabled,
			"data":       data,
		})
	}

	return map[string]any{
		"id":         sec.ID,
		"type":       sec.Type,
		"is_enabled": sec.IsEnabled,
		"sort_order": sec.SortOrder,
		"settings":   settings,
		"content":    contentByLocale,
		"items":      itemsByLocale,
	}
}

func landingSectionTypes() map[string]map[string]any {
	return map[string]map[string]any{
		"hero":             {"name": "Hero Section", "icon": "Sparkles", "description": "Main hero headline, subtitle, and prompt input", "has_items": false, "content_fields": []string{"headlines", "subtitles", "cta_text"}},
		"social_proof":     {"name": "Social Proof", "icon": "Users", "description": "Key platform metrics and user statistics", "has_items": false, "content_fields": []string{"title", "subtitle"}},
		"features":         {"name": "Features", "icon": "LayoutGrid", "description": "Bento grid showcasing core platform capabilities", "has_items": true, "item_type": "feature", "content_fields": []string{"title", "subtitle"}},
		"product_showcase": {"name": "Product Showcase", "icon": "Image", "description": "Interactive product screenshots or video demo", "has_items": true, "item_type": "showcase_tab", "content_fields": []string{"title", "subtitle"}},
		"use_cases":        {"name": "Use Cases", "icon": "Target", "description": "Who benefits from building with the platform", "has_items": true, "item_type": "persona", "content_fields": []string{"title", "subtitle"}},
		"pricing":          {"name": "Pricing", "icon": "CreditCard", "description": "Subscription plans and pricing comparison", "has_items": false, "content_fields": []string{"title", "subtitle"}},
		"categories":       {"name": "Categories", "icon": "Grid3X3", "description": "Template and website category showcase", "has_items": true, "item_type": "category", "content_fields": []string{"title", "subtitle"}},
		"trusted_by":       {"name": "Trusted By", "icon": "Building2", "description": "Customer and partner logo strip", "has_items": true, "item_type": "logo", "content_fields": []string{"title"}},
		"testimonials":     {"name": "Testimonials", "icon": "MessageSquare", "description": "Customer quotes and ratings", "has_items": true, "item_type": "testimonial", "content_fields": []string{"title", "subtitle"}},
		"faq":              {"name": "FAQ", "icon": "HelpCircle", "description": "Frequently asked questions accordion", "has_items": true, "item_type": "faq", "content_fields": []string{"title", "subtitle"}},
		"cta":              {"name": "Call to Action", "icon": "Megaphone", "description": "Final conversion banner", "has_items": false, "content_fields": []string{"title", "subtitle", "button_text"}},
	}
}

func Index(r *web.Request) *web.Response {
	dbSections, err := model.Query[models.LandingSection]().OrderBy("sort_order").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	locale := models.GetSetting(r, "default_locale", "en")
	sections := make([]map[string]any, 0, len(dbSections))
	for _, s := range dbSections {
		sections = append(sections, formatSectionForBuilder(r, s))
	}
	langs, _ := model.Query[models.Language]().Where("is_active", "=", true).OrderBy("sort_order").Get(r)
	if langs == nil {
		langs = []models.Language{}
	}
	return inertia.Render("Admin/LandingBuilder/Index", inertia.Props{
		"sections":        sections,
		"sectionTypes":    landingSectionTypes(),
		"languages":       langs,
		"defaultLanguage": locale,
	})
}

func ToggleSection(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("section"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	sec, err := model.Query[models.LandingSection]().Where("id", "=", id).First(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	sec.IsEnabled = !sec.IsEnabled
	if err := model.Save(r, &sec); err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"section": sec})
}

func UpdateSection(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("section"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	sec, err := model.Query[models.LandingSection]().Where("id", "=", id).First(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	if body, err := r.Bind[struct {
		IsEnabled *bool          `json:"is_enabled"`
		Settings  map[string]any `json:"settings"`
	}](); err == nil {
		if body.IsEnabled != nil {
			sec.IsEnabled = *body.IsEnabled
		}
		if body.Settings != nil {
			b, _ := json.Marshal(body.Settings)
			s := string(b)
			sec.Settings = &s
		}
		_ = model.Save(r, &sec)
	}
	return web.Back()
}

func Reorder(r *web.Request) *web.Response {
	if body, err := r.Bind[struct {
		Order []int64 `json:"order"`
	}](); err == nil {
		for idx, id := range body.Order {
			if sec, err := model.Query[models.LandingSection]().Where("id", "=", id).First(r); err == nil {
				sec.SortOrder = int64(idx + 1)
				_ = model.Save(r, &sec)
			}
		}
	}
	return web.Back()
}

func UpdateContent(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("section"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	if body, err := r.Bind[struct {
		Locale string            `json:"locale"`
		Fields map[string]string `json:"fields"`
	}](); err == nil {
		loc := body.Locale
		if loc == "" {
			loc = "en"
		}
		for field, val := range body.Fields {
			v := val
			existing, findErr := model.Query[models.LandingContent]().
				Where("section_id", "=", id).
				Where("locale", "=", loc).
				Where("field", "=", field).
				First(r)
			if findErr == nil {
				existing.Value = &v
				_ = model.Save(r, &existing)
			} else {
				_ = model.Create(r, &models.LandingContent{
					SectionID: id,
					Locale:    loc,
					Field:     field,
					Value:     &v,
				})
			}
		}
	}
	return web.Back()
}

func UpdateItems(r *web.Request) *web.Response {
	return web.Back()
}
