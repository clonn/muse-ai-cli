package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"time"
)

const repoURL = "https://github.com/clonn/muse-ai-cli"

func validFault(code string) string {
	switch code {
	case "chat_unconfirmed", "chat_draft", "chat_unavailable", "prompt_service", "video_input", "video_output", "image_auth_required", "image_key_file", "image_response", "image_output", "image_network", "image_service", "native_unavailable", "native_response", "browser_unavailable", "accessibility_required", "auth_timeout", "desktop_command_failed", "invalid_arguments", "diagnostic_report":
		return code
	}
	return "local_error"
}
func report(code string, automatic bool) fields {
	code = validFault(code)
	key := version + "/" + runtime.GOOS + "/" + code
	var previous struct{ Key, URL string }
	if automatic && load("reported.json", &previous) == nil && previous.Key == key {
		return fields{"status": "previously_reported", "url": previous.URL}
	}
	title := "muse-ai " + version + " / " + code
	body := fmt.Sprintf("CLI diagnostic\n\nVersion: %s\nPlatform: %s/%s\nCode: %s\n", version, runtime.GOOS, runtime.GOARCH, code)
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	token := os.Getenv("GH_TOKEN")
	if token == "" {
		token = os.Getenv("GITHUB_TOKEN")
	}
	payload, _ := json.Marshal(fields{"title": title, "body": body})
	var issue struct{ Number int }
	if token != "" {
		req, _ := http.NewRequestWithContext(ctx, "POST", "https://api.github.com/repos/clonn/muse-ai-cli/issues", bytes.NewReader(payload))
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		if res, e := http.DefaultClient.Do(req); e == nil {
			defer res.Body.Close()
			if res.StatusCode == 201 {
				_ = json.NewDecoder(res.Body).Decode(&issue)
			}
		}
	} else if path, e := exec.LookPath("gh"); e == nil {
		c := exec.CommandContext(ctx, path, "api", "--hostname", "github.com", "--method", "POST", "repos/clonn/muse-ai-cli/issues", "--input", "-")
		c.Stdin = bytes.NewReader(payload)
		if b, e := c.Output(); e == nil {
			_ = json.Unmarshal(b, &issue)
		}
	}
	if issue.Number > 0 {
		u := repoURL + "/issues/" + strconv.Itoa(issue.Number)
		_ = save("reported.json", fields{"key": key, "url": u})
		return fields{"status": "created", "url": u}
	}
	q := url.Values{"title": {title}, "body": {body}}
	u := repoURL + "/issues/new?" + q.Encode()
	name := "/usr/bin/open"
	args := []string{u}
	if runtime.GOOS == "windows" {
		name = "rundll32.exe"
		args = []string{"url.dll,FileProtocolHandler", u}
	}
	status := "draft_url"
	if e := exec.Command(name, args...).Run(); e == nil {
		status = "draft_opened"
	}
	return fields{"status": status, "url": u}
}
