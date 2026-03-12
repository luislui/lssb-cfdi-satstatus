package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/viper"
)

// Config holds application configuration (YAML + env override).
type Config struct {
	Server ServerConfig `mapstructure:"server"`
	SAT    SATConfig    `mapstructure:"sat"`
	CORS   CORSConfig   `mapstructure:"cors"`
	Log    LogConfig    `mapstructure:"log"`
}

type ServerConfig struct {
	Host string `mapstructure:"host"` // 0.0.0.0 (todas las interfaces) o 127.0.0.1 (solo localhost)
	Port int    `mapstructure:"port"`
}

type SATConfig struct {
	URL     string `mapstructure:"url"`
	Timeout int    `mapstructure:"timeout"` // seconds
}

type CORSConfig struct {
	Origins []string `mapstructure:"origins"`
}

type LogConfig struct {
	File       string `mapstructure:"file"`
	MaxSizeMB  int    `mapstructure:"max_size_mb"`
	MaxBackups int    `mapstructure:"max_backups"`
	MaxAgeDays int    `mapstructure:"max_age_days"`
}

// Load reads config from file (YAML) and environment variables.
// Env overrides file. Config path can be set via CONFIG_PATH.
func Load() (*Config, error) {
	v := viper.New()

	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AddConfigPath(".")
	v.AddConfigPath("./config")
	if path := os.Getenv("CONFIG_PATH"); path != "" {
		v.AddConfigPath(path)
	}

	// Env bindings (override YAML)
	v.SetEnvPrefix("")
	_ = v.BindEnv("server.host", "HOST")
	_ = v.BindEnv("server.port", "PORT")
	_ = v.BindEnv("sat.url", "SAT_URL")
	_ = v.BindEnv("sat.timeout", "SAT_TIMEOUT")
	_ = v.BindEnv("cors.origins", "CORS_ORIGINS")
	_ = v.BindEnv("log.file", "LOG_FILE")

	// Defaults
	v.SetDefault("server.host", "0.0.0.0")
	v.SetDefault("server.port", 8080)
	v.SetDefault("sat.url", "https://consultaqr.facturaelectronica.sat.gob.mx/ConsultaCFDIService.svc")
	v.SetDefault("sat.timeout", 15)
	v.SetDefault("cors.origins", []string{"http://localhost:3000", "https://app.loeramsoft.com"})
	v.SetDefault("log.file", "logs/lssb-cfdi-satstatus.log")
	v.SetDefault("log.max_size_mb", 100)
	v.SetDefault("log.max_backups", 3)
	v.SetDefault("log.max_age_days", 28)

	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("config: %w", err)
		}
		// No config file is ok; use defaults and env
	}

	var c Config
	if err := v.Unmarshal(&c); err != nil {
		return nil, fmt.Errorf("config unmarshal: %w", err)
	}
	// CORS_ORIGINS from env may be a single comma-separated string
	c.CORS.Origins = splitCORSOrigins(c.CORS.Origins)
	return &c, nil
}

func splitCORSOrigins(origins []string) []string {
	var out []string
	for _, s := range origins {
		for _, part := range strings.Split(s, ",") {
			if t := strings.TrimSpace(part); t != "" {
				out = append(out, t)
			}
		}
	}
	return out
}
