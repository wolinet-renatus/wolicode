// Author: Renatus Bernardo, Wolinet AI
package models

import "time"

type Plan struct {
	ID                      int64     `json:"id"`
	Name                    string    `json:"name"`
	Slug                    string    `json:"slug"`
	Description             *string   `json:"description"`
	Price                   float64   `json:"price" db:",default"`
	BillingPeriod           string    `json:"billing_period" db:",default"`
	Features                *string   `json:"features"`
	IsActive                bool      `json:"is_active" db:",default"`
	IsPopular               bool      `json:"is_popular" db:",default"`
	SortOrder               int64     `json:"sort_order" db:",default"`
	AiProviderID            *int64    `json:"ai_provider_id"`
	FallbackAiProviderIDs   *string   `json:"fallback_ai_provider_ids"`
	BuilderID               *int64    `json:"builder_id"`
	MonthlyBuildCredits     int64     `json:"monthly_build_credits" db:",default"`
	AllowUserAiApiKey       bool      `json:"allow_user_ai_api_key" db:",default"`
	MaxProjects             *int64    `json:"max_projects"`
	EnableSubdomains        bool      `json:"enable_subdomains" db:",default"`
	MaxSubdomainsPerUser    *int64    `json:"max_subdomains_per_user"`
	AllowPrivateVisibility  bool      `json:"allow_private_visibility" db:",default"`
	EnableCustomDomains     bool      `json:"enable_custom_domains" db:",default"`
	MaxCustomDomainsPerUser *int64    `json:"max_custom_domains_per_user"`
	EnableFirebase          bool      `json:"enable_firebase" db:",default"`
	AllowUserFirebaseConfig bool      `json:"allow_user_firebase_config" db:",default"`
	EnableFileStorage       bool      `json:"enable_file_storage" db:",default"`
	MaxStorageMB            *int64    `json:"max_storage_mb"`
	MaxFileSizeMB           int64     `json:"max_file_size_mb" db:",default"`
	AllowedFileTypes        *string   `json:"allowed_file_types"`
	CreatedAt               time.Time `json:"created_at"`
	UpdatedAt               time.Time `json:"updated_at"`
}

type PlanTemplate struct {
	ID         int64     `json:"id"`
	PlanID     int64     `json:"plan_id"`
	TemplateID int64     `json:"template_id"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}
