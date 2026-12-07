package config

import "testing"

func fakeEnv(vars map[string]string) func(string) string {
	return func(name string) string { return vars[name] }
}

func TestLoadReadsTheEnvironment(t *testing.T) {
	c := Load(fakeEnv(map[string]string{
		"AGI_MODULE_ID":   "weather",
		"AGI_MODULE_PORT": "47555",
		"AGI_MODULE_KEY":  "secret",
		"AGI_MODULE_DATA": "/tmp/weather",
		"AGI_MODULE_DIR":  "/src/weather",
		"AGI_URL":         "http://127.0.0.1:8000",
	}))
	want := Config{ID: "weather", Port: "47555", Key: "secret", DataDir: "/tmp/weather",
		Dir: "/src/weather", AGIURL: "http://127.0.0.1:8000"}
	if c != want {
		t.Fatalf("got %+v, want %+v", c, want)
	}
	if c.Addr() != "127.0.0.1:47555" {
		t.Fatalf("addr %q", c.Addr())
	}
}

func TestLoadFallbacks(t *testing.T) {
	c := Load(fakeEnv(nil))
	if c.Port != "47400" || c.DataDir != "data" || c.Key != "" || c.ID == "" {
		t.Fatalf("fallbacks: %+v", c)
	}
}
