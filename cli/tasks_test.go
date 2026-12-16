package main

import (
	"context"
	tea "github.com/charmbracelet/bubbletea"
	"strings"
	"testing"
	"time"
)

func TestTaskShortcuts(t *testing.T) {
	for _, name := range []string{"permissions", "devices", "files", "connectors", "video", "calls", "appointments"} {
		m := newChatUI(context.Background(), "fixture", time.Second)
		m.yolo = false
		m.input.SetValue("/" + name)
		m.Update(tea.KeyMsg{Type: tea.KeyEnter})
		if !m.confirm || m.busy || !strings.Contains(m.input.Value(), "Read only") {
			t.Fatal(name, m.input.Value())
		}
	}
	m := newChatUI(context.Background(), "fixture", time.Second)
	m.input.SetValue("/calls dial 123")
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.busy || m.input.Value() != "/calls dial 123" {
		t.Fatal("invalid action submitted")
	}
	m.input.SetValue("/appointments search 台北 週五")
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if !m.busy || !strings.Contains(m.entries[len(m.entries)-2].text, "台北 週五") {
		t.Fatal("search not sent")
	}
	m.cancel()
}
