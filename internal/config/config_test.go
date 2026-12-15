package config

import (
	"strings"
	"testing"
	"time"
)

// setEnv define todas as variáveis usadas pelo Load. t.Setenv restaura os
// valores originais ao fim do teste. (Não há .env nesta pasta, então só o
// ambiente conta.)
func setEnv(t *testing.T, port, dbURL, secret, expires string) {
	t.Helper()
	t.Setenv("APP_ENV", "")
	t.Setenv("APP_HOST", "")
	t.Setenv("APP_PORT", port)
	t.Setenv("DATABASE_URL", dbURL)
	t.Setenv("JWT_SECRET", secret)
	t.Setenv("JWT_EXPIRES_IN", expires)
}

var validSecret = strings.Repeat("s", 32)

func TestLoadDefaults(t *testing.T) {
	setEnv(t, "", "postgres://u:p@localhost/db", validSecret, "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.AppPort != "8080" {
		t.Errorf("AppPort = %q, want default 8080", cfg.AppPort)
	}
	if cfg.AppHost != "127.0.0.1" {
		t.Errorf("AppHost = %q, want default 127.0.0.1 (local only)", cfg.AppHost)
	}
	if cfg.Env != EnvDevelopment || cfg.IsProduction() {
		t.Errorf("Env = %q, want default development", cfg.Env)
	}
	if cfg.JWTExpiresIn != 24*time.Hour {
		t.Errorf("JWTExpiresIn = %v, want default 24h", cfg.JWTExpiresIn)
	}
}

func TestLoadCustomValues(t *testing.T) {
	setEnv(t, "9090", "postgres://u:p@localhost/db", validSecret, "15m")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.AppPort != "9090" || cfg.JWTExpiresIn != 15*time.Minute {
		t.Errorf("got port %q / expires %v, want 9090 / 15m", cfg.AppPort, cfg.JWTExpiresIn)
	}
}

func TestLoadRejectsInvalidConfig(t *testing.T) {
	tests := []struct {
		name, dbURL, secret, expires, wantErr string
	}{
		{"missing database url", "", validSecret, "", "DATABASE_URL"},
		{"missing secret", "postgres://x", "", "", "JWT_SECRET"},
		{"short secret", "postgres://x", strings.Repeat("s", 31), "", "JWT_SECRET"},
		{"invalid duration", "postgres://x", validSecret, "amanhã", "JWT_EXPIRES_IN"},
		{"negative duration", "postgres://x", validSecret, "-1h", "JWT_EXPIRES_IN"},
		{"zero duration", "postgres://x", validSecret, "0s", "JWT_EXPIRES_IN"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setEnv(t, "", tt.dbURL, tt.secret, tt.expires)

			_, err := Load()
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("err = %v, want error mentioning %s", err, tt.wantErr)
			}
		})
	}
}

func TestLoadEnvironment(t *testing.T) {
	setEnv(t, "", "postgres://x", validSecret, "")
	t.Setenv("APP_ENV", "production")
	t.Setenv("APP_HOST", "0.0.0.0")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !cfg.IsProduction() || cfg.AppHost != "0.0.0.0" {
		t.Errorf("got env %q host %q, want production / 0.0.0.0", cfg.Env, cfg.AppHost)
	}

	t.Setenv("APP_ENV", "staging")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "APP_ENV") {
		t.Errorf("err = %v, want error mentioning APP_ENV", err)
	}
}
