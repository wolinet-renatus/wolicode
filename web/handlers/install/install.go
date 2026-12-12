// Author: Renatus Bernardo, Wolinet AI
package install

import (
	"os"
	"runtime"
	"time"

	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type AdminInstallForm struct {
	SiteName string `json:"site_name"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (f *AdminInstallForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.SiteName, rule.Required),
		rule.Field(&f.Name, rule.Required),
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required, rule.Min(8)),
	)
}

func Welcome(r *web.Request) *web.Response {
	return inertia.Render("Install/Welcome", inertia.Props{})
}

func Requirements(r *web.Request) *web.Response {
	return inertia.Render("Install/Requirements", inertia.Props{
		"dependencies": map[string]bool{
			"Go Runtime (" + runtime.Version() + ")": true,
			"PostgreSQL Driver (pgx/v5)":             true,
			"MySQL Driver":                           true,
			"SQLite Driver":                          true,
			"Encryption (AES-256)":                   true,
		},
	})
}

func Permissions(r *web.Request) *web.Response {
	writable := func(path string) bool {
		info, err := os.Stat(path)
		return err == nil && info.Mode().Perm()&0200 != 0
	}
	return inertia.Render("Install/Permissions", inertia.Props{
		"permissions": map[string]bool{
			".env":            writable(".env"),
			"storage":         writable("storage"),
			"storage/logs":    writable("storage/logs"),
			"public/build":    writable("public/build"),
		},
	})
}

func Database(r *web.Request) *web.Response {
	return inertia.Render("Install/Database", inertia.Props{
		"sqliteAvailable": true,
	})
}

func StoreDatabase(r *web.Request) *web.Response {
	return web.Redirect("/install/admin")
}

func Admin(r *web.Request) *web.Response {
	return inertia.Render("Install/Admin", inertia.Props{})
}

func StoreAdmin(r *web.Request) *web.Response {
	input, err := r.Validate[AdminInstallForm]()
	if err != nil {
		return web.Fail(err)
	}
	hashed, err := hash.Make(r, input.Password)
	if err != nil {
		return web.Fail(err)
	}
	now := time.Now().UTC()
	user := models.User{
		Name:            input.Name,
		Email:           input.Email,
		Password:        hashed,
		Role:            "admin",
		Status:          "active",
		EmailVerifiedAt: &now,
		BuildCredits:    -1,
	}
	if err := model.Create(r, &user); err != nil {
		return web.Fail(err)
	}
	_ = models.SetSetting(r, "site_name", input.SiteName, "string", "general")
	_ = models.SetSetting(r, "installation_completed", true, "boolean", "system")

	return web.Redirect("/install/completed")
}

func Completed(r *web.Request) *web.Response {
	return inertia.Render("Install/Completed", inertia.Props{})
}

func UpgradeIndex(r *web.Request) *web.Response {
	return inertia.Render("Upgrade/Index", inertia.Props{
		"pendingMigrations": []string{},
	})
}

func UpgradeCompleted(r *web.Request) *web.Response {
	return inertia.Render("Upgrade/Completed", inertia.Props{})
}
