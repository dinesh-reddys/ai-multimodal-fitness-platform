package config

import (
	"os"
	"strconv"
)

type Config struct {
	Port                    string
	AppEnv                  string
	PublicAPIBaseURL        string
	LLMAPIBase             string
	LLMAPIKey              string
	LLMModel               string
	SupabaseURL            string
	SupabaseServiceRoleKey string
	SupabaseAnonKey        string
	StripeSecretKey        string
	StripeWebhookSecret    string
	AppleIAPBundleID       string
	GooglePlayPackageName  string
	MaxImageBytes          int64
}

func Load() Config {
	return Config{
		Port:                    env("PORT", "8080"),
		AppEnv:                  env("APP_ENV", "development"),
		PublicAPIBaseURL:        env("PUBLIC_API_BASE_URL", "http://localhost:8080"),
		LLMAPIBase:             env("LLM_API_BASE", "https://api.openai.com/v1"),
		LLMAPIKey:              env("LLM_API_KEY", ""),
		LLMModel:               env("LLM_MODEL", ""),
		SupabaseURL:            env("SUPABASE_URL", ""),
		SupabaseServiceRoleKey: env("SUPABASE_SERVICE_ROLE_KEY", ""),
		SupabaseAnonKey:        env("SUPABASE_ANON_KEY", ""),
		StripeSecretKey:        env("STRIPE_SECRET_KEY", ""),
		StripeWebhookSecret:    env("STRIPE_WEBHOOK_SECRET", ""),
		AppleIAPBundleID:       env("APPLE_IAP_BUNDLE_ID", ""),
		GooglePlayPackageName:  env("GOOGLE_PLAY_PACKAGE_NAME", ""),
		MaxImageBytes:          envInt64("MAX_IMAGE_BYTES", 7*1024*1024),
	}
}

func (c Config) Addr() string {
	return ":" + c.Port
}

func env(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func envInt64(key string, fallback int64) int64 {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return fallback
	}
	return parsed
}
