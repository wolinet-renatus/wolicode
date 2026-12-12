// Author: Renatus Bernardo, Wolinet AI
package models

import (
	"encoding/json"
	"time"

	"go.laravel.com/crypt"
)

const (
	TypeWolinet = "wolinet"
)

var ProviderTypes = map[string]string{
	TypeWolinet: "Wolinet AI (Lango)",
}

var DefaultBaseURLs = map[string]string{
	TypeWolinet: "https://lango.wolinet.com/v1",
}

var DefaultModels = map[string][]string{
	TypeWolinet: {
		"Wolinet Max",
		"Wolinet Cloud",
		"Wolinet Pro Max",
		"Wolinet Pro Free",
		"Wolinet Scorpio",
		"Wolinet Scorpio Pro",
		"Wolinet Turbo",
		"Wolinet Embeddings",
		"Wolinet Embed Large",
		"Wolinet Embed Small",
		"Wolinet Max Image",
		"Wolinet Image",
		"Wolinet Image Pro",
		"Wolinet Voice",
		"Wolinet Max Audio",
		"Wolinet Transcribe",
	},
}

type AiProvider struct {
	ID              int64                            `json:"id"`
	Name            string                           `json:"name"`
	Type            string                           `json:"type"`
	Credentials     *crypt.Encrypted[map[string]any] `json:"-"`
	Config          *string                          `json:"config"`
	AvailableModels *string                          `json:"available_models"`
	ModelPricing    *string                          `json:"model_pricing"`
	Status          string                           `json:"status" db:",default"`
	IsDefault       bool                             `json:"is_default" db:",default"`
	LastUsedAt      *time.Time                       `json:"last_used_at"`
	TotalRequests   int64                            `json:"total_requests" db:",default"`
	CreatedAt       time.Time                        `json:"created_at"`
	UpdatedAt       time.Time                        `json:"updated_at"`
}

func (p AiProvider) APIKey() string {
	if p.Credentials == nil {
		return ""
	}
	v, _ := p.Credentials.Value["api_key"].(string)
	return v
}

func (p AiProvider) BaseURL() string {
	if p.Config != nil && *p.Config != "" {
		var cfg map[string]any
		if json.Unmarshal([]byte(*p.Config), &cfg) == nil {
			if u, ok := cfg["base_url"].(string); ok && u != "" {
				return u
			}
		}
	}
	return DefaultBaseURLs[p.Type]
}

func (p AiProvider) DefaultModel() string {
	if p.Config != nil && *p.Config != "" {
		var cfg map[string]any
		if json.Unmarshal([]byte(*p.Config), &cfg) == nil {
			if m, ok := cfg["default_model"].(string); ok && m != "" {
				return m
			}
		}
	}
	if models := DefaultModels[p.Type]; len(models) > 0 {
		return models[0]
	}
	return "Wolinet Max"
}

type Builder struct {
	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	URL             string     `json:"url"`
	Port            int64      `json:"port"`
	ServerKey       string     `json:"server_key"`
	Status          string     `json:"status" db:",default"`
	MaxIterations   int64      `json:"max_iterations" db:",default"`
	LastTriggeredAt *time.Time `json:"last_triggered_at"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

type Template struct {
	ID          int64     `json:"id"`
	Slug        *string   `json:"slug"`
	Name        string    `json:"name"`
	Description *string   `json:"description"`
	Thumbnail   *string   `json:"thumbnail"`
	ZipPath     *string   `json:"zip_path"`
	Metadata    *string   `json:"metadata"`
	Category    *string   `json:"category"`
	Keywords    *string   `json:"keywords"`
	Version     string    `json:"version" db:",default"`
	IsSystem    bool      `json:"is_system" db:",default"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
