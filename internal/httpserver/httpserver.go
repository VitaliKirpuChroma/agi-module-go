// Package httpserver is the module's HTTP side: GET /health (no key) and
// POST /mcp (key checked, then handed to the MCP handler).
package httpserver

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type MCPHandler interface {
	Handle(body []byte) (any, error)
}

type Authenticator interface {
	Allow(authorization string) bool
}

type Info struct {
	ID      string
	Version string
}

const maxBody = 16 << 20

type obj = map[string]any

func New(info Info, mcp MCPHandler, auth Authenticator, log io.Writer) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		code := http.StatusNotFound
		switch r.URL.Path {
		case "/health":
			code = http.StatusOK
			send(w, code, obj{"ok": true, "module": info.ID, "version": info.Version})
		case "/mcp":
			code = serveMCP(w, r, mcp, auth)
		default:
			send(w, code, obj{"error": "not found"})
		}
		fmt.Fprintf(log, "%s %s %d\n", r.Method, r.URL.Path, code)
	})
}

func serveMCP(w http.ResponseWriter, r *http.Request, mcp MCPHandler, auth Authenticator) int {
	if r.Method != http.MethodPost {
		return send(w, http.StatusMethodNotAllowed, obj{"error": "POST only"})
	}
	if !auth.Allow(r.Header.Get("Authorization")) {
		return send(w, http.StatusUnauthorized,
			obj{"error": "send the module's key: Authorization: Bearer <AGI_MODULE_KEY>"})
	}
	body, _ := io.ReadAll(io.LimitReader(r.Body, maxBody))
	reply, err := mcp.Handle(body)
	switch {
	case err != nil:
		return send(w, http.StatusBadRequest, reply)
	case reply == nil:
		return send(w, http.StatusAccepted, nil)
	default:
		return send(w, http.StatusOK, reply)
	}
}

func send(w http.ResponseWriter, code int, body any) int {
	if body == nil {
		w.WriteHeader(code)
		return code
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(body)
	return code
}
