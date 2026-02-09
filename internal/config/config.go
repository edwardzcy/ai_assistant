package config

import (
	"fmt"
	"os"
	"time"

	"github.com/spf13/viper"
)

// Config represents the application configuration
type Config struct {
	Server   ServerConfig   `mapstructure:"server"`
	Log      LogConfig      `mapstructure:"log"`
	Security SecurityConfig `mapstructure:"security"`
	CORS     CORSConfig     `mapstructure:"cors"`
	Tools    ToolsConfig    `mapstructure:"tools"`
}

// ServerConfig represents server configuration
type ServerConfig struct {
	Port         int           `mapstructure:"port"`
	ReadTimeout  time.Duration `mapstructure:"read_timeout"`
	WriteTimeout time.Duration `mapstructure:"write_timeout"`
	IdleTimeout  time.Duration `mapstructure:"idle_timeout"`
}

// LogConfig represents logging configuration
type LogConfig struct {
	Level  string `mapstructure:"level"`
	Format string `mapstructure:"format"`
}

// SecurityConfig represents security configuration
type SecurityConfig struct {
	EnableTLS       bool  `mapstructure:"enable_tls"`
	MaxRequestSize  int64 `mapstructure:"max_request_size"`
	RateLimitPerMin int   `mapstructure:"rate_limit_per_min"`
	MaxConnections  int   `mapstructure:"max_connections"`
}

// CORSConfig represents CORS configuration
type CORSConfig struct {
	Enabled        bool     `mapstructure:"enabled"`
	AllowedOrigins []string `mapstructure:"allowed_origins"`
	AllowedMethods []string `mapstructure:"allowed_methods"`
	AllowedHeaders []string `mapstructure:"allowed_headers"`
}

// ToolsConfig represents tools configuration
type ToolsConfig struct {
	Enabled          []string      `mapstructure:"enabled"`
	ExecutionTimeout time.Duration `mapstructure:"execution_timeout"`
}

// Load loads configuration from file and environment variables
func Load(configPath string) (*Config, error) {
	// Set default values
	setDefaults()

	// Load from config file if exists
	if configPath != "" {
		viper.SetConfigFile(configPath)
	} else {
		viper.SetConfigName("config")
		viper.SetConfigType("yaml")
		viper.AddConfigPath("./configs")
		viper.AddConfigPath(".")
	}

	// Read config file (optional)
	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("failed to read config file: %w", err)
		}
		// Config file not found, use defaults and env vars
	}

	// Environment variables override config file
	viper.AutomaticEnv()
	viper.SetEnvPrefix("SSE")

	// Unmarshal config
	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	// Validate config
	if err := validate(&cfg); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	return &cfg, nil
}

// setDefaults sets default configuration values
func setDefaults() {
	// Server defaults
	viper.SetDefault("server.port", 8080)
	viper.SetDefault("server.read_timeout", 30*time.Second)
	viper.SetDefault("server.write_timeout", 30*time.Second)
	viper.SetDefault("server.idle_timeout", 60*time.Second)

	// Log defaults
	viper.SetDefault("log.level", "info")
	viper.SetDefault("log.format", "json")

	// Security defaults
	viper.SetDefault("security.enable_tls", false)
	viper.SetDefault("security.max_request_size", 1*1024*1024) // 1MB
	viper.SetDefault("security.rate_limit_per_min", 60)
	viper.SetDefault("security.max_connections", 100)

	// CORS defaults
	viper.SetDefault("cors.enabled", false)
	viper.SetDefault("cors.allowed_origins", []string{"*"})
	viper.SetDefault("cors.allowed_methods", []string{"GET", "POST", "OPTIONS"})
	viper.SetDefault("cors.allowed_headers", []string{"Content-Type", "Authorization"})

	// Tools defaults
	viper.SetDefault("tools.enabled", []string{"system_info", "time"})
	viper.SetDefault("tools.execution_timeout", 30*time.Second)
}

// validate validates the configuration
func validate(cfg *Config) error {
	// Validate server port
	if cfg.Server.Port < 1 || cfg.Server.Port > 65535 {
		return fmt.Errorf("invalid server port: %d", cfg.Server.Port)
	}

	// Validate log level
	validLevels := map[string]bool{"debug": true, "info": true, "warn": true, "error": true}
	if !validLevels[cfg.Log.Level] {
		return fmt.Errorf("invalid log level: %s", cfg.Log.Level)
	}

	// Validate log format
	validFormats := map[string]bool{"json": true, "text": true}
	if !validFormats[cfg.Log.Format] {
		return fmt.Errorf("invalid log format: %s", cfg.Log.Format)
	}

	// Validate security settings
	if cfg.Security.MaxRequestSize < 1024 {
		return fmt.Errorf("max_request_size too small: %d", cfg.Security.MaxRequestSize)
	}

	if cfg.Security.MaxConnections < 1 {
		return fmt.Errorf("max_connections must be at least 1: %d", cfg.Security.MaxConnections)
	}

	return nil
}

// GetEnv gets environment variable with fallback
func GetEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
