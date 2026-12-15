package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const version = "0.4.0"
const help = `muse-ai [--yolo]               interactive browser chat (--yolo sends on Enter)
muse-ai "YOUR QUESTION"
muse-ai [--timeout SECONDS] [--report-errors] COMMAND
  login | logout                sign in or out at https://muse.ai/
  api login | api logout        connect or forget the Model API key
  prompt [--key-file FILE] "QUESTION" | prompt -   (Model API)
  video assemble --output FILE.avi [--seconds 2] FRAME.png ...
  image generate --output FILE.png [--key-file FILE] "PROMPT"
  auth status | login | logout | forget
  data clear
  doctor [--report]
  app list
  window list [--pid PID]
  window capture WINDOW_ID OUTPUT.png
  ui tree PID
  ui press PID SNAPSHOT ELEMENT_PATH
  ui set PID SNAPSHOT ELEMENT_PATH TEXT
  mcp                         start the stdio MCP server
  --version | --help
macOS also supports app open, access, calendar, reminders, contacts, editor,
markdown, inspect and features. Use muse-ai help native for command forms.`

type fields = map[string]any
type session struct {
	Browser  string `json:"browser"`
	State    string `json:"state,omitempty"`
	Last     string `json:"last_verified_at,omitempty"`
	Verified bool   `json:"verified_now"`
}
type cliError struct{ code, detail string }

func (e cliError) Error() string     { return e.detail }
func failure(code, msg string) error { return cliError{code, msg} }
func stateDir() (string, error) {
	p, e := os.UserConfigDir()
	return filepath.Join(p, "muse-ai-cli"), e
}
func load(name string, value any) error {
	p, e := stateDir()
	if e != nil {
		return e
	}
	b, e := os.ReadFile(filepath.Join(p, name))
	if e != nil {
		return e
	}
	return json.Unmarshal(b, value)
}
func save(name string, v any) error {
	p, e := stateDir()
	if e != nil {
		return e
	}
	if e = os.MkdirAll(p, 0700); e != nil {
		return e
	}
	f, e := os.CreateTemp(p, ".pending-")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	e = json.NewEncoder(f).Encode(v)
	ce := f.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	return os.Rename(f.Name(), filepath.Join(p, name))
}
func remove(names ...string) error {
	p, e := stateDir()
	if e != nil {
		return e
	}
	for _, n := range names {
		e = os.Remove(filepath.Join(p, n))
		if e != nil && !errors.Is(e, os.ErrNotExist) {
			return e
		}
	}
	return nil
}
func write(v any) error { return json.NewEncoder(os.Stdout).Encode(v) }
func helper() string {
	p, _ := os.Executable()
	if real, e := filepath.EvalSymlinks(p); e == nil {
		p = real
	}
	n := "muse-ai-native-" + version
	if runtime.GOOS == "windows" {
		n += ".exe"
	}
	return filepath.Join(filepath.Dir(p), n)
}
func native(ctx context.Context, v any, args ...string) error {
	b, e := exec.CommandContext(ctx, helper(), args...).Output()
	if e != nil {
		return failure("native_unavailable", "Native helper failed. Reinstall the matching release and run muse-ai doctor.")
	}
	if e = json.Unmarshal(b, v); e != nil {
		return failure("native_response", "Native helper returned an unreadable response.")
	}
	return nil
}
func passthrough(args []string) error {
	cmd := exec.Command(helper(), args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if e := cmd.Run(); e != nil {
		return failure("desktop_command_failed", "Desktop command failed. See the local message above.")
	}
	return nil
}
func probe(ctx context.Context) (session, error) {
	var saved, s session
	_ = load("session.json", &saved)
	e := native(ctx, &s, "browser", "probe", saved.Browser)
	s.Last = saved.Last
	s.Verified = s.State == "signed_in"
	return s, e
}
func auth(ctx context.Context, action string) (session, error) {
	s, e := probe(ctx)
	if e != nil || action == "status" {
		return s, e
	}
	want := "signed_in"
	if action == "logout" {
		want = "signed_out"
	}
	if s.State == "browser_unavailable" {
		return s, failure("browser_unavailable", "Enable Safari, Edge or Chrome, then run muse-ai login.")
	}
	if s.State != want {
		if s.State == "no_visible_muse_tab" || s.State == "accessibility_required" {
			var out fields
			if e = native(ctx, &out, "browser", "open", s.Browser); e != nil {
				return s, e
			}
		}
		if s.State == "accessibility_required" {
			return s, failure(s.State, "Enable Accessibility for the terminal under System Settings > Privacy & Security, then run muse-ai login.")
		}
		if action == "logout" {
			fmt.Fprintln(os.Stderr, "Choose Log out on muse.ai, then keep its signed-out page visible.")
		} else {
			fmt.Fprintln(os.Stderr, "Complete sign-in on muse.ai and keep the chat tab visible.")
		}
		for s.State != want {
			select {
			case <-ctx.Done():
				return s, failure("auth_timeout", "Could not verify the expected Muse page. Keep the correct browser tab visible and retry.")
			case <-time.After(time.Second):
			}
			s, e = probe(ctx)
			if e != nil {
				return s, e
			}
		}
	}
	if action == "logout" {
		s.Last = ""
		e = remove("session.json")
	} else {
		s.Last = time.Now().UTC().Format(time.RFC3339)
		e = save("session.json", fields{"browser": s.Browser, "last_verified_at": s.Last})
	}
	return s, e
}
func doctor(ctx context.Context) fields {
	info := fields{"version": version, "os": runtime.GOOS, "arch": runtime.GOARCH, "mcp": "stdio"}
	var local fields
	if e := native(ctx, &local, "doctor"); e == nil {
		for k, v := range local {
			info[k] = v
		}
		info["native_helper"] = "ready"
	} else {
		info["native_helper"] = "unavailable"
	}
	s, e := probe(ctx)
	if e == nil {
		info["auth"] = s.State
	} else {
		info["auth"] = "probe_failed"
	}
	var prev struct{ Code string }
	if load("error.json", &prev) == nil {
		info["last_error"] = validFault(prev.Code)
	}
	return info
}
func run(args []string, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	if len(args) == 0 || (len(args) == 1 && args[0] == "--yolo") {
		return interactive(timeout, len(args) == 1)
	}
	switch args[0] {
	case "prompt":
		return printAnswer(ctx, args[1:])
	case "app", "window", "ui", "access", "calendar", "reminders", "contacts", "editor", "markdown", "inspect", "features":
		if _, e := auth(ctx, "login"); e != nil {
			return e
		}
		return passthrough(args)
	case "api", "login", "logout", "version", "--version", "help", "-h", "--help", "video", "image", "auth", "data", "doctor", "mcp":
		// Built-in commands take precedence over free text.
	default:
		if strings.HasPrefix(args[0], "-") {
			return failure("invalid_arguments", "Unknown option. Run muse-ai --help.")
		}
		return sendChat(ctx, strings.Join(args, " "))
	}
	if len(args) >= 2 && args[0] == "video" && args[1] == "assemble" {
		receipt, e := assemble(args[2:])
		if e != nil {
			return e
		}
		return write(receipt)
	}
	if len(args) == 3 && args[0] == "image" && args[1] == "generate" && args[2] == "--help" {
		fmt.Println(`muse-ai image generate --output FILE.png [--size WIDTHxHEIGHT] [--key-file FILE] "PROMPT"`)
		return nil
	}
	if len(args) >= 2 && args[0] == "image" && args[1] == "generate" {
		return imageCommand(ctx, args[2:])
	}
	command := strings.Join(args, " ")
	switch command {
	case "api login":
		return login(timeout)
	case "api logout":
		if e := remove(loginFile); e != nil {
			return e
		}
		fmt.Println("Removed the CLI-saved Model API key. Environment variables and manually supplied key files are managed separately.")
		return nil
	case "--version", "version":
		fmt.Println("muse-ai " + version)
		return nil
	case "--help", "help", "-h":
		fmt.Println(help)
		return nil
	case "help native":
		if runtime.GOOS == "darwin" {
			return passthrough([]string{"--help"})
		}
		fmt.Println(help)
		return nil
	case "auth forget":
		if e := remove("session.json"); e != nil {
			return e
		}
		return write(fields{"forgotten": true})
	case "data clear":
		if e := remove("session.json", "error.json", "reported.json", loginFile); e != nil {
			return e
		}
		return write(fields{"local_data_cleared": true})
	case "login", "logout", "auth status", "auth login", "auth logout":
		s, e := auth(ctx, args[len(args)-1])
		if e != nil {
			return e
		}
		return write(s)
	case "doctor", "doctor --report":
		info := doctor(ctx)
		if len(args) > 1 {
			code, _ := info["last_error"].(string)
			if code == "" {
				code = "diagnostic_report"
			}
			info["report"] = report(code, false)
		}
		return write(info)
	case "mcp":
		return serveMCP()
	}
	return failure("invalid_arguments", "Unknown command or arguments. Run muse-ai --help.")
}
func main() {
	args := os.Args[1:]
	timeout := 180 * time.Second
	reportErrors := false
	for len(args) > 0 {
		if args[0] == "--report-errors" {
			reportErrors = true
			args = args[1:]
			continue
		}
		if args[0] == "--timeout" {
			if len(args) < 2 {
				fmt.Fprintln(os.Stderr, "--timeout requires seconds (1–900).")
				os.Exit(2)
			}
			d, e := time.ParseDuration(args[1] + "s")
			if e != nil || d < time.Second || d > 900*time.Second {
				fmt.Fprintln(os.Stderr, "--timeout requires 1–900 seconds.")
				os.Exit(2)
			}
			timeout = d
			args = args[2:]
			continue
		}
		break
	}
	if e := run(args, timeout); e != nil {
		code := "local_error"
		var ce cliError
		if errors.As(e, &ce) {
			code = ce.code
		}
		_ = save("error.json", fields{"code": code})
		fmt.Fprintln(os.Stderr, "muse-ai:", e)
		if reportErrors {
			out, _ := json.Marshal(report(code, true))
			fmt.Fprintln(os.Stderr, string(out))
		}
		os.Exit(1)
	}
}
