// Package config carrega a configuração da aplicação a partir de variáveis de ambiente.
package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"time"

	"github.com/joho/godotenv"
)

// Config reúne todas as configurações necessárias para subir a API.
type Config struct {
	Env          string // "development" ou "production"
	AppHost      string
	AppPort      string
	DatabaseURL  string
	JWTSecret    string
	JWTExpiresIn time.Duration
}

const (
	EnvDevelopment = "development"
	EnvProduction  = "production"
)

// IsProduction informa se a API está rodando em produção.
func (c Config) IsProduction() bool { return c.Env == EnvProduction }

// Load lê o arquivo .env (se existir) e as variáveis de ambiente.
// Variáveis já definidas no ambiente têm prioridade sobre o .env.
func Load() (Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return Config{}, fmt.Errorf("loading .env file: %w", err)
	}

	cfg := Config{
		Env: getEnv("APP_ENV", EnvDevelopment),
		// 127.0.0.1: por padrão só aceita conexões da própria máquina.
		// Em contêiner/servidor, defina APP_HOST=0.0.0.0.
		AppHost:     getEnv("APP_HOST", "127.0.0.1"),
		AppPort:     getEnv("APP_PORT", "8080"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
		JWTSecret:   os.Getenv("JWT_SECRET"),
	}

	if cfg.Env != EnvDevelopment && cfg.Env != EnvProduction {
		return Config{}, errors.New("APP_ENV must be development or production")
	}
	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is required")
	}
	if len(cfg.JWTSecret) < 32 {
		return Config{}, errors.New("JWT_SECRET must have at least 32 characters")
	}

	expiresIn, err := time.ParseDuration(getEnv("JWT_EXPIRES_IN", "24h"))
	if err != nil || expiresIn <= 0 {
		return Config{}, errors.New("JWT_EXPIRES_IN must be a positive duration (e.g. 15m, 24h)")
	}
	cfg.JWTExpiresIn = expiresIn

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
