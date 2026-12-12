// Author: Renatus Bernardo, Wolinet AI
package models

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/crypt"
	"go.laravel.com/model"
)

type User struct {
	ID                    int64      `json:"id"`
	Name                  string     `json:"name"`
	Email                 string     `json:"email"`
	Avatar                *string    `json:"avatar"`
	Role                  string     `json:"role" db:",default"`
	Status                string     `json:"status" db:",default"`
	Locale                *string    `json:"locale"`
	EmailVerifiedAt       *time.Time `json:"email_verified_at"`
	Password              string     `json:"-"`
	PlanID                *int64     `json:"plan_id"`
	BuildCredits          int64      `json:"build_credits" db:",default"`
	ReferralCreditBalance float64    `json:"referral_credit_balance" db:",default"`
	ReferredByUserID      *int64     `json:"referred_by_user_id"`
	ReferralCodeIDUsed    *int64     `json:"referral_code_id_used"`
	CreditsResetAt        *time.Time `json:"credits_reset_at"`
	RememberToken         *string    `json:"-"`
	CreatedAt             time.Time  `json:"created_at"`
	UpdatedAt             time.Time  `json:"updated_at"`

	Plan       *Plan           `json:"plan,omitzero" model:"belongs_to"`
	AiSettings *UserAiSettings `json:"ai_settings,omitzero" model:"has_one"`
}

func (u User) AuthIdentifier() string {
	return strconv.FormatInt(u.ID, 10)
}

func (u User) AuthPassword() string {
	return u.Password
}

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}
	return *u.RememberToken
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

func (u User) IsAdmin() bool {
	return u.Role == "admin"
}

func (u User) IsActive() bool {
	return u.Status == "active"
}

func (u User) CurrentPlan(ctx context.Context) (*Plan, error) {
	if u.PlanID == nil {
		return nil, nil
	}
	p, err := model.Query[Plan]().Where("id", "=", *u.PlanID).First(ctx)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (u User) HasUnlimitedCredits(ctx context.Context) bool {
	if u.BuildCredits == -1 {
		return true
	}
	p, _ := u.CurrentPlan(ctx)
	return p != nil && p.MonthlyBuildCredits == -1
}

type UserAiSettings struct {
	ID                int64                    `json:"id"`
	UserID            int64                    `json:"user_id"`
	PreferredProvider string                   `json:"preferred_provider" db:",default"`
	PreferredModel    *string                  `json:"preferred_model"`
	OpenaiAPIKey      *crypt.Encrypted[string] `json:"-"`
	AnthropicAPIKey   *crypt.Encrypted[string] `json:"-"`
	GrokAPIKey        *crypt.Encrypted[string] `json:"-"`
	DeepseekAPIKey    *crypt.Encrypted[string] `json:"-"`
	ZhipuAPIKey       *crypt.Encrypted[string] `json:"-"`
	WolinetAPIKey     *crypt.Encrypted[string] `json:"-"`
	SoundsEnabled     bool                     `json:"sounds_enabled" db:",default"`
	SoundStyle        string                   `json:"sound_style" db:",default"`
	SoundVolume       int64                    `json:"sound_volume" db:",default"`
	CreatedAt         time.Time                `json:"created_at"`
	UpdatedAt         time.Time                `json:"updated_at"`
}

func (s UserAiSettings) APIKeyFor(provider string) string {
	if provider == TypeWolinet && s.WolinetAPIKey != nil {
		return s.WolinetAPIKey.Value
	}
	return ""
}

func (s UserAiSettings) HasAPIKeyFor(provider string) bool {
	return s.APIKeyFor(provider) != ""
}

func (s UserAiSettings) MaskedAPIKeyFor(provider string) *string {
	key := s.APIKeyFor(provider)
	if key == "" {
		return nil
	}
	if len(key) <= 4 {
		masked := "****"
		return &masked
	}
	masked := "****" + key[len(key)-4:]
	return &masked
}

type UserNotification struct {
	ID        int64      `json:"id"`
	UserID    int64      `json:"user_id"`
	Type      string     `json:"type"`
	Title     string     `json:"title"`
	Message   string     `json:"message"`
	Data      *string    `json:"data"`
	ActionURL *string    `json:"action_url"`
	ReadAt    *time.Time `json:"read_at"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

type UserConsent struct {
	ID          int64      `json:"id"`
	UserID      int64      `json:"user_id"`
	ConsentType string     `json:"consent_type"`
	Consented   bool       `json:"consented" db:",default"`
	Version     *string    `json:"version"`
	IPAddress   *string    `json:"ip_address"`
	UserAgent   *string    `json:"user_agent"`
	ConsentedAt *time.Time `json:"consented_at"`
	WithdrawnAt *time.Time `json:"withdrawn_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}
