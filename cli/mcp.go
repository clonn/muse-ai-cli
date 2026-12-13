package main

import (
	"bufio"
	"context"
	"encoding/json"
	"os"
	"time"
)

type request struct {
	Version string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Params  struct {
		Protocol  string `json:"protocolVersion"`
		Name      string
		Arguments map[string]json.RawMessage
	}
}

var mcpTools = []struct{ name, description string }{
	{"doctor", "Inspect platform and desktop permissions."}, {"auth_status", "Check the visible Muse browser session."}, {"app_list", "List local apps in the signed-in desktop session."}, {"window_list", "List visible windows in the signed-in desktop session."},
}

func handleRPC(line []byte) fields {
	var r request
	out := fields{"jsonrpc": "2.0", "id": nil}
	fault := func(code int, msg string) fields { out["error"] = fields{"code": code, "message": msg}; return out }
	if !json.Valid(line) {
		return fault(-32700, "Parse error")
	}
	if json.Unmarshal(line, &r) != nil || r.Version != "2.0" || r.Method == "" {
		return fault(-32600, "Invalid request")
	}
	if r.ID == nil {
		return nil
	}
	out["id"] = r.ID
	switch r.Method {
	case "initialize":
		protocol := r.Params.Protocol
		switch protocol {
		case "2024-11-05", "2025-03-26", "2025-06-18", "2025-11-25":
		default:
			protocol = "2025-11-25"
		}
		out["result"] = fields{"protocolVersion": protocol, "capabilities": fields{"tools": fields{}}, "serverInfo": fields{"name": "muse-ai", "version": version}}
	case "ping":
		out["result"] = fields{}
	case "tools/list":
		tools := []fields{}
		for _, t := range mcpTools {
			tools = append(tools, fields{"name": t.name, "description": t.description, "inputSchema": fields{"type": "object", "properties": fields{}, "additionalProperties": false}})
		}
		out["result"] = fields{"tools": tools}
	case "tools/call":
		if len(r.Params.Arguments) != 0 {
			return fault(-32602, "Unexpected tool arguments")
		}
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		var v any
		var e error
		switch r.Params.Name {
		case "doctor":
			v = doctor(ctx)
		case "auth_status":
			v, e = probe(ctx)
		case "app_list", "window_list":
			var s session
			s, e = probe(ctx)
			if e == nil && !s.Verified {
				e = failure("auth_required", "Run muse-ai auth login in your terminal and keep the chat visible.")
			}
			if e == nil {
				kind := "app"
				if r.Params.Name == "window_list" {
					kind = "window"
				}
				e = native(ctx, &v, kind, "list")
			}
		default:
			return fault(-32602, "Unknown tool")
		}
		b, _ := json.Marshal(v)
		message := string(b)
		if e != nil {
			message = e.Error()
		}
		out["result"] = fields{"content": []fields{{"type": "text", "text": message}}, "isError": e != nil}
	default:
		return fault(-32601, "Method not found")
	}
	return out
}
func serveMCP() error {
	s := bufio.NewScanner(os.Stdin)
	s.Buffer(make([]byte, 4096), 1024*1024)
	for s.Scan() {
		if r := handleRPC(s.Bytes()); r != nil {
			if e := write(r); e != nil {
				return e
			}
		}
	}
	return s.Err()
}
