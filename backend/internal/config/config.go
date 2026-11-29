package config

import (
	"errors"
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

// Config stores all configuration of the application.
type Config struct {
	ServerPort         string   `mapstructure:"PORT"`
	MongoURI           string   `mapstructure:"MONGO_URI"`
	DBName             string   `mapstructure:"DB_NAME"`
	JWTSecretKey       string   `mapstructure:"JWT_SECRET_KEY"`
	JWTExpirationHours int      `mapstructure:"JWT_EXPIRATION_HOURS"`
	EnableCache        bool     `mapstructure:"ENABLE_CACHE"`
	RedisHost          string   `mapstructure:"REDIS_HOST"`
	RedisPort          string   `mapstructure:"REDIS_PORT"`
	RedisAddr          string   `mapstructure:"REDIS_ADDR"`
	RedisPassword      string   `mapstructure:"REDIS_PASSWORD"`
	RedisTLSEnabled    bool     `mapstructure:"REDIS_TLS_ENABLED"`
	LogLevel           string   `mapstructure:"LOG_LEVEL"`
	LogFormat          string   `mapstructure:"LOG_FORMAT"`
	CookieDomains      []string `mapstructure:"COOKIE_DOMAINS"`
	SecureCookie       bool     `mapstructure:"SECURE_COOKIE"`
	AllowedOrigins     []string `mapstructure:"ALLOWED_ORIGINS"`
}

// LoadConfig reads configuration from file or environment variables.
func LoadConfig(path string) (config Config, err error) {
	v := viper.New()

	v.AddConfigPath(path)
	v.SetConfigName(".env")
	v.SetConfigType("env")
	v.AutomaticEnv()

	// Explicitly bind environment variables so Unmarshal can load them.
	envKeys := []string{
		"PORT",
		"MONGO_URI",
		"DB_NAME",
		"JWT_SECRET_KEY",
		"JWT_EXPIRATION_HOURS",
		"ENABLE_CACHE",
		"REDIS_HOST",
		"REDIS_PORT",
		"REDIS_ADDR",
		"REDIS_PASSWORD",
		"REDIS_TLS_ENABLED",
		"LOG_LEVEL",
		"LOG_FORMAT",
		"COOKIE_DOMAINS",
		"SECURE_COOKIE",
		"ALLOWED_ORIGINS",
	}

	for _, key := range envKeys {
		if err := v.BindEnv(key); err != nil {
			return config, err
		}
	}

	// Set default values.
	v.SetDefault("PORT", "8080")
	v.SetDefault("ENABLE_CACHE", false)
	v.SetDefault("JWT_EXPIRATION_HOURS", 72)
	v.SetDefault("COOKIE_DOMAINS", []string{"localhost"})
	v.SetDefault("SECURE_COOKIE", false)
	v.SetDefault("ALLOWED_ORIGINS", []string{"http://localhost:5173"})
	v.SetDefault("REDIS_TLS_ENABLED", false)
	v.SetDefault("REDIS_PORT", "6379")

	// Read the configuration file if it exists.
	err = v.ReadInConfig()
	if err != nil {
		var configFileNotFound viper.ConfigFileNotFoundError

		if !errors.As(err, &configFileNotFound) {
			return config, err
		}
	}

	// Unmarshal configuration into the Config struct.
	if err = v.Unmarshal(&config); err != nil {
		return config, err
	}

	// Prefer REDIS_ADDR when supplied.
	// Otherwise, construct the address from REDIS_HOST and REDIS_PORT.
	if config.RedisAddr == "" && config.RedisHost != "" {
		config.RedisAddr = fmt.Sprintf("%s:%s", config.RedisHost, config.RedisPort)
	}

	// Manually handle comma-separated strings for slices.
	if allowedOrigins := v.GetString("ALLOWED_ORIGINS"); allowedOrigins != "" {
		config.AllowedOrigins = splitAndClean(allowedOrigins)
	}

	if cookieDomains := v.GetString("COOKIE_DOMAINS"); cookieDomains != "" {
		config.CookieDomains = splitAndClean(cookieDomains)
	}

	return config, nil
}

// splitAndClean parses comma-separated values and removes surrounding spaces
// and quotes.
func splitAndClean(value string) []string {
	parts := strings.Split(value, ",")
	cleaned := make([]string, 0, len(parts))

	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		trimmed = strings.Trim(trimmed, "\"'")

		if trimmed != "" {
			cleaned = append(cleaned, trimmed)
		}
	}

	return cleaned
}
