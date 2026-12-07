// A custom module for SINNON.NET AGI, with Go's standard library only.
// This is the composition root: it makes the concrete parts (clock, notes
// file, tools, MCP server, key check, HTTP server) and connects them.
package main

import (
	"fmt"
	"net/http"
	"os"

	"agimodule/internal/auth"
	"agimodule/internal/clock"
	"agimodule/internal/config"
	"agimodule/internal/httpserver"
	"agimodule/internal/mcp"
	"agimodule/internal/notes"
	"agimodule/internal/tools"
)

const version = "0.1.0"

func main() {
	cfg := config.Load(os.Getenv)

	clk := clock.System{}
	store := notes.NewFileStore(cfg.DataDir)

	registry := tools.NewRegistry(
		tools.NewGetTime(clk),
		tools.NewSaveNote(store, clk),
		tools.NewListNotes(store),
	)

	server := mcp.NewServer(cfg.ID, version, registry)
	handler := httpserver.New(
		httpserver.Info{ID: cfg.ID, Version: version},
		server,
		auth.NewBearerKey(cfg.Key),
		os.Stdout,
	)

	fmt.Printf("%s %s listening on %s\n", cfg.ID, version, cfg.Addr())
	if err := http.ListenAndServe(cfg.Addr(), handler); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
