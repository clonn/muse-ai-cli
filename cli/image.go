package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
)

const imageEndpoint = "https://api.meta.ai/v1/images/generations"
const imageModel = "muse-image-1.0"

func modelKey(file string) (string, error) {
	if file == "" {
		if key := strings.TrimSpace(os.Getenv("MODEL_API_KEY")); key != "" {
			return key, nil
		}
		var saved string
		if err := load(loginFile, &saved); err == nil && saved != "" {
			return saved, nil
		} else if err != nil && !errors.Is(err, os.ErrNotExist) {
			return "", failure("image_key_file", "Cannot read the saved key. Run muse-ai api login to connect again.")
		}
		home, e := os.UserHomeDir()
		if e != nil {
			return "", e
		}
		file = filepath.Join(home, ".config", "muse-ai-cli", "model-api-key")
	}
	info, e := os.Stat(file)
	if e != nil {
		return "", failure("image_auth_required", "Run muse-ai api login once to connect your Meta account.")
	}
	if !info.Mode().IsRegular() || info.Size() > 8192 || (runtime.GOOS != "windows" && info.Mode().Perm()&0077 != 0) {
		return "", failure("image_key_file", "Use a private regular key file (chmod 600 on macOS).")
	}
	b, e := os.ReadFile(file)
	if e != nil {
		return "", e
	}
	key := strings.TrimSpace(string(b))
	if key == "" {
		return "", failure("image_auth_required", "The Meta Model API key file is empty.")
	}
	return key, nil
}

func generateImage(ctx context.Context, args []string, client *http.Client) (fields, error) {
	flags := flag.NewFlagSet("image generate", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	sizeHint := flags.String("size", "", "requested aspect ratio as WIDTHxHEIGHT")
	out := flags.String("output", "", "PNG output path")
	keyFile := flags.String("key-file", "", "private key file")
	if e := flags.Parse(args); e != nil || flags.NArg() != 1 || strings.TrimSpace(flags.Arg(0)) == "" || *out == "" {
		return nil, failure("invalid_arguments", `Usage: muse-ai image generate --output FILE.png [--key-file FILE] "PROMPT"`)
	}
	if !strings.EqualFold(filepath.Ext(*out), ".png") {
		return nil, failure("invalid_arguments", "Choose a .png output filename.")
	}
	if _, e := os.Lstat(*out); e == nil || !errors.Is(e, os.ErrNotExist) {
		return nil, failure("image_output", "Choose an unused output filename.")
	}
	key, e := modelKey(*keyFile)
	if e != nil {
		return nil, e
	}
	tmp, e := os.CreateTemp(filepath.Dir(*out), ".muse-image-")
	if e != nil {
		return nil, failure("image_output", "Cannot write in the output directory.")
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	params := fields{"model": imageModel, "prompt": flags.Arg(0), "n": 1, "response_format": "b64_json", "output_format": "png"}
	if *sizeHint != "" {
		if !regexp.MustCompile(`^[1-9][0-9]{0,4}x[1-9][0-9]{0,4}$`).MatchString(*sizeHint) {
			return nil, failure("invalid_arguments", "Use WIDTHxHEIGHT for --size.")
		}
		params["size"] = *sizeHint
	}
	payload, _ := json.Marshal(params)
	req, e := http.NewRequestWithContext(ctx, http.MethodPost, imageEndpoint, bytes.NewReader(payload))
	if e != nil {
		return nil, e
	}
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Content-Type", "application/json")
	res, e := client.Do(req)
	if e != nil {
		return nil, failure("image_network", "Could not confirm the image request. Check the network and project usage before retrying.")
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		code := "image_service"
		if res.StatusCode == 401 || res.StatusCode == 403 {
			code = "image_auth_required"
		}
		return nil, failure(code, fmt.Sprintf("Meta Model API returned HTTP %d. Check the project key, limits and account status.", res.StatusCode))
	}
	var reply struct {
		Data []struct {
			Image string `json:"b64_json"`
		}
	}
	const max = 48 << 20
	b, e := io.ReadAll(io.LimitReader(res.Body, max+1))
	if e != nil || len(b) > max || json.Unmarshal(b, &reply) != nil || len(reply.Data) != 1 {
		return nil, failure("image_response", "Invalid image response from Meta.")
	}
	data, e := base64.StdEncoding.DecodeString(reply.Data[0].Image)
	if e != nil {
		return nil, failure("image_response", "Invalid image encoding.")
	}
	size, e := png.DecodeConfig(bytes.NewReader(data))
	if e != nil || size.Width <= 0 || size.Height <= 0 || int64(size.Width)*int64(size.Height) > 20000000 {
		return nil, failure("image_response", "Unexpected PNG dimensions or format.")
	}
	if _, e = png.Decode(bytes.NewReader(data)); e != nil {
		return nil, failure("image_response", "The returned PNG could not be decoded.")
	}
	if _, e = tmp.Write(data); e != nil {
		return nil, e
	}
	if e = tmp.Close(); e != nil {
		return nil, e
	}
	if e = os.Link(tmp.Name(), *out); e != nil {
		return nil, failure("image_output", "Could not publish the PNG. Use an unused path on a filesystem that supports hard links.")
	}
	return fields{"model": imageModel, "path": *out, "width": size.Width, "height": size.Height, "bytes": len(data)}, nil
}
func imageCommand(ctx context.Context, args []string) error {
	client := modelClient()
	result, e := generateImage(ctx, args, client)
	if e != nil {
		return e
	}
	return write(result)
}
