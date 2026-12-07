// Tests the whole module over real HTTP, on a random port, as the AGI calls it.
package httpserver

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"agimodule/internal/auth"
	"agimodule/internal/clock"
	"agimodule/internal/mcp"
	"agimodule/internal/tools"
)

func TestOverHTTP(t *testing.T) {
	registry := tools.NewRegistry(tools.NewGetTime(clock.System{}))
	handler := New(Info{ID: "test-module", Version: "0.1.0"},
		mcp.NewServer("test-module", "0.1.0", registry), auth.NewBearerKey("secret"), io.Discard)
	srv := httptest.NewServer(handler)
	defer srv.Close()
	client := &http.Client{Timeout: 5 * time.Second}

	res, err := client.Get(srv.URL + "/health")
	if err != nil {
		t.Fatal(err)
	}
	var health map[string]any
	_ = json.NewDecoder(res.Body).Decode(&health)
	res.Body.Close()
	if res.StatusCode != 200 || health["ok"] != true || health["module"] != "test-module" || health["version"] != "0.1.0" {
		t.Fatalf("health: %d %v", res.StatusCode, health)
	}

	post := func(key, body string) *http.Response {
		req, _ := http.NewRequest(http.MethodPost, srv.URL+"/mcp", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		if key != "" {
			req.Header.Set("Authorization", "Bearer "+key)
		}
		res, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		return res
	}
	list := `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`

	for _, key := range []string{"", "wrong"} {
		res := post(key, list)
		res.Body.Close()
		if res.StatusCode != http.StatusUnauthorized {
			t.Fatalf("key %q: %d, want 401", key, res.StatusCode)
		}
	}

	res = post("secret", list)
	var reply struct {
		Result struct {
			Tools []struct{ Name string } `json:"tools"`
		} `json:"result"`
	}
	_ = json.NewDecoder(res.Body).Decode(&reply)
	res.Body.Close()
	if res.StatusCode != 200 || len(reply.Result.Tools) != 1 || reply.Result.Tools[0].Name != "get_time" {
		t.Fatalf("tools/list: %d %+v", res.StatusCode, reply)
	}

	for body, want := range map[string]int{
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`: http.StatusAccepted,
		`{oops`: http.StatusBadRequest,
	} {
		res := post("secret", body)
		res.Body.Close()
		if res.StatusCode != want {
			t.Fatalf("%s: %d, want %d", body, res.StatusCode, want)
		}
	}

	res, _ = client.Get(srv.URL + "/mcp")
	res.Body.Close()
	if res.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("GET /mcp: %d", res.StatusCode)
	}
	res, _ = client.Get(srv.URL + "/nope")
	res.Body.Close()
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("/nope: %d", res.StatusCode)
	}
}
