package config

import "testing"

func TestApplyEnvOverrides_ReplacesPlaceholders(t *testing.T) {
	t.Setenv("OPENAI_API_KEY", "sk-real")
	t.Setenv("PICOBOT_MODEL", "my-model")
	cfg := DefaultConfig()
	updated, changed, err := ApplyEnvOverrides(cfg)
	if err != nil {
		t.Fatalf("ApplyEnvOverrides error: %v", err)
	}
	if !changed {
		t.Fatalf("expected changes")
	}
	if updated.Providers.OpenAI.APIKey != "sk-real" {
		t.Fatalf("expected API key to change, got %q", updated.Providers.OpenAI.APIKey)
	}
	if updated.Agents.Defaults.Model != "my-model" {
		t.Fatalf("expected model override, got %q", updated.Agents.Defaults.Model)
	}
}

func TestApplyEnvOverrides_RespectsCustomConfig(t *testing.T) {
	t.Setenv("PICOBOT_MODEL", "env-model")
	cfg := DefaultConfig()
	cfg.Agents.Defaults.Model = "user-model"
	updated, changed, err := ApplyEnvOverrides(cfg)
	if err != nil {
		t.Fatalf("ApplyEnvOverrides error: %v", err)
	}
	if changed {
		t.Fatalf("expected no change when config already customized")
	}
	if updated.Agents.Defaults.Model != "user-model" {
		t.Fatalf("model should stay user-defined, got %q", updated.Agents.Defaults.Model)
	}
}

func TestApplyEnvOverrides_RequestTimeout(t *testing.T) {
	t.Setenv("PICOBOT_REQUEST_TIMEOUT", "180")
	cfg := DefaultConfig()
	updated, changed, err := ApplyEnvOverrides(cfg)
	if err != nil {
		t.Fatalf("ApplyEnvOverrides error: %v", err)
	}
	if !changed {
		t.Fatalf("expected timeout change")
	}
	if updated.Agents.Defaults.RequestTimeoutS != 180 {
		t.Fatalf("expected timeout 180, got %d", updated.Agents.Defaults.RequestTimeoutS)
	}
}

func TestApplyEnvOverrides_TelegramAllowFrom(t *testing.T) {
	t.Setenv("TELEGRAM_ALLOW_FROM", "123, 456")
	cfg := DefaultConfig()
	cfg.Channels.Telegram.AllowFrom = nil
	updated, changed, err := ApplyEnvOverrides(cfg)
	if err != nil {
		t.Fatalf("ApplyEnvOverrides error: %v", err)
	}
	if !changed {
		t.Fatalf("expected allowFrom change")
	}
	if len(updated.Channels.Telegram.AllowFrom) != 2 || updated.Channels.Telegram.AllowFrom[0] != "123" {
		t.Fatalf("unexpected allowFrom: %#v", updated.Channels.Telegram.AllowFrom)
	}
}

func TestApplyEnvOverrides_IgnoresInvalidInt(t *testing.T) {
	t.Setenv("PICOBOT_REQUEST_TIMEOUT", "not-a-number")
	cfg := DefaultConfig()
	updated, changed, err := ApplyEnvOverrides(cfg)
	if err != nil {
		t.Fatalf("ApplyEnvOverrides error: %v", err)
	}
	if changed {
		t.Fatalf("should not change on invalid int")
	}
	if updated.Agents.Defaults.RequestTimeoutS != cfg.Agents.Defaults.RequestTimeoutS {
		t.Fatalf("timeout should remain default")
	}
}
