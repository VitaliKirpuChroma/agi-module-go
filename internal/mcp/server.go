// Package mcp answers MCP messages (JSON-RPC 2.0): initialize, ping,
// tools/list, tools/call and notifications, one at a time or in a batch.
// It reads tools from a Registry: adding a tool does not change it.
package mcp

import (
	"bytes"
	"encoding/json"
	"errors"

	"agimodule/internal/tools"
)

const (
	codeParse          = -32700
	codeInvalidRequest = -32600
	codeNoMethod       = -32601
	codeInvalidParams  = -32602
)

const defaultProtocol = "2025-06-18"

var ErrParse = errors.New("not JSON")

type Registry interface {
	List() []tools.Tool
	Find(name string) (tools.Tool, bool)
}

type Server struct {
	name, version string
	tools         Registry
}

func NewServer(name, version string, registry Registry) *Server {
	return &Server{name: name, version: version, tools: registry}
}

type obj = map[string]any

type request struct {
	ID     json.RawMessage `json:"id"`
	Method string          `json:"method"`
	Params json.RawMessage `json:"params"`
}

func (s *Server) Handle(body []byte) (any, error) {
	body = bytes.TrimSpace(body)
	if len(body) == 0 {
		body = []byte("{}")
	}
	if !json.Valid(body) {
		return rpcError(json.RawMessage("null"), codeParse, "not JSON"), ErrParse
	}
	if body[0] != '[' {
		if answer := s.handleOne(body); answer != nil {
			return answer, nil
		}
		return nil, nil
	}
	var batch []json.RawMessage
	_ = json.Unmarshal(body, &batch)
	answers := []any{}
	for _, m := range batch {
		if a := s.handleOne(m); a != nil {
			answers = append(answers, a)
		}
	}
	if len(answers) == 0 {
		return nil, nil
	}
	return answers, nil
}

func (s *Server) handleOne(raw json.RawMessage) any {
	var msg request
	if err := json.Unmarshal(raw, &msg); err != nil {
		return rpcError(json.RawMessage("null"), codeInvalidRequest, "not a JSON-RPC request")
	}
	if len(msg.ID) == 0 || string(msg.ID) == "null" {
		return nil
	}
	var params obj
	_ = json.Unmarshal(msg.Params, &params)
	if params == nil {
		params = obj{}
	}

	var result any
	switch msg.Method {
	case "initialize":
		result = s.initialize(params)
	case "ping":
		result = obj{}
	case "tools/list":
		result = s.listTools()
	case "tools/call":
		name, _ := params["name"].(string)
		tool, ok := s.tools.Find(name)
		if !ok {
			return rpcError(msg.ID, codeInvalidParams, "no tool "+name)
		}
		args, _ := params["arguments"].(obj)
		if args == nil {
			args = obj{}
		}
		result = callTool(tool, args)
	default:
		return rpcError(msg.ID, codeNoMethod, "no method "+msg.Method)
	}
	return obj{"jsonrpc": "2.0", "id": msg.ID, "result": result}
}

func (s *Server) initialize(params obj) obj {
	pv, _ := params["protocolVersion"].(string)
	if pv == "" {
		pv = defaultProtocol
	}
	return obj{
		"protocolVersion": pv,
		"capabilities":    obj{"tools": obj{}},
		"serverInfo":      obj{"name": s.name, "version": s.version},
	}
}

func (s *Server) listTools() obj {
	list := []obj{}
	for _, t := range s.tools.List() {
		list = append(list, obj{
			"name":        t.Name(),
			"description": t.Description(),
			"inputSchema": t.InputSchema(),
			"annotations": obj{"readOnlyHint": t.ReadOnly()},
		})
	}
	return obj{"tools": list}
}

func callTool(t tools.Tool, args tools.Args) obj {
	text, err := t.Call(args)
	if err != nil {
		return obj{"content": []obj{{"type": "text", "text": err.Error()}}, "isError": true}
	}
	return obj{"content": []obj{{"type": "text", "text": text}}}
}

func rpcError(id json.RawMessage, code int, msg string) obj {
	return obj{"jsonrpc": "2.0", "id": id, "error": obj{"code": code, "message": msg}}
}
