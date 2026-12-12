// Author: Renatus Bernardo, Wolinet AI
package client

import (
	"webby-builder/internal/client/openai"
	"webby-builder/internal/models"

	"github.com/sirupsen/logrus"
)

// ProviderType defines the AI provider type (Wolinet-only via Lango)
type ProviderType string

const (
	ProviderTypeWolinet ProviderType = "wolinet"
)

// Factory creates Wolinet AI providers routed through lango.wolinet.com/v1
type Factory struct {
	logger      *logrus.Logger
	retryConfig models.RetryConfig
	onRetry     models.RetryCallback
}

// NewFactory creates a new provider factory
func NewFactory(logger *logrus.Logger, retryConfig models.RetryConfig, onRetry models.RetryCallback) *Factory {
	return &Factory{
		logger:      logger,
		retryConfig: retryConfig,
		onRetry:     onRetry,
	}
}

// CreateProvider creates a Wolinet AI (Lango) provider client
func (f *Factory) CreateProvider(cfg models.ProviderConfig) (models.AIProvider, error) {
	cfg.ProviderType = string(ProviderTypeWolinet)
	if cfg.BaseURL == "" {
		cfg.BaseURL = "https://lango.wolinet.com/v1"
	}
	if cfg.Model == "" {
		cfg.Model = "Wolinet Max"
	}
	return openai.NewClientWithRetry(cfg, f.logger, f.retryConfig, f.onRetry), nil
}
