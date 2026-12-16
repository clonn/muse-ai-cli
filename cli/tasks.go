package main

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"strings"
)

const taskHelp = `  permissions [open]            local desktop permissions
  devices [open]                local device and Muse browser state
  files [list [DIR] | open]     local directory entries, no upload
  connectors [list | open]      ask Muse about available connectors
  calls [list | prepare TEXT]   ask Muse about calls or draft a script
  appointments [list | search TEXT]  ask Muse about bookings or availability
  appointments calendar FROM_ISO TO_ISO  read local Mac calendar
  video [edit TEXT]             ask about or edit a video already in chat
  video assemble --output FILE.avi [--seconds 2] FRAME.png ...
  For any command above, use ask TEXT to send a scoped Muse request.
  open requires running Muse.app on macOS. Add --preview immediately
  after a command to print its chat request without sending.`

type taskSpec struct {
	topic, query, action, instruction string
}

var tasks = map[string]taskSpec{
	"permissions":  {topic: "Muse permissions", query: "Explain what permissions you can verify and how to review them."},
	"devices":      {topic: "Muse devices", query: "Which linked devices can you verify? Omit identifiers."},
	"files":        {topic: "Muse files", query: "List the files already attached in this conversation."},
	"connectors":   {topic: "Muse connectors", query: "List the connected services you can verify and their read and write permissions."},
	"calls":        {"Muse calls", "Summarize recent calls available to you and their pending action items. Omit phone numbers.", "prepare", "Draft a call script only. Do not place a call."},
	"appointments": {"Muse appointments", "List upcoming confirmed appointments you can verify, with dates and time zones.", "search", "Find available appointment options and report times, time zones and sources. Do not book."},
	"video":        {"Muse video", "Describe available editing options for videos in this conversation.", "edit", "Edit the video already shared in this conversation. Keep the original and return a new copy."},
}

func taskPrompt(name string, args []string) (string, error) {
	spec := tasks[name]
	if len(args) == 0 || (len(args) == 1 && args[0] == "list" && (name == "connectors" || name == "calls" || name == "appointments")) {
		return spec.query + " Read only. If you lack access, say so. Do not infer missing data or take actions.", nil
	}
	if len(args) >= 2 {
		text := strings.TrimSpace(strings.Join(args[1:], " "))
		if text != "" && !strings.HasPrefix(text, "--") {
			switch {
			case args[0] == "ask":
				return "Regarding " + spec.topic + ", respond in the user's language.\n" + text, nil
			case spec.action != "" && args[0] == spec.action:
				return spec.instruction + "\n" + text, nil
			}
		}
	}
	return "", failure("invalid_arguments", "Run muse-ai "+name+" --help for supported actions.")
}

func taskCommand(ctx context.Context, args []string) error {
	name, rest := args[0], args[1:]
	if len(rest) == 1 && (rest[0] == "--help" || rest[0] == "-h") {
		fmt.Println(taskHelp)
		return nil
	}
	if len(rest) == 1 && rest[0] == "open" && (name == "permissions" || name == "devices" || name == "files" || name == "connectors") {
		if runtime.GOOS != "darwin" {
			return failure("unsupported_platform", "Opening Muse.app settings requires macOS.")
		}
		return passthrough([]string{"muse-settings", name})
	}
	switch name {
	case "permissions":
		if len(rest) == 0 {
			var grants fields
			if err := native(ctx, &grants, "doctor"); err != nil {
				return err
			}
			delete(grants, "requires_muse_app_for_desktop_commands")
			return write(fields{"scope": "local_desktop", "os": runtime.GOOS, "permissions": grants})
		}
	case "devices":
		if len(rest) == 0 {
			s, err := probe(ctx)
			if err != nil {
				return err
			}
			return write(fields{"scope": "local_device", "os": runtime.GOOS, "arch": runtime.GOARCH, "browser": s.Browser, "state": s.State})
		}
	case "files":
		if len(rest) == 0 || (rest[0] == "list" && len(rest) <= 2) {
			path := "."
			if len(rest) == 2 {
				path = rest[1]
			}
			entries, err := os.ReadDir(path)
			if err != nil {
				return err
			}
			items := make([]fields, 0, len(entries))
			for _, entry := range entries {
				kind := "file"
				switch {
				case entry.IsDir():
					kind = "directory"
				case entry.Type()&os.ModeSymlink != 0:
					kind = "symlink"
				case !entry.Type().IsRegular():
					kind = "other"
				}
				items = append(items, fields{"name": entry.Name(), "type": kind})
			}
			return write(fields{"scope": "local_directory", "entries": items})
		}
	case "appointments":
		if len(rest) == 3 && rest[0] == "calendar" {
			if runtime.GOOS != "darwin" {
				return failure("unsupported_platform", "Local calendar access requires macOS.")
			}
			return passthrough([]string{"calendar", "list", rest[1], rest[2]})
		}
	case "video":
		if len(rest) > 0 && rest[0] == "assemble" {
			receipt, err := assemble(rest[1:])
			if err != nil {
				return err
			}
			return write(receipt)
		}
	}
	preview := len(rest) > 0 && rest[0] == "--preview"
	if preview {
		rest = rest[1:]
	}
	if len(rest) == 0 && (name == "files" || name == "permissions" || name == "devices") {
		return failure("invalid_arguments", "Use --preview ask TEXT for chat.")
	}
	prompt, err := taskPrompt(name, rest)
	if err != nil {
		return err
	}
	if preview {
		return write(fields{"prompt": prompt, "submitted": false})
	}
	return sendChat(ctx, prompt)
}
