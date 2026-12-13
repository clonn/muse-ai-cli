package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestProtocol(t *testing.T) {
	if handleRPC([]byte(`{"jsonrpc":"2.0","method":"notifications/initialized"}`)) != nil {
		t.Fatal("notification received a reply")
	}
	for _, request := range []string{`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25"}}`, `{"jsonrpc":"2.0","id":2,"method":"tools/list"}`} {
		if handleRPC([]byte(request))["result"] == nil {
			t.Fatal("missing result")
		}
	}
	if handleRPC([]byte(`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"exec"}}`))["error"] == nil {
		t.Fatal("unknown tool accepted")
	}
}
func TestOwnedState(t *testing.T) {
	dir := t.TempDir()
	for _, k := range []string{"HOME", "AppData", "XDG_CONFIG_HOME"} {
		t.Setenv(k, dir)
	}
	if e := save("session.json", fields{"browser": "sample"}); e != nil {
		t.Fatal(e)
	}
	var saved session
	if load("session.json", &saved) != nil || saved.Browser != "sample" || saved.Verified {
		t.Fatal("invalid receipt")
	}
	p, _ := stateDir()
	other := filepath.Join(p, "other.txt")
	if e := os.WriteFile(other, []byte("keep"), 0600); e != nil {
		t.Fatal(e)
	}
	if e := remove("session.json"); e != nil {
		t.Fatal(e)
	}
	if _, e := os.Stat(other); e != nil {
		t.Fatal(e)
	}
	if validFault("/private/file") != "local_error" {
		t.Fatal("unsafe report")
	}
}
