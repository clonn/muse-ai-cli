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
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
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
	history             viewport.Model
	entries             []transcriptEntry
	width, height       int
	started             time.Time
	cancel              context.CancelFunc
	publish             func(tea.Msg)
	input               textarea.Model
	browser             string
	timeout             time.Duration
	yolo, confirm, busy bool
	image               clipboardContent
	notice              string
	ctx                 context.Context
}

var accent = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("75"))

func interactive(timeout time.Duration) error {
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
	ui := newChatUI(lifetime, session.Browser, timeout)
	program := tea.NewProgram(ui, tea.WithAltScreen(), tea.WithMouseCellMotion())
	ui.publish = program.Send
	_, err = program.Run()
	return err
}

func newChatUI(ctx context.Context, browser string, timeout time.Duration) *chatUI {
	input := textarea.New()
	input.ShowLineNumbers = false
	input.SetPromptFunc(4, func(line int) string {
		if line == 0 {
			return "  › "
		}
		return "    "
	})
	input.MaxWidth = 0
	background := lipgloss.AdaptiveColor{Light: "255", Dark: "236"}
	input.FocusedStyle.Base = input.FocusedStyle.Base.Background(background)
	input.FocusedStyle.Text = input.FocusedStyle.Text.Background(background)
	input.FocusedStyle.CursorLine = input.FocusedStyle.CursorLine.Background(background)
	input.FocusedStyle.Prompt = accent.Background(background)
	input.FocusedStyle.Placeholder = input.FocusedStyle.Placeholder.Background(background)
	input.Placeholder = "Ask Muse…"
	input.CharLimit = 0
	input.MaxHeight = 0
	input.SetHeight(3)
	input.Focus()
	ui := &chatUI{ctx: ctx, input: input, browser: browser, timeout: timeout, yolo: true, history: viewport.New(80, 19)}
	ui.resize(80, 24)
	return ui
}
func (m *chatUI) Init() tea.Cmd { return textarea.Blink }

type transcriptEntry struct {
	label, text string
}

type replyProgress string
type elapsedTick time.Time

func (m *chatUI) resize(width, height int) {
	follow := m.history.AtBottom()
	m.width, m.height = max(1, width), max(1, height)
	m.input.SetWidth(max(6, m.width))
	m.input.SetHeight(min(3, max(1, m.height-6)))
	m.history.Width = m.width
	m.history.Height = max(1, m.height-m.input.Height()-2)
	m.refreshHistory(follow)
}

func (m *chatUI) refreshHistory(follow bool) {
	var blocks []string
	if len(m.entries) == 0 {
		blocks = append(blocks, accent.Render("  ›_ Muse CLI "+version))
	}
	for _, entry := range m.entries {
		if entry.text == "" {
			continue
		}
		prefix := accent.Render(entry.label)
		content := strings.ReplaceAll(entry.text, "\t", "    ")
		wrapped := ansi.Wrap(content, max(1, m.width-4), "")
		body := strings.ReplaceAll(wrapped, "\n", "\n    ")
		blocks = append(blocks, "  "+prefix+" "+body)
	}
	m.history.SetContent(strings.Join(blocks, "\n\n"))
	if follow {
		m.history.GotoBottom()
	} else {
		m.history.SetYOffset(m.history.YOffset)
	}
}

func (m *chatUI) showReply(answer string) {
	follow := m.history.AtBottom()
	m.entries[len(m.entries)-1].text = cleanText(answer)
	m.refreshHistory(follow)
}

func (m *chatUI) View() string {
	mode := "Confirm"
	if m.yolo {
		mode = "Enter sends"
	}
	footer := accent.Render("  " + mode)
	for _, hint := range []string{"Ctrl+V / ⌥V paste", "Ctrl+J newline", "/help", "/exit"} {
		next := footer + "  ·  " + hint
		if lipgloss.Width(next) <= m.width {
			footer = next
		}
	}
	status := ""
	switch {
	case m.confirm:
		status = "  Send to Muse?  y send · Esc edit"
	case m.busy && m.cancel == nil:
		status = "  Stopping…"
	case m.busy && m.notice != "":
		status = "  " + m.notice
	case m.busy:
		status = fmt.Sprintf("  • Working (%ds · Esc stops waiting)", int(time.Since(m.started).Seconds()))
	case m.notice != "":
		status = "  " + m.notice
	case !m.history.AtBottom():
		status = "  ↓ End to return to the latest reply"
	case !m.history.AtTop():
		status = "  PgUp / PgDn scroll"
	}
	if m.image.Token != "" {
		footer = fmt.Sprintf("  Image %d × %d · Esc remove · keep on clipboard", m.image.Width, m.image.Height)
	}
	rows := []string{}
	if m.height > m.input.Height()+2 {
		rows = append(rows, m.history.View())
	}
	if m.height > m.input.Height()+1 {
		rows = append(rows, ansi.Truncate(status, m.width, "…"))
	}
	composer := m.input.View()
	if m.width < 6 {
		lines := strings.Split(composer, "\n")
		for i, line := range lines {
			lines[i] = ansi.Truncate(line, m.width, "")
		}
		composer = strings.Join(lines, "\n")
	}
	rows = append(rows, composer)
	if m.height > m.input.Height() {
		rows = append(rows, ansi.Truncate(footer, m.width, "…"))
	}
	return strings.Join(rows, "\n")
}

func workTick(start time.Time) tea.Cmd {
	return tea.Tick(time.Second, func(time.Time) tea.Msg { return elapsedTick(start) })
}

func (m *chatUI) paste() tea.Msg { return m.clipboard() }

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
	m.started = time.Now()
	m.input.Reset()
	prompt := cleanText(message)
	if token != "" {
		prompt = fmt.Sprintf("[Image %d × %d] %s", m.image.Width, m.image.Height, prompt)
	}
	m.image = clipboardContent{}
	m.entries = append(m.entries, transcriptEntry{"›", prompt}, transcriptEntry{"●", ""})
	m.refreshHistory(true)
	ctx, cancel := context.WithTimeout(m.ctx, m.timeout)
	m.cancel = cancel
	return tea.Batch(workTick(m.started), func() tea.Msg {
		defer cancel()
		answer, err := conversation(ctx, m.browser, message, token, func(text string) {
			if m.publish != nil {
				m.publish(replyProgress(text))
			}
		})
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
		m.resize(event.Width, event.Height)
	case tea.MouseMsg:
		if event.Button == tea.MouseButtonWheelUp || event.Button == tea.MouseButtonWheelDown {
			m.history, _ = m.history.Update(event)
		}
		return m, nil
	case elapsedTick:
		if m.busy && m.started.Equal(time.Time(event)) {
			return m, workTick(m.started)
		}
		return m, nil
	case replyProgress:
		if m.busy {
			m.showReply(string(event))
		}
		return m, nil
	case chatResult:
		if !m.busy {
			return m, nil
		}
		stopped := m.cancel == nil
		if m.cancel != nil {
			m.cancel()
			m.cancel = nil
		}
		m.busy = false
		m.notice = ""
		if event.err != nil {
			text := event.err.Error()
			if stopped {
				text = "Stopped waiting. Check the browser before resending."
			}
			if partial := m.entries[len(m.entries)-1].text; partial != "" {
				text = partial + "\n" + text
			}
			m.showReply(text)
		} else {
			m.showReply(event.answer)
		}
		return m, nil
	case clipboardContent:
		if m.confirm {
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
		switch event.Type {
		case tea.KeyPgUp:
			m.history.ViewUp()
			return m, nil
		case tea.KeyPgDown:
			m.history.ViewDown()
			return m, nil
		case tea.KeyEnd:
			if !m.history.AtBottom() {
				m.history.GotoBottom()
				return m, nil
			}
		case tea.KeyEsc:
			if !m.confirm && m.image.Token != "" {
				m.image = clipboardContent{}
				m.notice = ""
				return m, nil
			}
			if m.busy && m.cancel != nil {
				m.cancel()
				m.cancel = nil
				return m, nil
			}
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
		case tea.KeyCtrlJ:
			m.input.InsertString("\n")
			return m, nil
		case tea.KeyEnter:
			message := strings.TrimSpace(m.input.Value())
			if m.busy && message != "/exit" && message != "/quit" {
				m.notice = "Draft ready. Press Enter after the reply."
				return m, nil
			}
			switch message {
			case "/exit", "/quit":
				return m, tea.Quit
			case "/help":
				m.input.Reset()
				m.entries = append(m.entries, transcriptEntry{"?", "Enter sends · Ctrl+J newline · Ctrl+V / Option+V / /paste attaches text or an image\nPgUp / PgDn scroll · End follows replies · Esc stops waiting or removes an image\n/yolo toggles confirmation · /exit closes chat\nAsk Muse: /permissions /devices /connectors /files /video /calls /appointments\nUse /calls prepare TEXT, /appointments search TEXT, /video edit TEXT, or /NAME ask TEXT"})
				m.refreshHistory(true)
				return m, nil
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
			if strings.HasPrefix(message, "/") {
				command, rest, _ := strings.Cut(message[1:], " ")
				if _, ok := tasks[command]; ok {
					var args []string
					if rest = strings.TrimSpace(rest); rest != "" {
						action, text, found := strings.Cut(rest, " ")
						args = []string{action}
						if found {
							args = append(args, text)
						}
					}
					prompt, err := taskPrompt(command, args)
					if err != nil {
						m.notice = "Use /" + command + " ask TEXT or /help."
						return m, nil
					}
					message = prompt
					m.input.SetValue(prompt)
				}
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

func conversation(ctx context.Context, browser, message, token string, progress func(string)) (string, error) {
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
				progress(previous)
				stableSince = time.Now()
			} else if time.Since(stableSince) >= 2*time.Second {
				return current.Reply, nil
			}
		}
	}
}
