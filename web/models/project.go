// Author: Renatus Bernardo, Wolinet AI
package models

import "time"

type Project struct {
	ID                          string     `json:"id"`
	UserID                      int64      `json:"user_id"`
	TemplateID                  *int64     `json:"template_id"`
	Name                        string     `json:"name"`
	Description                 *string    `json:"description"`
	InitialPrompt               *string    `json:"initial_prompt"`
	Thumbnail                   *string    `json:"thumbnail"`
	IsPublic                    bool       `json:"is_public" db:",default"`
	IsStarred                   bool       `json:"is_starred" db:",default"`
	Subdomain                   *string    `json:"subdomain"`
	CustomDomain                *string    `json:"custom_domain"`
	CustomDomainVerified        bool       `json:"custom_domain_verified" db:",default"`
	CustomDomainSSLStatus       *string    `json:"custom_domain_ssl_status"`
	CustomDomainVerifiedAt      *time.Time `json:"custom_domain_verified_at"`
	PublishedTitle              *string    `json:"published_title"`
	PublishedDescription        *string    `json:"published_description"`
	PublishedVisibility         string     `json:"published_visibility" db:",default"`
	ShareImage                  *string    `json:"share_image"`
	PublishedAt                 *time.Time `json:"published_at"`
	CustomInstructions          *string    `json:"custom_instructions"`
	ThemePreset                 *string    `json:"theme_preset"`
	APIToken                    *string    `json:"api_token"`
	FirebaseConfig              *string    `json:"firebase_config"`
	UsesSystemFirebase          bool       `json:"uses_system_firebase" db:",default"`
	FirebaseAdminServiceAccount *string    `json:"-"`
	StorageUsedBytes            int64      `json:"storage_used_bytes" db:",default"`
	LastViewedAt                *time.Time `json:"last_viewed_at"`
	BuilderID                   *int64     `json:"builder_id"`
	BuildSessionID              *string    `json:"build_session_id"`
	BuildStatus                 *string    `json:"build_status"`
	BuildPath                   *string    `json:"build_path"`
	BuildStartedAt              *time.Time `json:"build_started_at"`
	BuildCompletedAt            *time.Time `json:"build_completed_at"`
	ConversationHistory         *string    `json:"conversation_history"`
	CompactedHistory            *string    `json:"compacted_history"`
	EstimatedTokens             int64      `json:"estimated_tokens" db:",default"`
	DeletedAt                   *time.Time `json:"deleted_at"`
	CreatedAt                   time.Time  `json:"created_at"`
	UpdatedAt                   time.Time  `json:"updated_at"`
}

type ProjectFile struct {
	ID               int64     `json:"id"`
	ProjectID        string    `json:"project_id"`
	Filename         string    `json:"filename"`
	OriginalFilename string    `json:"original_filename"`
	Path             string    `json:"path"`
	MimeType         string    `json:"mime_type"`
	Size             int64     `json:"size"`
	Source           string    `json:"source" db:",default"`
	Checksum         *string   `json:"checksum"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type ProjectShare struct {
	ID         int64     `json:"id"`
	ProjectID  string    `json:"project_id"`
	UserID     int64     `json:"user_id"`
	Permission string    `json:"permission" db:",default"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type BuildCreditUsage struct {
	ID               int64     `json:"id"`
	BuilderEventID   *string   `json:"builder_event_id"`
	UserID           int64     `json:"user_id"`
	ProjectID        *string   `json:"project_id"`
	AiProviderID     *int64    `json:"ai_provider_id"`
	Model            string    `json:"model"`
	PromptTokens     int64     `json:"prompt_tokens" db:",default"`
	CompletionTokens int64     `json:"completion_tokens" db:",default"`
	TotalTokens      int64     `json:"total_tokens" db:",default"`
	EstimatedCost    float64   `json:"estimated_cost" db:",default"`
	Action           *string   `json:"action"`
	UsedOwnAPIKey    bool      `json:"used_own_api_key" db:",default"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

func (BuildCreditUsage) TableName() string {
	return "build_credit_usage"
}
