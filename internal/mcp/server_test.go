package mcp

import (
	"encoding/json"
	"errors"
	"testing"

	"agimodule/internal/tools"
)

type echoTool struct{}

func (echoTool) Name() string        { return "echo" }
func (echoTool) Description() string { return "Says the text back." }
func (echoTool) InputSchema() map[string]any {
	return map[string]any{"type": "object", "properties": map[string]any{"text": map[string]any{"type": "string"}}}
}
func (echoTool) ReadOnly() bool { return true }
func (echoTool) Call(args tools.Args) (string, error) {
	if args["fail"] == true {
		return "", errors.New("it failed")
	}
	text, _ := args["text"].(string)
	return text, nil
}

func newTestServer() *Server {
	return NewServer("test-module", "1.2.3", tools.NewRegistry(echoTool{}))
}

func ask(t *testing.T, body string) any {
	t.Helper()
	reply, err := newTestServer().Handle([]byte(body))
	if err != nil {
		t.Fatalf("Handle(%s): %v", body, err)
	}
	if reply == nil {
		return nil
	}
	b, _ := json.Marshal(reply)
	var out any
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func field(v any, path ...string) any {
	for _, p := range path {
		m, _ := v.(map[string]any)
		v = m[p]
	}
	return v
}

func TestInitialize(t *testing.T) {
	r := ask(t, `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26"}}`)
	if field(r, "result", "protocolVersion") != "2025-03-26" ||
		field(r, "result", "serverInfo", "name") != "test-module" ||
		field(r, "result", "serverInfo", "version") != "1.2.3" ||
		field(r, "result", "capabilities", "tools") == nil {
		t.Fatalf("initialize: %v", r)
	}
	r = ask(t, `{"jsonrpc":"2.0","id":2,"method":"initialize"}`)
	if field(r, "result", "protocolVersion") != defaultProtocol {
		t.Fatalf("default protocol: %v", r)
	}
}

func TestPing(t *testing.T) {
	r := ask(t, `{"jsonrpc":"2.0","id":"a","method":"ping"}`)
	if field(r, "id") != "a" || field(r, "result") == nil {
		t.Fatalf("ping: %v", r)
	}
}

func TestToolsList(t *testing.T) {
	r := ask(t, `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)
	list, _ := field(r, "result", "tools").([]any)
	if len(list) != 1 {
		t.Fatalf("tools/list: %v", r)
	}
	tool := list[0]
	if field(tool, "name") != "echo" || field(tool, "description") != "Says the text back." ||
		field(tool, "inputSchema", "type") != "object" ||
		field(tool, "annotations", "readOnlyHint") != true {
		t.Fatalf("tool: %v", tool)
	}
}

func TestToolsCall(t *testing.T) {
	r := ask(t, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"echo","arguments":{"text":"hi"}}}`)
	content, _ := field(r, "result", "content").([]any)
	if len(content) != 1 || field(content[0], "type") != "text" || field(content[0], "text") != "hi" ||
		field(r, "result", "isError") != nil {
		t.Fatalf("call: %v", r)
	}
}

func TestToolFailureIsAResult(t *testing.T) {
	r := ask(t, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"echo","arguments":{"fail":true}}}`)
	content, _ := field(r, "result", "content").([]any)
	if field(r, "result", "isError") != true || len(content) != 1 || field(content[0], "text") != "it failed" {
		t.Fatalf("failure: %v", r)
	}
}

func TestUnknownTool(t *testing.T) {
	r := ask(t, `{"jsonrpc":"2.0","id":7,"method":"tools/call","params":{"name":"nope"}}`)
	if field(r, "error", "code") != float64(codeInvalidParams) || field(r, "id") != float64(7) {
		t.Fatalf("unknown tool: %v", r)
	}
}

func TestUnknownMethod(t *testing.T) {
	r := ask(t, `{"jsonrpc":"2.0","id":1,"method":"resources/list"}`)
	if field(r, "error", "code") != float64(codeNoMethod) {
		t.Fatalf("unknown method: %v", r)
	}
}

func TestNotificationGetsNoAnswer(t *testing.T) {
	if r := ask(t, `{"jsonrpc":"2.0","method":"notifications/initialized"}`); r != nil {
		t.Fatalf("notification answered: %v", r)
	}
	if r := ask(t, ``); r != nil {
		t.Fatalf("empty body answered: %v", r)
	}
}

func TestBatch(t *testing.T) {
	r := ask(t, `[
		{"jsonrpc":"2.0","id":1,"method":"ping"},
		{"jsonrpc":"2.0","method":"notifications/initialized"},
		{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"echo","arguments":{"text":"x"}}}
	]`)
	list, _ := r.([]any)
	if len(list) != 2 || field(list[0], "id") != float64(1) || field(list[1], "id") != float64(2) {
		t.Fatalf("batch: %v", r)
	}
	if r := ask(t, `[{"jsonrpc":"2.0","method":"notifications/initialized"}]`); r != nil {
		t.Fatalf("batch of notifications answered: %v", r)
	}
}

func TestBadJSON(t *testing.T) {
	reply, err := newTestServer().Handle([]byte(`{not json`))
	if !errors.Is(err, ErrParse) {
		t.Fatalf("err %v", err)
	}
	if field(reply, "error", "code") != codeParse {
		t.Fatalf("reply %v", reply)
	}
}

func TestNotARequest(t *testing.T) {
	r := ask(t, `5`)
	if field(r, "error", "code") != float64(codeInvalidRequest) {
		t.Fatalf("not a request: %v", r)
	}
}
