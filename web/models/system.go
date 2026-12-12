// Author: Renatus Bernardo, Wolinet AI
package models

import (
	"context"
	"encoding/json"
	"strconv"
	"time"

	"go.laravel.com/model"
)

type SystemSetting struct {
	ID        int64     `json:"id"`
	Key       string    `json:"key"`
	Value     *string   `json:"value"`
	Type      string    `json:"type" db:",default"`
	Group     string    `json:"group" db:",default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func GetSetting(ctx context.Context, key string, fallback string) string {
	s, err := model.Query[SystemSetting]().Where("key", "=", key).First(ctx)
	if err != nil || s.Value == nil {
		return fallback
	}
	return *s.Value
}

func GetSettingBool(ctx context.Context, key string, fallback bool) bool {
	v := GetSetting(ctx, key, "")
	if v == "" {
		return fallback
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return v == "1"
	}
	return b
}

func SetSetting(ctx context.Context, key string, val any, typ, group string) error {
	var strVal string
	switch v := val.(type) {
	case string:
		strVal = v
	case bool:
		if v {
			strVal = "1"
		} else {
			strVal = "0"
		}
	case int:
		strVal = strconv.Itoa(v)
	case int64:
		strVal = strconv.FormatInt(v, 10)
	default:
		b, _ := json.Marshal(v)
		strVal = string(b)
	}

	existing, err := model.Query[SystemSetting]().Where("key", "=", key).First(ctx)
	if err == nil {
		existing.Value = &strVal
		existing.Type = typ
		existing.Group = group
		return model.Save(ctx, &existing)
	}

	s := &SystemSetting{
		Key:   key,
		Value: &strVal,
		Type:  typ,
		Group: group,
	}
	return model.Create(ctx, s)
}

type Language struct {
	ID         int64     `json:"id"`
	Code       string    `json:"code"`
	CountryCode *string  `json:"country_code"`
	Name       string    `json:"name"`
	NativeName string    `json:"native_name"`
	IsRTL      bool      `json:"is_rtl" db:",default"`
	IsActive   bool      `json:"is_active" db:",default"`
	IsDefault  bool      `json:"is_default" db:",default"`
	SortOrder  int64     `json:"sort_order" db:",default"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type LandingSection struct {
	ID        int64     `json:"id"`
	Type      string    `json:"type"`
	SortOrder int64     `json:"sort_order" db:",default"`
	IsEnabled bool      `json:"is_enabled" db:",default"`
	Settings  *string   `json:"settings"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type LandingContent struct {
	ID        int64     `json:"id"`
	SectionID int64     `json:"section_id"`
	Locale    string    `json:"locale"`
	Field     string    `json:"field"`
	Value     *string   `json:"value"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type LandingItem struct {
	ID        int64     `json:"id"`
	SectionID int64     `json:"section_id"`
	Locale    string    `json:"locale"`
	ItemKey   string    `json:"item_key"`
	SortOrder int64     `json:"sort_order" db:",default"`
	IsEnabled bool      `json:"is_enabled" db:",default"`
	Data      string    `json:"data"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type AuditLog struct {
	ID         int64     `json:"id"`
	UserID     *int64    `json:"user_id"`
	ActorID    *int64    `json:"actor_id"`
	Action     string    `json:"action"`
	EntityType *string   `json:"entity_type"`
	EntityID   *int64    `json:"entity_id"`
	OldValues  *string   `json:"old_values"`
	NewValues  *string   `json:"new_values"`
	Metadata   *string   `json:"metadata"`
	IPAddress  *string   `json:"ip_address"`
	UserAgent  *string   `json:"user_agent"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type DataExportRequest struct {
	ID            int64      `json:"id"`
	UserID        int64      `json:"user_id"`
	Status        string     `json:"status" db:",default"`
	FilePath      *string    `json:"file_path"`
	FileSize      *int64     `json:"file_size"`
	DownloadToken *string    `json:"download_token"`
	ExpiresAt     *time.Time `json:"expires_at"`
	CompletedAt   *time.Time `json:"completed_at"`
	ErrorMessage  *string    `json:"error_message"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

type AccountDeletionRequest struct {
	ID                int64      `json:"id"`
	UserID            int64      `json:"user_id"`
	Status            string     `json:"status" db:",default"`
	ConfirmationToken string     `json:"confirmation_token"`
	CancellationToken string     `json:"cancellation_token"`
	ScheduledAt       time.Time  `json:"scheduled_at"`
	ConfirmedAt       *time.Time `json:"confirmed_at"`
	CancelledAt       *time.Time `json:"cancelled_at"`
	CompletedAt       *time.Time `json:"completed_at"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

type CronLog struct {
	ID          int64      `json:"id"`
	JobName     string     `json:"job_name"`
	JobClass    string     `json:"job_class"`
	Status      string     `json:"status"`
	StartedAt   time.Time  `json:"started_at"`
	CompletedAt *time.Time `json:"completed_at"`
	Duration    *int64     `json:"duration"`
	TriggeredBy string     `json:"triggered_by" db:",default"`
	Message     *string    `json:"message"`
	Exception   *string    `json:"exception"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type SentryPendingReport struct {
	ID        int64     `json:"id"`
	Payload   string    `json:"payload"`
	Attempts  int64     `json:"attempts" db:",default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
