package config

import (
	"testing"
	"time"
)

func TestJWTTimeSettingsOverrideYAML(t *testing.T) {
	t.Setenv("CONFIG_PATH", "config.yaml")
	t.Setenv("JWT_SECRET", "test-signing-key")
	t.Setenv("JWT_REFRESH_SECRET", "test-refresh-key")
	t.Setenv("JWT_ACCESS_TTL", "3m")
	t.Setenv("JWT_REFRESH_TTL", "2h")
	t.Setenv("JWT_GRACE_PERIOD", "4s")

	cfg := Instance().JWT
	if cfg.AccessTTL != 3*time.Minute || cfg.RefreshTTL != 2*time.Hour || cfg.GracePeriod != 4*time.Second {
		t.Fatalf("unexpected JWT durations: access=%s refresh=%s grace=%s", cfg.AccessTTL, cfg.RefreshTTL, cfg.GracePeriod)
	}
}
