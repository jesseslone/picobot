package config

import (
	"os"
	"strconv"
	"strings"
)

// ApplyEnvOverrides updates cfg in place using known environment variables.
// It only applies overrides when the current value is empty, zero, or matches
// the factory default placeholder. Returns true if any change was made.
func ApplyEnvOverrides(cfg Config) (Config, bool, error) {
	def := DefaultConfig()
	changed := false

	if v := strings.TrimSpace(os.Getenv("PICOBOT_MODEL")); v != "" {
		if shouldApplyString(cfg.Agents.Defaults.Model, def.Agents.Defaults.Model) {
			cfg.Agents.Defaults.Model = v
			changed = true
		}
	}

	if v := strings.TrimSpace(os.Getenv("PICOBOT_REQUEST_TIMEOUT")); v != "" {
		if secs, err := strconv.Atoi(v); err == nil && secs > 0 {
			if shouldApplyInt(cfg.Agents.Defaults.RequestTimeoutS, def.Agents.Defaults.RequestTimeoutS) {
				cfg.Agents.Defaults.RequestTimeoutS = secs
				changed = true
			}
		}
	}

	if v := strings.TrimSpace(os.Getenv("OPENAI_API_KEY")); v != "" {
		if cfg.Providers.OpenAI == nil {
			cfg.Providers.OpenAI = &ProviderConfig{}
		}
		if shouldApplyString(cfg.Providers.OpenAI.APIKey, def.Providers.OpenAI.APIKey) {
			cfg.Providers.OpenAI.APIKey = v
			changed = true
		}
	}

	if v := strings.TrimSpace(os.Getenv("OPENAI_API_BASE")); v != "" {
		if cfg.Providers.OpenAI == nil {
			cfg.Providers.OpenAI = &ProviderConfig{}
		}
		if shouldApplyString(cfg.Providers.OpenAI.APIBase, def.Providers.OpenAI.APIBase) {
			cfg.Providers.OpenAI.APIBase = v
			changed = true
		}
	}

	if v := strings.TrimSpace(os.Getenv("TELEGRAM_BOT_TOKEN")); v != "" {
		if shouldApplyString(cfg.Channels.Telegram.Token, "") {
			cfg.Channels.Telegram.Token = v
			cfg.Channels.Telegram.Enabled = true
			changed = true
		}
	}

	if v := strings.TrimSpace(os.Getenv("TELEGRAM_ALLOW_FROM")); v != "" {
		if len(cfg.Channels.Telegram.AllowFrom) == 0 {
			parts := splitCSV(v)
			if len(parts) > 0 {
				cfg.Channels.Telegram.AllowFrom = parts
				changed = true
			}
		}
	}

	return cfg, changed, nil
}

func shouldApplyString(current string, placeholder string) bool {
	if current == "" {
		return true
	}
	if placeholder != "" && current == placeholder {
		return true
	}
	return false
}

func shouldApplyInt(current int, placeholder int) bool {
	if current <= 0 {
		return true
	}
	if placeholder > 0 && current == placeholder {
		return true
	}
	return false
}

func splitCSV(raw string) []string {
	items := strings.Split(raw, ",")
	out := make([]string, 0, len(items))
	for _, item := range items {
		if trimmed := strings.TrimSpace(item); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}
