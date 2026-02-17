package providers

import (
	"time"

	"github.com/local/picobot/internal/config"
)

// NewProviderFromConfig creates a provider based on the configuration.
// Simple rules (v0):
//   - if OpenAI API key present -> OpenAI
//   - else fallback to stub
func NewProviderFromConfig(cfg config.Config) LLMProvider {
	return NewProviderFromConfigWithTimeout(cfg, 60*time.Second)
}

// NewProviderFromConfigWithTimeout allows callers to specify a request timeout for HTTP-based providers.
func NewProviderFromConfigWithTimeout(cfg config.Config, timeout time.Duration) LLMProvider {
	if timeout <= 0 {
		timeout = 60 * time.Second
	}
	if cfg.Providers.OpenAI != nil && cfg.Providers.OpenAI.APIKey != "" {
		return NewOpenAIProviderWithTimeout(cfg.Providers.OpenAI.APIKey, cfg.Providers.OpenAI.APIBase, timeout)
	}
	return NewStubProvider()
}
