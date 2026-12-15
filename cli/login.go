package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"golang.org/x/term"
)

const keysPage = "https://dev.meta.ai/api-keys"
const loginFile = "model-login.json"

func readProjectKey() (string, error) {
	if key := strings.TrimSpace(os.Getenv("MODEL_API_KEY")); key != "" {
		return key, nil
	}
	fd := int(os.Stdin.Fd())
	if !term.IsTerminal(fd) {
		return "", failure("image_auth_required", "Run muse-ai api login in an interactive terminal, or configure MODEL_API_KEY for automation.")
	}
	fmt.Fprintln(os.Stderr, "In Meta's API keys page, sign in, choose Create API key, and copy the key.")
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("/usr/bin/open", keysPage)
	case "windows":
		cmd = exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", keysPage)
	}
	if cmd == nil || cmd.Run() != nil {
		fmt.Fprintln(os.Stderr, "Open this page in your browser:", keysPage)
	}
	fmt.Fprint(os.Stderr, "Paste the key here and press Enter (input is hidden): ")
	b, e := term.ReadPassword(fd)
	fmt.Fprintln(os.Stderr)
	if e != nil {
		return "", failure("image_auth_required", "Could not read the key from this terminal.")
	}
	return strings.TrimSpace(string(b)), nil
}

func verifyAndSaveKey(ctx context.Context, client *http.Client, key string) error {
	if key == "" || len(key) > 8192 || strings.ContainsAny(key, " \t\r\n") {
		return failure("image_auth_required", "Paste one complete Meta project key.")
	}
	req, e := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.meta.ai/v1/models", nil)
	if e != nil {
		return e
	}
	req.Header.Set("Authorization", "Bearer "+key)
	res, e := client.Do(req)
	if e != nil {
		return failure("image_auth_required", "Could not reach the Meta Model API. Check your connection and try again.")
	}
	defer res.Body.Close()
	if res.StatusCode == 401 || res.StatusCode == 403 {
		return failure("image_auth_required", "Meta declined this key. Check that the project has Model API access and retry muse-ai api login.")
	}
	if res.StatusCode != http.StatusOK {
		return failure("image_auth_required", fmt.Sprintf("Meta returned HTTP %d while checking the key. Try again later.", res.StatusCode))
	}
	var catalog struct{ Data []json.RawMessage }
	if e = json.NewDecoder(io.LimitReader(res.Body, 2<<20)).Decode(&catalog); e != nil || catalog.Data == nil {
		return failure("image_auth_required", "Meta returned an unreadable model catalog. Try again later.")
	}
	return save(loginFile, key)
}

func login(timeout time.Duration) error {
	key, e := readProjectKey()
	if e != nil {
		return e
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	if e = verifyAndSaveKey(ctx, modelClient(), key); e != nil {
		return e
	}
	fmt.Println(`Connected to Meta. Try: muse-ai prompt "Hello!"`)
	return nil
}
