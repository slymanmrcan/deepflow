package config

import (
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

// Config holds the application configuration
type Config struct {
	Port         string
	DatabasePath string
	LogPath      string
	APIToken     string
}

// LoadConfig loads configuration from environment or defaults
func LoadConfig() (*Config, error) {
	baseDir, err := appBaseDir()
	if err != nil {
		return nil, err
	}

	appDir := filepath.Join(baseDir, "DeepFlow")
	if err := os.MkdirAll(appDir, 0755); err != nil {
		return nil, err
	}
	logDir := filepath.Join(appDir, "logs")
	if err := os.MkdirAll(logDir, 0755); err != nil {
		return nil, err
	}

	viper.SetDefault("daemon_port", DefaultSettings["daemon_port"])
	viper.SetDefault("database_path", filepath.Join(appDir, "deepflow.db"))
	viper.SetDefault("log_path", filepath.Join(logDir, "deepflow.log"))
	viper.SetDefault("api_token", "")

	// Allow overriding with environment variables
	viper.SetEnvPrefix("DEEPFLOW")
	viper.AutomaticEnv()

	return &Config{
		Port:         viper.GetString("daemon_port"),
		DatabasePath: viper.GetString("database_path"),
		LogPath:      viper.GetString("log_path"),
		APIToken:     viper.GetString("api_token"),
	}, nil
}
