package config

import (
	"testing"
)

func setRedisEnv(t *testing.T, values map[string]string) {
	t.Helper()

	keys := []string{
		"REDIS_HOST",
		"REDIS_PORT",
		"REDIS_ADDR",
	}

	for _, key := range keys {
		t.Setenv(key, "")
	}

	for key, value := range values {
		t.Setenv(key, value)
	}
}

func TestLoadConfigRedisAddrTakesPrecedence(t *testing.T) {
	setRedisEnv(t, map[string]string{
		"REDIS_ADDR": "custom-redis:6380",
		"REDIS_HOST": "redis-host",
		"REDIS_PORT": "6379",
	})

	config, err := LoadConfig(t.TempDir())
	if err != nil {
		t.Fatalf("LoadConfig returned an error: %v", err)
	}

	if config.RedisAddr != "custom-redis:6380" {
		t.Errorf("expected RedisAddr custom-redis:6380, got %s", config.RedisAddr)
	}
}

func TestLoadConfigBuildsRedisAddrFromHostAndPort(t *testing.T) {
	setRedisEnv(t, map[string]string{
		"REDIS_HOST": "redis",
		"REDIS_PORT": "6380",
	})

	config, err := LoadConfig(t.TempDir())
	if err != nil {
		t.Fatalf("LoadConfig returned an error: %v", err)
	}

	if config.RedisAddr != "redis:6380" {
		t.Errorf("expected RedisAddr redis:6380, got %s", config.RedisAddr)
	}
}

func TestLoadConfigUsesDefaultRedisPort(t *testing.T) {
	setRedisEnv(t, map[string]string{
		"REDIS_HOST": "redis",
	})

	config, err := LoadConfig(t.TempDir())
	if err != nil {
		t.Fatalf("LoadConfig returned an error: %v", err)
	}

	if config.RedisPort != "6379" {
		t.Errorf("expected RedisPort 6379, got %s", config.RedisPort)
	}

	if config.RedisAddr != "redis:6379" {
		t.Errorf("expected RedisAddr redis:6379, got %s", config.RedisAddr)
	}
}

func TestLoadConfigPreservesLocalDefaults(t *testing.T) {
	for _, key := range []string{
		"PORT",
		"ENABLE_CACHE",
		"JWT_EXPIRATION_HOURS",
		"COOKIE_DOMAINS",
		"SECURE_COOKIE",
		"ALLOWED_ORIGINS",
		"REDIS_TLS_ENABLED",
		"REDIS_PORT",
	} {
		t.Setenv(key, "")
	}

	config, err := LoadConfig(t.TempDir())
	if err != nil {
		t.Fatalf("LoadConfig returned an error: %v", err)
	}

	if config.ServerPort != "8080" {
		t.Errorf("expected ServerPort 8080, got %s", config.ServerPort)
	}

	if config.RedisPort != "6379" {
		t.Errorf("expected RedisPort 6379, got %s", config.RedisPort)
	}

	if config.EnableCache {
		t.Error("expected EnableCache to default to false")
	}

	if config.RedisTLSEnabled {
		t.Error("expected RedisTLSEnabled to default to false")
	}
}

func TestLoadConfigDoesNotRequireEnvironmentFile(t *testing.T) {

	_, err := LoadConfig(t.TempDir())
	if err != nil {
		t.Fatalf("expected missing .env file to be allowed, got: %v", err)
	}
}
