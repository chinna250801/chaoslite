package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

// Config represents the application configuration
type Config struct {
	Safety   SafetyConfig   `mapstructure:"safety"`
	Logging  LoggingConfig  `mapstructure:"logging"`
	Defaults DefaultsConfig `mapstructure:"defaults"`
}

// SafetyConfig contains safety-related settings
type SafetyConfig struct {
	AllowedExperiments  []string `mapstructure:"allowed_experiments"`
	MaxDuration         int      `mapstructure:"max_duration"`
	AutoRevert          bool     `mapstructure:"auto_revert"`
	RequireConfirmation bool     `mapstructure:"require_confirmation"`
}

// LoggingConfig contains logging settings
type LoggingConfig struct {
	Level  string `mapstructure:"level"`
	Format string `mapstructure:"format"`
	Output string `mapstructure:"output"`
}

// DefaultsConfig contains default values
type DefaultsConfig struct {
	Duration       int `mapstructure:"duration"`
	LoadPercent    int `mapstructure:"load_percent"`
	MemoryPercent  int `mapstructure:"memory_percent"`
	NetworkLatency int `mapstructure:"network_latency"`
}

// Load reads configuration from file and environment
func Load() (*Config, error) {
	// Set defaults
	cfg := &Config{
		Safety: SafetyConfig{
			AllowedExperiments:  []string{"cpu", "memory", "disk", "network-latency", "network-loss", "process-stress", "process-kill"},
			MaxDuration:         300,
			AutoRevert:          true,
			RequireConfirmation: true,
		},
		Logging: LoggingConfig{
			Level:  "info",
			Format: "text",
			Output: "stdout",
		},
		Defaults: DefaultsConfig{
			Duration:       60,
			LoadPercent:    50,
			MemoryPercent:  50,
			NetworkLatency: 100,
		},
	}

	// Find config file
	home, err := os.UserHomeDir()
	if err != nil {
		return cfg, fmt.Errorf("could not find home directory: %w", err)
	}

	configDir := filepath.Join(home, ".chaoslite")
	configPath := filepath.Join(configDir, "config.yaml")

	// Check if config exists
	if _, err := os.Stat(configPath); err == nil {
		viper.SetConfigFile(configPath)
		if err := viper.ReadInConfig(); err != nil {
			return cfg, fmt.Errorf("error reading config file: %w", err)
		}
		if err := viper.Unmarshal(cfg); err != nil {
			return cfg, fmt.Errorf("error unmarshaling config: %w", err)
		}
	} else if !os.IsNotExist(err) {
		return cfg, fmt.Errorf("error checking config file: %w", err)
	}

	// Override with environment variables
	viper.AutomaticEnv()

	if viper.IsSet("CHAOSLITE_SAFETY_MAX_DURATION") {
		cfg.Safety.MaxDuration = viper.GetInt("CHAOSLITE_SAFETY_MAX_DURATION")
	}
	if viper.IsSet("CHAOSLITE_LOG_LEVEL") {
		cfg.Logging.Level = viper.GetString("CHAOSLITE_LOG_LEVEL")
	}

	return cfg, nil
}
