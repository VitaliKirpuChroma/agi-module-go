// Package tools holds the module's tools: what the agent can do with it.
// Every tool is a type that implements Tool, in a file of its own; to add
// one, write a file like get_time.go and register it in main.go.
package tools

type Args = map[string]any

type Tool interface {
	Name() string
	Description() string
	InputSchema() map[string]any
	ReadOnly() bool
	Call(args Args) (string, error)
}

func noArgs() map[string]any {
	return map[string]any{"type": "object", "properties": map[string]any{}}
}
