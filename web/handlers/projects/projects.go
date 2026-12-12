// Author: Renatus Bernardo, Wolinet AI
package projects

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type StoreProjectForm struct {
	Prompt      string  `json:"prompt"`
	TemplateID  *int64  `json:"template_id"`
	ThemePreset *string `json:"theme_preset"`
}

func (f *StoreProjectForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Prompt, rule.Required, rule.Max(50000)),
	)
}

type UpdateProjectForm struct {
	Name               *string `json:"name"`
	Description        *string `json:"description"`
	IsPublic           *bool   `json:"is_public"`
	IsStarred          *bool   `json:"is_starred"`
	CustomInstructions *string `json:"custom_instructions"`
}

func (f *UpdateProjectForm) Rules() validation.Rules {
	return validation.For(f)
}

func Create(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	templates, _ := model.Query[models.Template]().OrderBy("id").Get(r)
	if templates == nil {
		templates = []models.Template{}
	}
	return inertia.Render("Create", inertia.Props{
		"user":               user,
		"templates":          templates,
		"isPusherConfigured": true,
		"canCreateProject":   true,
		"greeting":           "What would you like to build today?",
		"suggestions": []string{
			"Build a Wolinet AI product showcase",
			"Create a modern SaaS analytics dashboard",
			"Design a developer portfolio website",
			"Make an e-commerce storefront",
		},
		"typingPrompts": []string{
			"Build a dark-mode AI platform landing page...",
			"Create a real-time project management app...",
		},
	})
}

type projectFiltersQuery struct {
	Tab        string `query:"tab"`
	Search     string `query:"search"`
	Sort       string `query:"sort"`
	Visibility string `query:"visibility"`
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	q, _ := r.Query[projectFiltersQuery]()
	tab := q.Tab
	if tab == "" {
		tab = "all"
	}
	sortBy := q.Sort
	if sortBy == "" {
		sortBy = "last-edited"
	}

	builder := model.Query[models.Project]().Where("user_id", "=", user.ID)
	if tab == "trash" {
		builder = builder.WhereNotNull("deleted_at")
	} else {
		builder = builder.WhereNull("deleted_at")
		if tab == "favorites" {
			builder = builder.Where("is_starred", "=", true)
		}
	}
	if q.Search != "" {
		builder = builder.Where("name", "LIKE", "%"+q.Search+"%")
	}
	if q.Visibility == "public" {
		builder = builder.Where("is_public", "=", true)
	} else if q.Visibility == "private" {
		builder = builder.Where("is_public", "=", false)
	}

	switch sortBy {
	case "name":
		builder = builder.OrderBy("name")
	case "created":
		builder = builder.OrderByDesc("created_at")
	default:
		builder = builder.OrderByDesc("updated_at")
	}

	projects, err := builder.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if projects == nil {
		projects = []models.Project{}
	}

	allCount, _ := model.Query[models.Project]().Where("user_id", "=", user.ID).WhereNull("deleted_at").Count(r)
	favCount, _ := model.Query[models.Project]().Where("user_id", "=", user.ID).WhereNull("deleted_at").Where("is_starred", "=", true).Count(r)
	trashCount, _ := model.Query[models.Project]().Where("user_id", "=", user.ID).WhereNotNull("deleted_at").Count(r)

	return inertia.Render("Projects/Index", inertia.Props{
		"projects": map[string]any{
			"data":         projects,
			"current_page": 1,
			"last_page":    1,
			"per_page":     12,
			"total":        len(projects),
			"from":         1,
			"to":           len(projects),
			"links":        []any{},
		},
		"counts": map[string]any{
			"all":       allCount,
			"favorites": favCount,
			"trash":     trashCount,
		},
		"activeTab": tab,
		"filters": map[string]any{
			"search":     q.Search,
			"sort":       sortBy,
			"visibility": q.Visibility,
		},
		"baseDomain": models.GetSetting(r, "domain_base_domain", "example.com"),
	})
}

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	input, err := r.Validate[StoreProjectForm]()
	if err != nil {
		return web.Fail(err)
	}

	name := strings.TrimSpace(input.Prompt)
	if len(name) > 50 {
		name = name[:50] + "..."
	}

	id := uuid.NewString()
	promptCopy := input.Prompt
	status := "building"
	p := models.Project{
		ID:                  id,
		UserID:              user.ID,
		TemplateID:          input.TemplateID,
		ThemePreset:         input.ThemePreset,
		Name:                name,
		InitialPrompt:       &promptCopy,
		PublishedVisibility: "public",
		UsesSystemFirebase:  true,
		BuildStatus:         &status,
	}
	if err := model.Create(r, &p); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/project/" + p.ID)
}

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	p, err := model.Query[models.Project]().
		Where("id", "=", r.PathValue("project")).
		Where("user_id", "=", user.ID).
		WhereNull("deleted_at").
		First(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	files, _ := model.Query[models.ProjectFile]().Where("project_id", "=", p.ID).Get(r)
	if files == nil {
		files = []models.ProjectFile{}
	}
	driver := models.GetSetting(r, "broadcast_driver", "reverb")
	var pusherConfig map[string]any
	if driver == "reverb" {
		pusherConfig = map[string]any{
			"provider": "reverb",
			"key":      models.GetSetting(r, "reverb_key", "webby-reverb-key"),
			"host":     models.GetSetting(r, "reverb_host", "127.0.0.1"),
			"port":     models.GetSetting(r, "reverb_port", "8002"),
			"scheme":   models.GetSetting(r, "reverb_scheme", "http"),
		}
	} else {
		pusherConfig = map[string]any{
			"provider": "pusher",
			"key":      models.GetSetting(r, "pusher_key", ""),
			"cluster":  models.GetSetting(r, "pusher_cluster", "mt1"),
		}
	}

	unlimited := user.HasUnlimitedCredits(r)
	var monthlyLimit int64 = 10000
	if plan, err := user.CurrentPlan(r); err == nil && plan != nil {
		monthlyLimit = plan.MonthlyBuildCredits
	}
	var usingOwnKey bool
	if aiSettings, err := model.Query[models.UserAiSettings]().Where("user_id", "=", user.ID).First(r); err == nil {
		usingOwnKey = aiSettings.PreferredProvider != "" && aiSettings.PreferredProvider != "system" && aiSettings.HasAPIKeyFor(aiSettings.PreferredProvider)
	}

	var history []any
	if p.ConversationHistory != nil && *p.ConversationHistory != "" {
		_ = json.Unmarshal([]byte(*p.ConversationHistory), &history)
	}
	if history == nil {
		history = []any{}
	}

	var previewURL any
	if _, err := os.Stat(filepath.Join("..", "builder", "storage", "workspaces", p.ID, "dist", "index.html")); err == nil {
		previewURL = "/preview/" + p.ID
	}

	projectData := map[string]any{
		"id":                       p.ID,
		"name":                     p.Name,
		"initial_prompt":           p.InitialPrompt,
		"has_history":              len(history) > 0,
		"conversation_history":     history,
		"preview_url":              previewURL,
		"has_active_session":       p.BuildSessionID != nil && *p.BuildSessionID != "",
		"build_session_id":         p.BuildSessionID,
		"build_status":             p.BuildStatus,
		"can_reconnect":            false,
		"build_started_at":         p.BuildStartedAt,
		"subdomain":                p.Subdomain,
		"published_title":          p.PublishedTitle,
		"published_description":    p.PublishedDescription,
		"published_visibility":     p.PublishedVisibility,
		"published_at":             p.PublishedAt,
		"custom_instructions":      p.CustomInstructions,
		"theme_preset":             p.ThemePreset,
		"share_image":              p.ShareImage,
		"api_token":                p.APIToken,
		"custom_domain":            p.CustomDomain,
		"custom_domain_verified":   p.CustomDomainVerified,
		"custom_domain_ssl_status": p.CustomDomainSSLStatus,
	}

	subSuggest := p.ID
	if len(subSuggest) > 8 {
		subSuggest = subSuggest[:8]
	}

	firebaseEnabled := user.IsAdmin()
	if !firebaseEnabled {
		if plan, err := user.CurrentPlan(r); err == nil && plan != nil {
			firebaseEnabled = plan.EnableFirebase
		}
	}

	return inertia.Render("Chat", inertia.Props{
		"project":      projectData,
		"user":         user,
		"pusherConfig": pusherConfig,
		"soundSettings": map[string]any{
			"enabled": false,
			"style":   "minimal",
			"volume":  50,
		},
		"baseDomain":              models.GetSetting(r, "domain_base_domain", "example.com"),
		"canUseSubdomains":        true,
		"canCreateMoreSubdomains": true,
		"canUsePrivateVisibility": true,
		"suggestedSubdomain":      strings.ToLower(strings.ReplaceAll(subSuggest, "-", "")),
		"subdomainUsage": map[string]any{
			"used":      0,
			"limit":     nil,
			"unlimited": true,
			"remaining": 999,
		},
		"subdomainsGloballyEnabled":    true,
		"customDomainsGloballyEnabled": true,
		"projectFiles":                 files,
		"storage": map[string]any{
			"enabled":       true,
			"usedBytes":     p.StorageUsedBytes,
			"limitMb":       nil,
			"unlimited":     true,
			"maxFileSizeMb": 50,
			"allowedTypes":  nil,
		},
		"firebase": map[string]any{
			"enabled":            firebaseEnabled,
			"canUseOwnConfig":    true,
			"usesSystemFirebase": p.UsesSystemFirebase,
			"customConfig":       nil,
			"systemConfigured":   false,
			"collectionPrefix":   "projects/" + p.ID,
			"adminSdkConfigured": false,
			"adminSdkStatus": map[string]any{
				"configured":   false,
				"is_system":    false,
				"project_id":   nil,
				"client_email": nil,
			},
		},
		"customDomain": map[string]any{
			"enabled": true,
		},
		"buildCredits": map[string]any{
			"remaining":    user.BuildCredits,
			"monthlyLimit": monthlyLimit,
			"isUnlimited":  unlimited,
			"usingOwnKey":  usingOwnKey,
		},
	})
}

func Update(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	p, err := model.Query[models.Project]().
		Where("id", "=", r.PathValue("project")).
		Where("user_id", "=", user.ID).
		First(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	input, err := r.Validate[UpdateProjectForm]()
	if err != nil {
		return web.Fail(err)
	}
	if input.Name != nil {
		p.Name = *input.Name
	}
	if input.Description != nil {
		p.Description = input.Description
	}
	if input.IsPublic != nil {
		p.IsPublic = *input.IsPublic
	}
	if input.IsStarred != nil {
		p.IsStarred = *input.IsStarred
	}
	if input.CustomInstructions != nil {
		p.CustomInstructions = input.CustomInstructions
	}
	if err := model.Save(r, &p); err != nil {
		return web.Fail(err)
	}
	return web.Back().With("status", "project-updated")
}

func Destroy(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	p, err := model.Query[models.Project]().
		Where("id", "=", r.PathValue("project")).
		Where("user_id", "=", user.ID).
		First(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	if err := model.Delete(r, &p); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/projects")
}

func Suggestions(r *web.Request) *web.Response {
	return web.JSON(map[string]any{
		"suggestions": []string{
			"Add a dark-mode pricing section",
			"Improve mobile navigation and responsiveness",
			"Add interactive API playground tabs",
		},
	})
}

type UpdateThemeForm struct {
	ThemePreset string `json:"theme_preset"`
}

func (f *UpdateThemeForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.ThemePreset, rule.Required))
}

func UpdateTheme(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	p, err := model.Query[models.Project]().
		Where("id", "=", r.PathValue("project")).
		Where("user_id", "=", user.ID).
		First(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	input, err := r.Validate[UpdateThemeForm]()
	if err != nil {
		return web.Fail(err)
	}
	p.ThemePreset = &input.ThemePreset
	if err := model.Save(r, &p); err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"theme_preset": input.ThemePreset})
}

func Settings(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	p, err := model.Query[models.Project]().
		Where("id", "=", r.PathValue("project")).
		Where("user_id", "=", user.ID).
		First(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	return inertia.Render("Project/Settings", inertia.Props{
		"project": p,
		"user":    user,
	})
}

func CreateAiContent(r *web.Request) *web.Response {
	return web.JSON(map[string]any{
		"greeting": "What would you like to build today?",
		"suggestions": []string{
			"Build a Wolinet AI product showcase",
			"Create a modern SaaS analytics dashboard",
			"Design a developer portfolio website",
			"Make an e-commerce storefront",
		},
		"typingPrompts": []string{
			"Build a dark-mode AI platform landing page...",
			"Create a real-time project management app...",
		},
	})
}

func ToggleStar(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	p, err := model.Query[models.Project]().
		Where("id", "=", r.PathValue("project")).
		Where("user_id", "=", user.ID).
		First(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	p.IsStarred = !p.IsStarred
	_ = model.Save(r, &p)
	return web.Back()
}

func Duplicate(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	p, err := model.Query[models.Project]().
		Where("id", "=", r.PathValue("project")).
		Where("user_id", "=", user.ID).
		First(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	copyProj := p
	copyProj.ID = uuid.NewString()
	copyProj.Name = p.Name + " (Copy)"
	copyProj.Subdomain = nil
	copyProj.CustomDomain = nil
	copyProj.APIToken = nil
	if err := model.Create(r, &copyProj); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/projects")
}

func Restore(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	p, err := model.Query[models.Project]().
		Where("id", "=", r.PathValue("project")).
		Where("user_id", "=", user.ID).
		First(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	p.DeletedAt = nil
	_ = model.Save(r, &p)
	return web.Back()
}

func PreviewExists(r *web.Request) *web.Response {
	return web.JSON(map[string]any{"exists": false})
}
