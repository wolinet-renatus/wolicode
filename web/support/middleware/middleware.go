// Author: Renatus Bernardo, Wolinet AI
package middleware

import (
	"context"
	"net/http"
	"strings"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type (
	localeKey              struct{}
	subdomainProjectKey    struct{}
	customDomainProjectKey struct{}
)

func LocaleFrom(ctx context.Context) string {
	if v, ok := ctx.Value(localeKey{}).(string); ok && v != "" {
		return v
	}
	return "en"
}

func SubdomainProjectFrom(ctx context.Context) *models.Project {
	p, _ := ctx.Value(subdomainProjectKey{}).(*models.Project)
	return p
}

func CustomDomainProjectFrom(ctx context.Context) *models.Project {
	p, _ := ctx.Value(customDomainProjectKey{}).(*models.Project)
	return p
}

type Installed struct{}

func (Installed) Handle(r *web.Request, next web.Next) *web.Response {
	if !models.GetSettingBool(r, "installation_completed", false) {
		return web.Redirect("/install")
	}
	return next(r)
}

type NotInstalled struct{}

func (NotInstalled) Handle(r *web.Request, next web.Next) *web.Response {
	if models.GetSettingBool(r, "installation_completed", false) {
		return web.Redirect("/")
	}
	return next(r)
}

type Admin struct{}

func (Admin) Handle(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	if user == nil || !user.IsAdmin() {
		return web.Abort(http.StatusForbidden)
	}
	return next(r)
}

type ActiveUser struct{}

func (ActiveUser) Handle(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	if user != nil && !user.IsActive() {
		return web.Abort(http.StatusForbidden)
	}
	return next(r)
}

type SetLocale struct{}

func (SetLocale) Handle(r *web.Request, next web.Next) *web.Response {
	locale := models.GetSetting(r, "default_locale", "en")
	if user := models.CurrentUser(r); user != nil && user.Locale != nil && *user.Locale != "" {
		locale = *user.Locale
	}
	return next(r.WithContext(context.WithValue(r.Context(), localeKey{}, locale)))
}

type IdentifyProjectBySubdomain struct{}

func (IdentifyProjectBySubdomain) Handle(r *web.Request, next web.Next) *web.Response {
	host := strings.Split(r.Host, ":")[0]
	parts := strings.Split(host, ".")
	if len(parts) >= 3 && parts[0] != "www" {
		if p, err := model.Query[models.Project]().Where("subdomain", "=", parts[0]).First(r); err == nil {
			return next(r.WithContext(context.WithValue(r.Context(), subdomainProjectKey{}, &p)))
		}
	}
	return next(r)
}

type IdentifyProjectByCustomDomain struct{}

func (IdentifyProjectByCustomDomain) Handle(r *web.Request, next web.Next) *web.Response {
	host := strings.Split(r.Host, ":")[0]
	if host != "" && host != "localhost" && host != "127.0.0.1" {
		if p, err := model.Query[models.Project]().
			Where("custom_domain", "=", host).
			Where("custom_domain_verified", "=", true).
			First(r); err == nil {
			return next(r.WithContext(context.WithValue(r.Context(), customDomainProjectKey{}, &p)))
		}
	}
	return next(r)
}
