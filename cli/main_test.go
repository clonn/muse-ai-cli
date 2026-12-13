package main

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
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

type issueTransport struct{ t *testing.T }

func (tr issueTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.URL.String() != "https://api.github.com/repos/clonn/muse-ai-cli/issues" || req.Method != "POST" {
		tr.t.Fatal("unexpected issue destination")
	}
	body, err := io.ReadAll(req.Body)
	if err != nil || strings.Contains(string(body), "sensitive-marker") || strings.Contains(string(body), "test-token") {
		tr.t.Fatal("issue body contained untrusted data")
	}
	return &http.Response{StatusCode: 201, Body: io.NopCloser(strings.NewReader(`{"number":12}`))}, nil
}
func TestSanitizedIssue(t *testing.T) {
	dir := t.TempDir()
	for _, k := range []string{"HOME", "AppData", "XDG_CONFIG_HOME"} {
		t.Setenv(k, dir)
	}
	t.Setenv("GH_TOKEN", "test-token")
	original := http.DefaultClient
	http.DefaultClient = &http.Client{Transport: issueTransport{t: t}}
	defer func() { http.DefaultClient = original }()
	if report("sensitive-marker", true)["status"] != "created" {
		t.Fatal("missing issue receipt")
	}
	if report("sensitive-marker", true)["status"] != "previously_reported" {
		t.Fatal("repeated issue")
	}
}
