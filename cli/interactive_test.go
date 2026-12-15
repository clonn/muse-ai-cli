package main

import (
	"context"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

func TestInteractiveDraft(t *testing.T) {
	ui := newChatUI(context.Background(), "fixture", time.Second)
	ui.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	ui.input.SetValue("/yolo")
	ui.Update(tea.KeyMsg{Type: tea.KeyEnter})
	ui.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("你好\nsecond line"), Paste: true})
	if ui.input.Value() != "你好\nsecond line" || ui.busy || ui.confirm {
		t.Fatal("multiline paste submitted or altered")
	}
	ui.Update(clipboardContent{Token: "42", Width: 200, Height: 100})
	ui.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if !ui.confirm || ui.busy || ui.image.Token != "42" {
		t.Fatal("confirmation skipped")
	}
	ui.Update(tea.KeyMsg{Type: tea.KeyEsc})
	ui.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if ui.confirm || ui.image.Token != "" || ui.input.Value() == "" {
		t.Fatal("cancel lost text or retained image")
	}
	ui.input.SetValue("/yolo")
	ui.Update(tea.KeyMsg{Type: tea.KeyEnter})
	ui.Update(clipboardContent{Text: "test"})
	_, cmd := ui.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if !ui.yolo || !ui.busy || cmd == nil || ui.input.Value() != "" {
		t.Fatal("instant send failed")
	}
	ui.Update(chatResult{answer: "OK"})
	if ui.busy {
		t.Fatal("second turn blocked")
	}
}

func TestPasteShortcuts(t *testing.T) {
	for _, key := range []tea.KeyMsg{
		{Type: tea.KeyCtrlV},
		{Type: tea.KeyRunes, Runes: []rune("v"), Alt: true},
		{Type: tea.KeyRunes, Runes: []rune("√")},
	} {
		ui := newChatUI(context.Background(), "fixture", time.Second)
		_, cmd := ui.Update(key)
		if cmd == nil || ui.busy || ui.input.Value() != "" {
			t.Fatalf("paste shortcut %v was treated as input", key)
		}
	}
}

func TestPinnedComposer(t *testing.T) {
	ui := newChatUI(context.Background(), "fixture", time.Minute)
	ui.Update(tea.WindowSizeMsg{Width: 64, Height: 16})
	ui.input.SetValue("first prompt")
	_, send := ui.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if send == nil || ui.confirm || !ui.busy {
		t.Fatal("Enter should send immediately by default")
	}
	ui.Update(replyProgress("early reply"))
	ui.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("next draft")})
	check := func() string {
		t.Helper()
		view := ansi.Strip(ui.View())
		lines := strings.Split(view, "\n")
		if len(lines) != ui.height || !strings.Contains(lines[len(lines)-ui.input.Height()-1], "next draft") {
			t.Fatalf("composer moved at %dx%d: %q", ui.width, ui.height, view)
		}
		for _, line := range lines {
			if ansi.StringWidth(line) > ui.width {
				t.Fatalf("overwide line %q", line)
			}
		}
		return view
	}
	if view := check(); !strings.Contains(view, "early reply") || !strings.Contains(view, "Working") || !strings.Contains(view, "first prompt") {
		t.Fatal(view)
	}
	long := strings.Repeat("這是多行的回答\n", 40) + "latest"
	ui.Update(replyProgress(long))
	if !strings.Contains(check(), "latest") {
		t.Fatal("lost latest output")
	}
	ui.Update(tea.KeyMsg{Type: tea.KeyPgUp})
	offset := ui.history.YOffset
	ui.Update(replyProgress(long + "\nnewer"))
	if ui.history.YOffset != offset || strings.Contains(check(), "newer") {
		t.Fatal("interrupted history scroll")
	}
	ui.Update(tea.KeyMsg{Type: tea.KeyEnd})
	ui.Update(chatResult{answer: long + "\nfinal"})
	for _, size := range [][2]int{{32, 10}, {80, 25}, {18, 7}, {120, 38}} {
		ui.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		view := check()
		if !strings.Contains(view, "final") || strings.Contains(view, "early reply") {
			t.Fatal(view)
		}
	}
	if len(ui.entries) != 2 {
		t.Fatal("partial replies duplicated")
	}
}
