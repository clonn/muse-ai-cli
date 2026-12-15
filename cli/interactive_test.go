package main

import (
	"context"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

func TestInteractiveDraft(t *testing.T) {
	ui := newChatUI(context.Background(), "fixture", time.Second, false)
	ui.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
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
		ui := newChatUI(context.Background(), "fixture", time.Second, true)
		_, cmd := ui.Update(key)
		if cmd == nil || ui.busy || ui.input.Value() != "" {
			t.Fatalf("paste shortcut %v was treated as input", key)
		}
	}
}
