// config is a package for loading and holding runtime configuration for the UI
package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Config holds the runtime options for the UI.
type Config struct {
	// ServerURL is the base URL of the GoScan server.
	ServerURL string `json:"server_url"`
}

// Default returns a Config populated with sensible defaults.
func Default() Config {
	return Config{
		ServerURL: "http://localhost:8090",
	}
}

// Path returns the location of the persisted configuration file.
func Path() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "goscan-ui", "config.json"), nil
}

// Load returns the effective configuration, reading any persisted overrides
// from disk and falling back to defaults when none exist.
func Load() (Config, error) {
	cfg := Default()

	path, err := Path()
	if err != nil {
		return cfg, err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return cfg, err
	}

	if err := json.Unmarshal(data, &cfg); err != nil {
		return cfg, err
	}

	if cfg.ServerURL == "" {
		cfg.ServerURL = Default().ServerURL
	}

	return cfg, nil
}

// Save persists the configuration to disk.
func (c Config) Save() error {
	path, err := Path()
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0o644)
}
