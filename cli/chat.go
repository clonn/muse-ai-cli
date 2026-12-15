package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
)

func sendChat(ctx context.Context, message string) error {
	if strings.TrimSpace(message) == "" || len(message) > 1<<20 {
		return failure("invalid_arguments", "Enter a message up to 1 MiB.")
	}
	s, err := auth(ctx, "login")
	if err != nil {
		return err
	}
	cmd := exec.CommandContext(ctx, helper(), "browser", "send", s.Browser)
	cmd.Stdin = strings.NewReader(message)
	output, err := cmd.Output()
	var result struct{ State string }
	if err == nil && json.Unmarshal(output, &result) == nil {
		switch result.State {
		case "submitted":
			fmt.Println("Submitted in Muse. Read the reply in your browser.")
			return nil
		case "draft":
			return failure("chat_draft", "The Muse composer already contains a draft. Review it in your browser.")
		case "unavailable":
			return failure("chat_unavailable", "Select one Muse chat with an empty, editable message box in your browser.")
		}
	}
	return failure("chat_unconfirmed", "Could not confirm submission. Check the Muse chat and draft before retrying.")
}
