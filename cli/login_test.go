package main

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestLoginOnlyRemembersVerifiedKey(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"HOME", "USERPROFILE", "APPDATA", "XDG_CONFIG_HOME"} {
		t.Setenv(name, root)
	}
	t.Setenv("MODEL_API_KEY", "")
	for _, test := range []struct {
		code      int
		body, key string
		ok        bool
	}{{200, `{"data":[]}`, "fixture-valid", true}, {401, "{}", "fixture-rejected", false}, {200, "{}", "fixture-malformed", false}} {
		client := &http.Client{Transport: imageTransport(func(r *http.Request) (*http.Response, error) {
			if r.Method != "GET" || r.URL.String() != "https://api.meta.ai/v1/models" || r.Header.Get("Authorization") != "Bearer "+test.key {
				t.Fatal("incorrect verification request")
			}
			return &http.Response{StatusCode: test.code, Body: io.NopCloser(strings.NewReader(test.body))}, nil
		})}
		err := verifyAndSaveKey(context.Background(), client, test.key)
		if (err == nil) != test.ok {
			t.Fatal("unexpected verification result")
		}
		got, err := modelKey("")
		if err != nil || got != "fixture-valid" {
			t.Fatal("verified credential was lost")
		}
	}
	if e := run([]string{"api", "logout"}, 0); e != nil {
		t.Fatal(e)
	}
	if _, e := modelKey(""); e == nil {
		t.Fatal("logout retained key")
	}
}
