<p align="center">
  <a href="https://www.sinnon.net"><img src=".github/logo.svg" width="84" height="84" alt="SINNON.NET AGI"></a>
</p>

<h1 align="center">My module</h1>

<p align="center"><b>Give your AGI new abilities in Go: one small binary, standard library only. Write a tool, and the agent can use it.</b></p>

<p align="center">
  <a href="../../actions/workflows/ci.yml"><img src="../../actions/workflows/ci.yml/badge.svg" alt="Tests"></a>
  <img src="https://img.shields.io/badge/go-1.22%2B-00ADD8?logo=go&logoColor=white" alt="Go">
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-blue" alt="MIT license"></a>
  <a href="https://www.sinnon.net"><img src="https://img.shields.io/badge/for-SINNON.NET%20AGI-1f5fbf?logo=data:image/svg%2bxml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHZpZXdCb3g9IjAgMCAyNiAyNiI+PGRlZnM+PHJhZGlhbEdyYWRpZW50IGlkPSJjb3JlIiBjeD0iNTAlIiBjeT0iNTAlIiByPSI1MCUiPjxzdG9wIG9mZnNldD0iMCIgc3RvcC1jb2xvcj0iI2ZmZmZmZiIvPjxzdG9wIG9mZnNldD0iLjM1IiBzdG9wLWNvbG9yPSIjOWZkMGZmIi8+PHN0b3Agb2Zmc2V0PSIxIiBzdG9wLWNvbG9yPSIjNGQ5ZmZmIiBzdG9wLW9wYWNpdHk9IjAiLz48L3JhZGlhbEdyYWRpZW50PjwvZGVmcz48cGF0aCBmaWxsPSIjZTlmMWZmIiBzdHJva2U9IiMwMDAwMDAzZCIgc3Ryb2tlLXdpZHRoPSIuMzUiIHN0cm9rZS1saW5lam9pbj0icm91bmQiIGQ9Ik0xMyAuMyAyNCA2LjY1IDEzIDEzIDIgNi42NVoiLz48cGF0aCBmaWxsPSIjMGExNDI2IiBkPSJNMiAxOS4zNSAxMyAyNS43IDEzIDEzIDIgNi42NVoiLz48cGF0aCBmaWxsPSIjMWY1ZmJmIiBkPSJNMjQgMTkuMzUgMTMgMjUuNyAxMyAxMyAyNCA2LjY1WiIvPjxwYXRoIGZpbGw9Im5vbmUiIHN0cm9rZT0iIzRkOWZmZiIgc3Ryb2tlLXdpZHRoPSIuNyIgZD0iTTQuMiA5LjZ2Ni44TTYuNiAxMXY2LjhNOC45IDEyLjR2Ni44TTE3LjEgMTIuNHY2LjhNMTkuNCAxMXY2LjhNMjEuOCA5LjZ2Ni44IiBvcGFjaXR5PSIuNTUiLz48Y2lyY2xlIGN4PSIxMyIgY3k9IjEzIiByPSI1IiBmaWxsPSJ1cmwoI2NvcmUpIi8+PGNpcmNsZSBjeD0iMTMiIGN5PSIxMyIgcj0iMS42IiBmaWxsPSIjZmZmIi8+PC9zdmc+Cg==" alt="For SINNON.NET AGI"></a>
</p>

<p align="center">
  <a href="https://www.sinnon.net"><b>sinnon.net</b></a> ·
  <a href="https://www.sinnon.net/support">Request a module or a feature</a> ·
  <a href="https://www.sinnon.net/support">Something does not work</a>
</p>

A custom module for SINNON.NET AGI in Go, with the standard library only.
It gives the agent three tools: `get_time`, `save_note` and `list_notes`.
Change them into your own.

The code is a small teaching template: each part has one job, and adding a
tool means adding one file and one line.

Needs Go 1.22 or newer. The AGI builds it with `go build -o bin/ .` and
runs `bin/agimodule`.

## Quick start

In the AGI: **Modules → + → Make a new module…**, pick Go. The AGI makes
your module from this template, ready to change.

Or on GitHub: **Use this template** to make your own repository, clone it,
then in the AGI **Modules → + → Get a module… → A folder on this PC**,
choose the folder and tick **I am making it**, so the AGI runs it from
there while you edit it. **Add and approve** builds and starts it.

After a change to the code, press **Rebuild** on its page. A change to
`module.json` waits for your approval again.

## Layout

```
main.go                            composition root: makes the parts and connects them
module.json                        what the AGI reads: id, name, setup, run
internal/config/config.go          the environment (AGI_MODULE_*) -> a Config value
internal/auth/auth.go              checks the key: Authorization: Bearer <key>
internal/mcp/server.go             MCP / JSON-RPC: initialize, ping, tools/list, tools/call, batches
internal/httpserver/httpserver.go  HTTP: GET /health, POST /mcp (key check, status codes)
internal/tools/tool.go             the Tool interface every tool implements
internal/tools/registry.go         the list of tools, found by name
internal/tools/get_time.go         tool: the date and time
internal/tools/save_note.go        tool: keep a note
internal/tools/list_notes.go       tool: the notes so far
internal/notes/notes.go            the notes Store interface, and a file that keeps them
internal/clock/clock.go            the Clock interface, and the PC's clock
```

Each part only knows the small interfaces it needs (`Tool`, `notes.Store`,
`clock.Clock`, the registry, the MCP handler, the key check). Only
`main.go` picks the real ones, so tests can give fakes. To keep notes
somewhere else (a database, a web service), write another `notes.Store`:
the tools do not change. You should not need to change `internal/mcp` or
`internal/httpserver` to add a tool.

`version` in `main.go` must stay the same as `version` in `module.json`.
Settings the person fills in arrive as `AGI_SETTING_<KEY>`: add a field to
`Config` and read it in `config.Load` for each one your module has.

## Add a tool

1. Write a new file in `internal/tools`, say `weather.go`, with a type that
   implements `Tool`:

   ```go
   package tools

   type Weather struct{}

   func NewWeather() *Weather { return &Weather{} }

   func (*Weather) Name() string        { return "weather" }
   func (*Weather) Description() string { return "The weather in a city today." }
   func (*Weather) ReadOnly() bool      { return true }
   func (*Weather) InputSchema() map[string]any {
   	return map[string]any{
   		"type":       "object",
   		"properties": map[string]any{"city": map[string]any{"type": "string", "description": "the city, like Helsinki"}},
   		"required":   []string{"city"},
   	}
   }

   func (*Weather) Call(args Args) (string, error) {
   	city, _ := args["city"].(string)
   	return "Sunny in " + city + ".", nil
   }
   ```

2. Register it in `main.go`, in `tools.NewRegistry(...)`:

   ```go
   tools.NewWeather(),
   ```

Nothing else changes. If your tool needs something (a store, a clock, an
HTTP client, a setting), take it in its `New…` function and pass it in
`main.go`.

The agent reads `Name()`, `Description()` and `InputSchema()` (a JSON
schema of type `"object"`) to decide when and how to use the tool.
Mark it honestly: `ReadOnly()` true when it only looks (the agent uses it
freely), false when it changes something (it follows the person's autonomy
setting). Return an `error` to report a failure, with a sentence the agent
can act on. Keep files in `AGI_MODULE_DATA` (`cfg.DataDir`), not next to
the code.

## Test it

```
go test ./...
agi module check -setup .
```

`go test` runs the unit tests. `agi module check` (the AGI's own program)
builds the module, starts it as the AGI does and tries everything; it exits
1 when something fails, so you can put it in CI.

To run it by hand:

```
go build -o bin/ .
set AGI_MODULE_PORT=47450
set AGI_MODULE_KEY=test
bin\agimodule
curl http://127.0.0.1:47450/health
```

Without `AGI_MODULE_KEY`, `/mcp` answers no one (401). The other variables
have fallbacks, so the module runs by hand; it always listens on 127.0.0.1
and writes one line per request to its log. The key check compares in
constant time, so its speed does not give the key away.

## The contract in brief

- The AGI starts it with `AGI_MODULE_ID`, `AGI_MODULE_PORT` (listen on
  127.0.0.1), `AGI_MODULE_KEY`, `AGI_MODULE_DATA` (its data folder),
  `AGI_MODULE_DIR`, `AGI_URL` and `AGI_SETTING_<KEY>` for each setting.
- `GET /health` (no key) answers
  `{"ok": true, "module": "<AGI_MODULE_ID>", "version": "..."}`.
- `POST /mcp` with `Authorization: Bearer <key>` (anything else: 401) is
  MCP over HTTP, JSON-RPC 2.0: `initialize`, `notifications/*` (202, no
  body), `ping`, `tools/list`, `tools/call`, and batches.
- A tool failure is a result with `"isError": true`; an unknown method is
  error -32601, an unknown tool -32602, bad JSON -32700 with HTTP 400.
- Its tools reach the agent as `my-module__<tool>`.

The whole contract: [SINNON.NET AGI module docs](https://github.com/VitaliKirpuChroma).

## License

MIT, see [LICENSE](LICENSE).

## Requests and help

- A module you wish your AGI had, or something this one should do:
  [request it](https://www.sinnon.net/support).
- Something does not work: [tell us](https://www.sinnon.net/support),
  with what `agi module check` says.
- SINNON.NET AGI itself: [sinnon.net](https://www.sinnon.net).
