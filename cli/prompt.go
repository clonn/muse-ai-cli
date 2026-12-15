package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

func printAnswer(ctx context.Context, args []string) error {
	answer, err := prompt(ctx, args, modelClient())
	if err != nil {
		return err
	}
	fmt.Println(answer)
	return nil
}

func prompt(ctx context.Context, args []string, client *http.Client) (string, error) {
	flags := flag.NewFlagSet("prompt", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	file := flags.String("key-file", "", "private project key file")
	if flags.Parse(args) != nil || flags.NArg() != 1 {
		return "", failure("invalid_arguments", `Usage: muse-ai prompt [--key-file FILE] "YOUR QUESTION"`)
	}
	input := flags.Arg(0)
	if input == "-" {
		b, e := io.ReadAll(io.LimitReader(os.Stdin, (1<<20)+1))
		if e != nil || len(b) > 1<<20 {
			return "", failure("invalid_arguments", "Prompt exceeds 1 MiB or cannot be read.")
		}
		input = string(b)
	}
	if strings.TrimSpace(input) == "" {
		return "", failure("invalid_arguments", "Enter a question or pipe text to muse-ai prompt -.")
	}
	key, e := modelKey(*file)
	if e != nil {
		return "", e
	}
	payload, _ := json.Marshal(fields{"model": "muse-spark-1.3", "messages": []fields{{"role": "user", "content": input}}})
	req, e := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.meta.ai/v1/chat/completions", bytes.NewReader(payload))
	if e != nil {
		return "", e
	}
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Content-Type", "application/json")
	res, e := client.Do(req)
	if e != nil {
		return "", failure("prompt_service", "Could not reach the Meta Model API.")
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return "", failure("prompt_service", fmt.Sprintf("Meta Model API returned HTTP %d. Check your project key and limits.", res.StatusCode))
	}
	var reply struct {
		Choices []struct{ Message struct{ Content string } }
	}
	b, e := io.ReadAll(io.LimitReader(res.Body, (8<<20)+1))
	if e != nil || len(b) > 8<<20 || json.Unmarshal(b, &reply) != nil || len(reply.Choices) == 0 || reply.Choices[0].Message.Content == "" {
		return "", failure("prompt_service", "Meta returned no text answer.")
	}
	return reply.Choices[0].Message.Content, nil
}
func modelClient() *http.Client {
	return &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}
