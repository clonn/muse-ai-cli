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
	err = submitChat(ctx, s.Browser, message, "")
	if err == nil {
		fmt.Println("Submitted in Muse. Read the reply in your browser.")
	}
	return err
}
func submitChat(ctx context.Context, browser, message, token string) error {
	args := []string{"browser", "send", browser}
	if token != "" {
		args = []string{"browser", "send-image", browser, token}
	}
	cmd := exec.CommandContext(ctx, helper(), args...)
	cmd.Stdin = strings.NewReader(message)
	output, err := cmd.Output()
	var result struct{ State string }
	if err == nil && json.Unmarshal(output, &result) == nil {
		switch result.State {
		case "submitted":
			return nil
		case "image_unconfirmed":
			return failure("chat_unconfirmed", "Image attachment could not be verified. Check the browser draft and clipboard before retrying.")
		case "draft":
			return failure("chat_draft", "The Muse composer already contains a draft. Review it in your browser.")
		case "unavailable":
			return failure("chat_unavailable", "Select one Muse chat with an empty, editable message box in your browser.")
		}
	}
	return failure("chat_unconfirmed", "Could not confirm submission. Check the Muse chat and draft before retrying.")
}
