package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"testing"
)

type imageTransport func(*http.Request) (*http.Response, error)

func (f imageTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestImageGeneration(t *testing.T) {
	t.Setenv("MODEL_API_KEY", "test-project-key")
	var px bytes.Buffer
	if e := png.Encode(&px, image.NewRGBA(image.Rect(0, 0, 5, 4))); e != nil {
		t.Fatal(e)
	}
	for _, tt := range []struct {
		name    string
		status  int
		payload []byte
		ok      bool
	}{{"success", 200, px.Bytes(), true}, {"invalid image", 200, []byte("invalid"), false}, {"truncated image", 200, px.Bytes()[:32], false}, {"no access", 401, nil, false}} {
		t.Run(tt.name, func(t *testing.T) {
			client := &http.Client{Transport: imageTransport(func(r *http.Request) (*http.Response, error) {
				if r.URL.String() != imageEndpoint || r.Method != "POST" || r.Header.Get("Authorization") != "Bearer test-project-key" {
					t.Fatal("incorrect request")
				}
				var data fields
				if json.NewDecoder(r.Body).Decode(&data) != nil || data["model"] != imageModel || data["prompt"] != "fixture prompt" || data["output_format"] != "png" {
					t.Fatal("invalid body")
				}
				body, _ := json.Marshal(fields{"data": []fields{{"b64_json": base64.StdEncoding.EncodeToString(tt.payload)}}})
				return &http.Response{StatusCode: tt.status, Body: io.NopCloser(bytes.NewReader(body))}, nil
			})}
			path := filepath.Join(t.TempDir(), "hero.png")
			args := []string{"--output", path, "fixture prompt"}
			v, e := generateImage(context.Background(), args, client)
			if (e == nil) != tt.ok {
				t.Fatalf("unexpected outcome %v", e)
			}
			b, readErr := os.ReadFile(path)
			if tt.ok {
				if !bytes.Equal(b, px.Bytes()) || v["width"] != 5 {
					t.Fatal("invalid saved image")
				}
				if _, e = generateImage(context.Background(), args, client); e == nil {
					t.Fatal("overwrote existing image")
				}
			} else if !os.IsNotExist(readErr) {
				t.Fatal("unexpected output")
			}
		})
	}
}
