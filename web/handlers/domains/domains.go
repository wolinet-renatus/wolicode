// Author: Renatus Bernardo, Wolinet AI
package domains

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type SubdomainForm struct {
	Subdomain string `json:"subdomain"`
}

func (f *SubdomainForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Subdomain, rule.Required, rule.Min(3), rule.Max(63)),
	)
}

type CustomDomainForm struct {
	Domain string `json:"custom_domain"`
}

func (f *CustomDomainForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Domain, rule.Required, rule.Max(255)),
	)
}

func ownedProject(r *web.Request) (*models.Project, error) {
	user := models.CurrentUser(r)
	p, err := model.Query[models.Project]().
		Where("id", "=", r.PathValue("project")).
		Where("user_id", "=", user.ID).
		First(r)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func SetSubdomain(r *web.Request) *web.Response {
	p, err := ownedProject(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	input, err := r.Validate[SubdomainForm]()
	if err != nil {
		return web.Fail(err)
	}
	sub := strings.ToLower(strings.TrimSpace(input.Subdomain))
	p.Subdomain = &sub
	if err := model.Save(r, p); err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"subdomain": sub})
}

func VerifyCustomDomain(r *web.Request) *web.Response {
	p, err := ownedProject(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	input, err := r.Validate[CustomDomainForm]()
	if err != nil {
		return web.Fail(err)
	}

	_, lookupErr := net.LookupHost(input.Domain)
	now := time.Now().UTC()
	p.CustomDomain = &input.Domain
	p.CustomDomainVerified = lookupErr == nil
	if p.CustomDomainVerified {
		p.CustomDomainVerifiedAt = &now
	}
	if err := model.Save(r, p); err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{
		"custom_domain": p.CustomDomain,
		"verified":      p.CustomDomainVerified,
	})
}

func DeleteDomain(r *web.Request) *web.Response {
	p, err := ownedProject(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	p.CustomDomain = nil
	p.CustomDomainVerified = false
	p.CustomDomainSSLStatus = nil
	p.CustomDomainVerifiedAt = nil
	if err := model.Save(r, p); err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"deleted": true})
}

func CheckSubdomainAvailability(r *web.Request) *web.Response {
	in, _ := r.Bind[struct {
		Subdomain string `json:"subdomain"`
	}]()
	_, err := model.Query[models.Project]().Where("subdomain", "=", strings.ToLower(strings.TrimSpace(in.Subdomain))).First(r)
	return web.JSON(map[string]any{"available": err != nil})
}

func CheckDomainAvailability(r *web.Request) *web.Response {
	in, _ := r.Bind[struct {
		Domain string `json:"domain"`
	}]()
	_, err := model.Query[models.Project]().Where("custom_domain", "=", strings.ToLower(strings.TrimSpace(in.Domain))).First(r)
	return web.JSON(map[string]any{"available": err != nil})
}

func DomainInstructions(r *web.Request) *web.Response {
	return web.JSON(map[string]any{
		"record_type": "CNAME",
		"target":      models.GetSetting(r, "domain_base_domain", "example.com"),
	})
}

func CreateAPIToken(r *web.Request) *web.Response {
	p, err := ownedProject(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	tok := hex.EncodeToString(b)
	p.APIToken = &tok
	if err := model.Save(r, p); err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"api_token": tok})
}

func DeleteAPIToken(r *web.Request) *web.Response {
	p, err := ownedProject(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	p.APIToken = nil
	if err := model.Save(r, p); err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"deleted": true})
}

func Publish(r *web.Request) *web.Response {
	p, err := ownedProject(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	now := time.Now().UTC()
	p.PublishedAt = &now
	p.IsPublic = true
	if body, err := r.Bind[struct {
		Title       *string `json:"published_title"`
		Description *string `json:"published_description"`
		Visibility  *string `json:"published_visibility"`
	}](); err == nil {
		if body.Title != nil {
			p.PublishedTitle = body.Title
		}
		if body.Description != nil {
			p.PublishedDescription = body.Description
		}
		if body.Visibility != nil && *body.Visibility != "" {
			p.PublishedVisibility = *body.Visibility
		}
	}
	if err := model.Save(r, p); err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"published_at": p.PublishedAt, "project": p})
}

func Unpublish(r *web.Request) *web.Response {
	p, err := ownedProject(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	p.PublishedAt = nil
	p.IsPublic = false
	if err := model.Save(r, p); err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"unpublished": true})
}

func UpdateGeneralSettings(r *web.Request) *web.Response {
	p, err := ownedProject(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	if body, err := r.Bind[struct {
		Name        *string `json:"name"`
		Description *string `json:"description"`
	}](); err == nil {
		if body.Name != nil && *body.Name != "" {
			p.Name = *body.Name
		}
		if body.Description != nil {
			p.Description = body.Description
		}
		_ = model.Save(r, p)
	}
	return web.JSON(map[string]any{"project": p})
}

func UpdateKnowledgeSettings(r *web.Request) *web.Response {
	p, err := ownedProject(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	if body, err := r.Bind[struct {
		CustomInstructions *string `json:"custom_instructions"`
	}](); err == nil {
		p.CustomInstructions = body.CustomInstructions
		_ = model.Save(r, p)
	}
	return web.JSON(map[string]any{"project": p})
}

func FirebaseConfig(r *web.Request) *web.Response {
	p, err := ownedProject(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	return web.JSON(map[string]any{
		"uses_system_firebase": p.UsesSystemFirebase,
		"firebase_config":      p.FirebaseConfig,
	})
}

func UpdateFirebaseConfig(r *web.Request) *web.Response {
	p, err := ownedProject(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	if body, err := r.Bind[map[string]any](); err == nil {
		b, _ := json.Marshal(body)
		s := string(b)
		p.FirebaseConfig = &s
		p.UsesSystemFirebase = false
		_ = model.Save(r, p)
	}
	return web.JSON(map[string]any{"saved": true})
}

func ResetFirebaseConfig(r *web.Request) *web.Response {
	p, err := ownedProject(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	p.FirebaseConfig = nil
	p.UsesSystemFirebase = true
	_ = model.Save(r, p)
	return web.JSON(map[string]any{"reset": true})
}
