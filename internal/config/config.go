// Package config reads what the AGI gives the module in its environment.
// It is the only place that knows the environment variables' names.
package config

type Config struct {
	ID      string
	Port    string
	Key     string
	DataDir string
	Dir     string
	AGIURL  string
}

func Load(getenv func(string) string) Config {
	get := func(name, fallback string) string {
		if v := getenv(name); v != "" {
			return v
		}
		return fallback
	}
	return Config{
		ID:      get("AGI_MODULE_ID", "local-module"),
		Port:    get("AGI_MODULE_PORT", "47400"),
		Key:     getenv("AGI_MODULE_KEY"),
		DataDir: get("AGI_MODULE_DATA", "data"),
		Dir:     get("AGI_MODULE_DIR", "."),
		AGIURL:  getenv("AGI_URL"),
	}
}

func (c Config) Addr() string {
	return "127.0.0.1:" + c.Port
}
