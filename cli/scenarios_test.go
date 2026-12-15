package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"image"
	"image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestPrompt(t *testing.T) {
	t.Setenv("MODEL_API_KEY", "test-key")
	client := &http.Client{Transport: imageTransport(func(r *http.Request) (*http.Response, error) {
		if r.URL.String() != "https://api.meta.ai/v1/chat/completions" || r.Header.Get("Authorization") != "Bearer test-key" {
			t.Fatal("incorrect API")
		}
		var data struct {
			Model    string
			Messages []struct{ Role, Content string }
		}
		if json.NewDecoder(r.Body).Decode(&data) != nil || data.Model != "muse-spark-1.3" || len(data.Messages) != 1 || data.Messages[0].Content != "example" || data.Messages[0].Role != "user" {
			t.Fatal("incorrect prompt")
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"choices":[{"message":{"content":"response"}}]}`))}, nil
	})}
	result, e := prompt(context.Background(), []string{"example"}, client)
	if e != nil || result != "response" {
		t.Fatal("invalid answer")
	}
}
func TestVideo(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "frame.png")
	var frame bytes.Buffer
	_ = png.Encode(&frame, image.NewRGBA(image.Rect(0, 0, 5, 4)))
	if e := os.WriteFile(p, frame.Bytes(), 0600); e != nil {
		t.Fatal(e)
	}
	out := filepath.Join(dir, "clip.avi")
	args := []string{"--output", out, "--seconds", "2", p, p}
	v, e := assemble(args)
	if e != nil || v["seconds"] != uint32(4) {
		t.Fatal(v, e)
	}
	b, e := os.ReadFile(out)
	if e != nil || len(b) < 12 || string(b[:4]) != "RIFF" || string(b[8:12]) != "AVI " || int(binary.LittleEndian.Uint32(b[4:])) != len(b)-8 || !bytes.Contains(b, []byte("idx1")) {
		t.Fatal("invalid container")
	}
	if _, e := assemble(args); e == nil {
		t.Fatal("overwrote video")
	}
}

func TestDirectQuestions(t *testing.T) {
	t.Setenv("MODEL_API_KEY", "test-key")
	original := http.DefaultTransport
	defer func() { http.DefaultTransport = original }()
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"Write a short welcome for our developer group."}, "Write a short welcome for our developer group."},
		{[]string{"Write", "a", "short", "welcome."}, "Write a short welcome."},
		{[]string{"幫我寫兩句開發者社群的歡迎詞"}, "幫我寫兩句開發者社群的歡迎詞"},
		{[]string{"data clear"}, "data clear"},
		{[]string{"prompt", "doctor"}, "doctor"},
	} {
		calls := 0
		http.DefaultTransport = imageTransport(func(r *http.Request) (*http.Response, error) {
			var body struct{ Messages []struct{ Content string } }
			if json.NewDecoder(r.Body).Decode(&body) != nil || len(body.Messages) != 1 || body.Messages[0].Content != tc.want {
				t.Fatalf("wrong prompt for %q", tc.args)
			}
			calls++
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"choices":[{"message":{"content":"ok"}}]}`))}, nil
		})
		if err := run(tc.args, time.Second); err != nil || calls != 1 {
			t.Fatalf("dispatch %q: calls=%d err=%v", tc.args, calls, err)
		}
	}
	http.DefaultTransport = imageTransport(func(*http.Request) (*http.Response, error) { t.Fatal("command sent to model"); return nil, nil })
	for _, args := range [][]string{{"auth", "typo"}, {"image", "typo"}, {"--typo"}} {
		if err := run(args, time.Second); err == nil {
			t.Fatalf("invalid command accepted: %q", args)
		}
	}
	if err := run([]string{"--version"}, time.Second); err != nil {
		t.Fatal(err)
	}
}
