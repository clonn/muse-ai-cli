package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
	"unicode"

	"github.com/charmbracelet/bubbles/textarea"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"golang.org/x/term"
)

type clipboardContent struct {
	Token, Text   string
	Width, Height int
}
type chatResult struct {
	answer string
	err    error
}
type chatUI struct {
	input               textarea.Model
	browser             string
	timeout             time.Duration
	yolo, confirm, busy bool
	image               clipboardContent
	notice              string
	ctx                 context.Context
}

var accent = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("75"))

func interactive(timeout time.Duration, yolo bool) error {
	if !term.IsTerminal(int(os.Stdin.Fd())) || !term.IsTerminal(int(os.Stdout.Fd())) {
		return failure("invalid_arguments", "Open an interactive terminal or pass a quoted question to muse-ai.")
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	session, err := auth(ctx, "login")
	cancel()
	if err != nil {
		return err
	}
	lifetime, stop := context.WithCancel(context.Background())
	defer stop()
	ui := newChatUI(lifetime, session.Browser, timeout, yolo)
	_, err = tea.NewProgram(ui).Run()
	return err
}

func newChatUI(ctx context.Context, browser string, timeout time.Duration, yolo bool) *chatUI {
	input := textarea.New()
	input.ShowLineNumbers = false
	input.Prompt = "  › "
	input.Placeholder = "Ask Muse…"
	input.CharLimit = 0
	input.MaxHeight = 0
	input.SetHeight(3)
	input.Focus()
	return &chatUI{ctx: ctx, input: input, browser: browser, timeout: timeout, yolo: yolo}
}
func (m *chatUI) Init() tea.Cmd { return textarea.Blink }
func (m *chatUI) View() string {
	mode := "Confirm before sending"
	if m.yolo {
		mode = "YOLO · Enter sends"
	}
	header := accent.Render("  ›_ Muse CLI "+version) + "   " + mode
	if m.busy {
		return header + "\n  Waiting for Muse…   Ctrl+C exits\n"
	}
	if m.image.Token != "" {
		header += fmt.Sprintf("\n  Image %d × %d · keep it on the clipboard", m.image.Width, m.image.Height)
	}
	footer := "  Ctrl+V / ⌥V paste  ·  Ctrl+J newline  ·  /yolo  ·  /exit"
	if m.notice != "" {
		footer = "  " + m.notice
	}
	if m.confirm {
		footer = "  Send to the selected Muse chat?  y send · Esc edit"
	}
	return header + "\n" + m.input.View() + "\n" + footer + "\n"
}
func (m *chatUI) paste() tea.Msg {
	return m.clipboard()
}

func (m *chatUI) clipboard() clipboardContent {
	ctx, cancel := context.WithTimeout(m.ctx, 5*time.Second)
	defer cancel()
	var clip clipboardContent
	if native(ctx, &clip, "browser", "clipboard", m.browser) != nil {
		return clipboardContent{}
	}
	return clip
}
func (m *chatUI) send() tea.Cmd {
	message := strings.TrimSpace(m.input.Value())
	token := m.image.Token
	m.confirm = false
	m.busy = true
	m.input.Reset()
	m.image = clipboardContent{}
	return tea.Sequence(tea.Printf("%s  %s", accent.Render("You"), cleanText(message)), func() tea.Msg {
		ctx, cancel := context.WithTimeout(m.ctx, m.timeout)
		defer cancel()
		answer, err := conversation(ctx, m.browser, message, token)
		return chatResult{answer, err}
	})
}

func cleanText(value string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\n' && r != '\t' {
			return -1
		}
		return r
	}, value)
}

func (m *chatUI) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch event := msg.(type) {
	case tea.WindowSizeMsg:
		m.input.SetWidth(max(10, event.Width-2))
		m.input.SetHeight(max(1, min(5, event.Height-6)))
	case chatResult:
		m.busy = false
		if event.err != nil {
			return m, tea.Println(event.err.Error())
		}
		return m, tea.Printf("%s\n%s\n", accent.Render("Muse"), cleanText(event.answer))
	case clipboardContent:
		if m.busy || m.confirm {
			return m, nil
		}
		switch {
		case event.Token != "":
			m.image = event
			m.notice = "Esc removes the attachment. Add a message, then press Enter."
		case event.Text != "":
			m.input.InsertString(cleanText(strings.ReplaceAll(event.Text, "\r\n", "\n")))
		default:
			m.notice = "Copy text or an image first."
		}
		return m, nil
	case tea.KeyMsg:
		if event.Type == tea.KeyCtrlC {
			return m, tea.Quit
		}
		if m.busy {
			return m, nil
		}
		if m.confirm {
			if !event.Paste && (event.String() == "y" || event.String() == "Y") {
				return m, m.send()
			}
			m.confirm = false
			return m, nil
		}
		m.notice = ""
		if !event.Paste && event.Type == tea.KeyRunes {
			if event.Alt && string(event.Runes) == "v" {
				return m, m.paste
			}
			// With Option-as-Meta disabled, macOS sends a square root sign.
			if string(event.Runes) == "√" {
				return m, func() tea.Msg {
					clip := m.clipboard()
					if clip.Token == "" {
						return clipboardContent{Text: "√"}
					}
					return clip
				}
			}
		}
		switch event.Type {
		case tea.KeyCtrlV:
			return m, m.paste
		case tea.KeyEsc:
			m.image = clipboardContent{}
			return m, nil
		case tea.KeyCtrlJ:
			m.input.InsertString("\n")
			return m, nil
		case tea.KeyEnter:
			message := strings.TrimSpace(m.input.Value())
			switch message {
			case "/exit", "/quit":
				return m, tea.Quit
			case "/help":
				m.input.Reset()
				return m, tea.Println("Enter submits · Ctrl+J adds a line · Ctrl+V, Option+V or /paste reads text or an image\nEsc removes an image · /yolo toggles confirmation · /exit closes the TUI")
			case "/paste":
				m.input.Reset()
				return m, m.paste
			case "/yolo":
				m.input.Reset()
				m.yolo = !m.yolo
				return m, nil
			case "":
				m.notice = "Enter a message first."
				return m, nil
			}
			if len(message) > 1<<20 {
				m.notice = "Message exceeds 1 MiB."
				return m, nil
			}
			if m.yolo {
				return m, m.send()
			}
			m.confirm = true
			return m, nil
		}
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

type chatReading struct {
	Count int
	Reply string
	Page  string
}

func readReply(ctx context.Context, browser, message string) (chatReading, error) {
	cmd := exec.CommandContext(ctx, helper(), "browser", "read", browser)
	cmd.Stdin = strings.NewReader(message)
	data, err := cmd.Output()
	var reading chatReading
	if err != nil || json.Unmarshal(data, &reading) != nil || reading.Page == "" {
		return reading, failure("chat_unavailable", "Keep the selected Muse conversation visible in the browser.")
	}
	return reading, nil
}

func conversation(ctx context.Context, browser, message, token string) (string, error) {
	before, err := readReply(ctx, browser, message)
	if err != nil {
		return "", err
	}
	if err = submitChat(ctx, browser, message, token); err != nil {
		return "", err
	}
	var previous string
	var stableSince time.Time
	ticker := time.NewTicker(650 * time.Millisecond)
	defer ticker.Stop()
	pending := failure("chat_unconfirmed", "Message submitted. Check the browser for the reply before sending again.")
	for {
		select {
		case <-ctx.Done():
			return "", pending
		case <-ticker.C:
			current, err := readReply(ctx, browser, message)
			if err != nil || current.Page != before.Page || current.Count > before.Count+1 {
				return "", pending
			}
			if current.Count != before.Count+1 || strings.TrimSpace(current.Reply) == "" {
				previous = ""
				continue
			}
			if current.Reply != previous {
				previous = current.Reply
				stableSince = time.Now()
			} else if time.Since(stableSince) >= 2*time.Second {
				return current.Reply, nil
			}
		}
	}
}
