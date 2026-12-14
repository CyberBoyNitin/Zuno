package config

import (
	"strings"
	"testing"
)

func TestSaaSRequiresEncryptionKey(t *testing.T) {
	t.Setenv("SAAS_MODE", "true")
	t.Setenv("ENCRYPTION_KEY", "")
	t.Setenv("STORE", "postgres")
	t.Setenv("DATABASE_URL", "postgres://zuno:pass@localhost:5432/zuno")

	_, err := Load()
	if err == nil || !strings.Contains(err.Error(), "ENCRYPTION_KEY") {
		t.Fatalf("expected ENCRYPTION_KEY error, got %v", err)
	}
}

func TestSaaSRequiresPostgres(t *testing.T) {
	t.Setenv("SAAS_MODE", "true")
	t.Setenv("ENCRYPTION_KEY", "0123456789abcdef0123456789abcdef")
	t.Setenv("STORE", "")
	t.Setenv("DATABASE_URL", "")

	_, err := Load()
	if err == nil || !strings.Contains(err.Error(), "requires STORE=postgres") {
		t.Fatalf("expected postgres requirement, got %v", err)
	}
}

func TestSaaSRequiresHTTPSPublicURL(t *testing.T) {
	t.Setenv("SAAS_MODE", "true")
	t.Setenv("ENCRYPTION_KEY", "0123456789abcdef0123456789abcdef")
	t.Setenv("STORE", "postgres")
	t.Setenv("DATABASE_URL", "postgres://zuno:pass@localhost:5432/zuno")
	t.Setenv("PUBLIC_APP_URL", "")

	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "PUBLIC_APP_URL") {
		t.Fatalf("expected PUBLIC_APP_URL requirement, got %v", err)
	}

	t.Setenv("PUBLIC_APP_URL", "http://zuno.example")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "PUBLIC_APP_URL") {
		t.Fatalf("expected https PUBLIC_APP_URL requirement, got %v", err)
	}
}

func TestSaaSRejectsDisabledAbuseControls(t *testing.T) {
	t.Setenv("SAAS_MODE", "true")
	t.Setenv("ENCRYPTION_KEY", "0123456789abcdef0123456789abcdef")
	t.Setenv("STORE", "postgres")
	t.Setenv("DATABASE_URL", "postgres://zuno:pass@localhost:5432/zuno")
	t.Setenv("PUBLIC_APP_URL", "https://zuno.example")
	t.Setenv("FREE_RATE_LIMIT_ORG_PER_MIN", "0")

	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "positive rate limits") {
		t.Fatalf("expected disabled abuse controls to be rejected, got %v", err)
	}
}

func TestSaaSForcesSafeDefaults(t *testing.T) {
	t.Setenv("SAAS_MODE", "true")
	t.Setenv("ENCRYPTION_KEY", "0123456789abcdef0123456789abcdef")
	t.Setenv("STORE", "postgres")
	t.Setenv("DATABASE_URL", "postgres://zuno:pass@localhost:5432/zuno")
	t.Setenv("SEED_DEMO", "true")
	t.Setenv("PUBLIC_APP_URL", "https://zuno.example")
	t.Setenv("CORS_ORIGIN", "")
	t.Setenv("COOKIE_SECURE", "false")
	t.Setenv("SIGNUP_RATE_LIMIT_PER_HOUR", "")

	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.SeedDemo {
		t.Fatal("demo seed must be disabled in SaaS mode")
	}
	if !c.SecureCookies {
		t.Fatal("https public app URL must force secure cookies")
	}
	if c.CORSOrigin != "https://zuno.example" {
		t.Fatalf("CORS origin should follow PUBLIC_APP_URL, got %q", c.CORSOrigin)
	}
	if c.SignupRateLimitPerHour != 5 {
		t.Fatalf("hosted signup limit should default to 5, got %d", c.SignupRateLimitPerHour)
	}
}
