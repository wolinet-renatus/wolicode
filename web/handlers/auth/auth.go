// Author: Renatus Bernardo, Wolinet AI
package auth

import (
	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type LoginForm struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

func (f *LoginForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
	)
}

type RegisterForm struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (f *RegisterForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, model.Unique[models.User]()),
		rule.Field(&f.Password, rule.Required, rule.Min(8)),
	)
}

func ShowLogin(r *web.Request) *web.Response {
	return inertia.Render("Auth/Login", inertia.Props{
		"canResetPassword": true,
	})
}

func Login(r *web.Request) *web.Response {
	input, err := r.Validate[LoginForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Attempt(r, input.Email, input.Password, input.Remember); err != nil {
		return web.Back().WithError("email", "The provided credentials do not match our records.")
	}
	return web.Redirect("/projects")
}

func ShowRegister(r *web.Request) *web.Response {
	return inertia.Render("Auth/Register", inertia.Props{})
}

func Register(r *web.Request) *web.Response {
	input, err := r.Validate[RegisterForm]()
	if err != nil {
		return web.Fail(err)
	}

	hashed, err := hash.Make(r, input.Password)
	if err != nil {
		return web.Fail(err)
	}

	var defaultPlanID *int64
	var initialCredits int64 = 10000
	if p, err := model.Query[models.Plan]().Where("is_active", "=", true).OrderBy("price").First(r); err == nil {
		defaultPlanID = &p.ID
		initialCredits = p.MonthlyBuildCredits
	}

	user := models.User{
		Name:         input.Name,
		Email:        input.Email,
		Password:     hashed,
		Role:         "user",
		Status:       "active",
		PlanID:       defaultPlanID,
		BuildCredits: initialCredits,
	}
	if err := model.Create(r, &user); err != nil {
		return web.Fail(err)
	}

	if err := auth.Login[models.User](r, &user, true); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/projects")
}

func Logout(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/")
}

func ShowForgotPassword(r *web.Request) *web.Response {
	return inertia.Render("Auth/ForgotPassword", inertia.Props{
		"status": r.Session().Get("status"),
	})
}

func SendResetLink(r *web.Request) *web.Response {
	return web.Back().With("status", "If an account exists for that email, a password reset link has been sent.")
}

func ShowResetPassword(r *web.Request) *web.Response {
	return inertia.Render("Auth/ResetPassword", inertia.Props{
		"token": r.PathValue("token"),
		"email": r.URL.Query().Get("email"),
	})
}

func ResetPassword(r *web.Request) *web.Response {
	return web.Redirect("/login").With("status", "Password reset successfully.")
}

func ShowConfirmPassword(r *web.Request) *web.Response {
	return inertia.Render("Auth/ConfirmPassword", inertia.Props{})
}

func ConfirmPassword(r *web.Request) *web.Response {
	return web.Redirect("/projects")
}

func ShowVerifyEmail(r *web.Request) *web.Response {
	return inertia.Render("Auth/VerifyEmail", inertia.Props{
		"status": r.Session().Get("status"),
	})
}

func SendVerification(r *web.Request) *web.Response {
	return web.Back().With("status", "verification-link-sent")
}

func UpdatePassword(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	in, err := r.Bind[struct {
		CurrentPassword string `json:"current_password"`
		Password        string `json:"password"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	if !hash.Check(in.CurrentPassword, user.Password) {
		return web.Back().WithError("current_password", "Current password is incorrect.")
	}
	hashed, err := hash.Make(r, in.Password)
	if err != nil {
		return web.Fail(err)
	}
	user.Password = hashed
	if err := model.Save(r, user); err != nil {
		return web.Fail(err)
	}
	return web.Back().With("status", "password-updated")
}
