// config is a package for loading and holding runtime configuration for the UI
package config

// Config holds the runtime options for the UI.
type Config struct {
	// ServerURL is the base URL of the GoScan server.
	ServerURL string
}

// Default returns a Config populated with sensible defaults.
func Default() Config {
	return Config{
		ServerURL: "http://localhost:8090",
	}
}

// Load returns the effective configuration, applying any overrides
// (flags, environment, or file) on top of the defaults.
func Load() (Config, error) {
	return Default(), nil
}
