package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

// Config represents persisted configuration values.
type Config struct {
	APIBase string `toml:"apiBase"`
	UserID  string `toml:"userId"`
}

func configDir() string {
	// Explicitly use XDG-style path regardless of platform as requested.
	home, err := os.UserHomeDir()
	if err != nil {
		return ".config/markdex" // fallback relative
	}
	return filepath.Join(home, ".config", "markdex")
}

func configPath() string { return filepath.Join(configDir(), "config.toml") }

// Path returns the absolute path to the configuration file (may be relative if home directory lookup failed).
func Path() string { return configPath() }

// Load reads configuration from config.toml. It returns an empty Config and the error
// if the file cannot be read (callers commonly ignore the error to allow empty defaults).
func Load() (*Config, error) {
	vp := viper.New()
	vp.SetConfigFile(configPath())
	vp.SetConfigType("toml")
	if err := vp.ReadInConfig(); err != nil {
		// On error (e.g., file missing), still return a config with sensible defaults.
		return &Config{UserID: "default"}, err
	}
	c := &Config{
		APIBase: vp.GetString("apiBase"),
		UserID:  vp.GetString("userId"),
	}
	if c.UserID == "" {
		c.UserID = "default"
	}
	return c, nil
}

// Save updates CLI keys without dropping server or unknown settings in the
// shared file. Refuse malformed existing config and replace the file atomically.
func Save(c *Config) error {
	if err := os.MkdirAll(configDir(), 0o755); err != nil {
		return err
	}
	vp := viper.New()
	vp.SetConfigFile(configPath())
	vp.SetConfigType("toml")
	if err := vp.ReadInConfig(); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("read existing config before saving: %w", err)
	}
	vp.Set("apiBase", c.APIBase)
	vp.Set("userId", c.UserID)
	mode := os.FileMode(0o600)
	if info, err := os.Stat(configPath()); err == nil {
		mode = info.Mode().Perm()
	} else if !os.IsNotExist(err) {
		return err
	}
	tmp, err := os.CreateTemp(configDir(), ".config-*.toml")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := vp.WriteConfigAs(tmp.Name()); err != nil {
		return err
	}
	if err := os.Chmod(tmp.Name(), mode); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), configPath())
}
