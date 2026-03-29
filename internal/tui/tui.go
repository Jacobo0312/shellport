package tui

import (
	"fmt"
	"os/exec"
	"strings"

	"github.com/Jacobo0312/shellport/internal/model"
	"github.com/Jacobo0312/shellport/internal/ssh"
	"github.com/Jacobo0312/shellport/internal/store"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// --- styles ---

var (
	accent  = lipgloss.Color("#5fafff")
	dimGray = lipgloss.Color("#626262")
	white   = lipgloss.Color("#ffffff")

	titleStyle      = lipgloss.NewStyle().Bold(true).Foreground(white)
	countStyle      = lipgloss.NewStyle().Foreground(dimGray)
	separatorStyle  = lipgloss.NewStyle().Foreground(dimGray)
	connAccentStyle = lipgloss.NewStyle().Foreground(accent)
	dimStyle        = lipgloss.NewStyle().Foreground(dimGray)
	selectedLabel   = lipgloss.NewStyle().Bold(true).Foreground(white)
	normalLabel     = lipgloss.NewStyle().Foreground(white)
)

// --- messages ---

type sessionEndedMsg struct{ err error }

// --- model ---

// Model is the bubbletea model for the interactive host selector.
type Model struct {
	Hosts    []model.Host
	Filtered []model.Host
	Cursor   int
	Query    string
	Width    int
	Height   int
	Err      error
}

// New creates a Model by loading hosts from disk.
func New() Model {
	hosts, err := store.LoadHosts()
	if err != nil {
		return Model{Err: err}
	}
	return Model{
		Hosts:    hosts,
		Filtered: hosts,
	}
}

func (m Model) Init() tea.Cmd { return nil }

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.Width = msg.Width
		m.Height = msg.Height
		return m, nil
	case sessionEndedMsg:
		if msg.err != nil {
			m.Err = msg.err
		}
		return m, nil
	case tea.KeyMsg:
		return m.handleKey(msg)
	}
	return m, nil
}

// --- keyboard ---

func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit

	case "q":
		if m.Query == "" {
			return m, tea.Quit
		}
		m.Query += "q"
		m.applyFilter()
		return m, nil

	case "enter":
		if len(m.Filtered) > 0 {
			return m, m.connectToHost(m.Filtered[m.Cursor])
		}
		return m, nil

	case "up":
		if m.Cursor > 0 {
			m.Cursor--
		}
		return m, nil

	case "k":
		if m.Query == "" {
			if m.Cursor > 0 {
				m.Cursor--
			}
			return m, nil
		}
		m.Query += "k"
		m.applyFilter()
		return m, nil

	case "down":
		if m.Cursor < len(m.Filtered)-1 {
			m.Cursor++
		}
		return m, nil

	case "j":
		if m.Query == "" {
			if m.Cursor < len(m.Filtered)-1 {
				m.Cursor++
			}
			return m, nil
		}
		m.Query += "j"
		m.applyFilter()
		return m, nil

	case "home":
		m.Cursor = 0
		return m, nil

	case "g":
		if m.Query == "" {
			m.Cursor = 0
			return m, nil
		}
		m.Query += "g"
		m.applyFilter()
		return m, nil

	case "end":
		if len(m.Filtered) > 0 {
			m.Cursor = len(m.Filtered) - 1
		}
		return m, nil

	case "G":
		if m.Query == "" {
			if len(m.Filtered) > 0 {
				m.Cursor = len(m.Filtered) - 1
			}
			return m, nil
		}
		m.Query += "G"
		m.applyFilter()
		return m, nil

	case "backspace":
		if len(m.Query) > 0 {
			m.Query = m.Query[:len(m.Query)-1]
			m.applyFilter()
		}
		return m, nil

	case "esc":
		if m.Query != "" {
			m.Query = ""
			m.applyFilter()
			return m, nil
		}
		return m, tea.Quit

	case "a":
		if m.Query == "" {
			return m, m.runSubcommand("add")
		}
		m.Query += "a"
		m.applyFilter()
		return m, nil

	case "e":
		if m.Query == "" && len(m.Filtered) > 0 {
			return m, m.runSubcommand("edit", m.Filtered[m.Cursor].ID)
		}
		m.Query += "e"
		m.applyFilter()
		return m, nil

	case "d":
		if m.Query == "" && len(m.Filtered) > 0 {
			return m, m.runSubcommand("rm", m.Filtered[m.Cursor].ID)
		}
		m.Query += "d"
		m.applyFilter()
		return m, nil

	default:
		if len(msg.String()) == 1 {
			m.Query += msg.String()
			m.applyFilter()
		}
		return m, nil
	}
}

// --- filter ---

// ApplyFilter filters the host list by the current query.
// Exported for testing.
func (m *Model) ApplyFilter() { m.applyFilter() }

func (m *Model) applyFilter() {
	if m.Query == "" {
		m.Filtered = m.Hosts
	} else {
		q := strings.ToLower(m.Query)
		var result []model.Host
		for _, h := range m.Hosts {
			searchable := strings.ToLower(
				h.Label + " " + h.ID + " " + h.Host + " " + strings.Join(h.Tags, " "),
			)
			if strings.Contains(searchable, q) {
				result = append(result, h)
			}
		}
		m.Filtered = result
	}
	if m.Cursor >= len(m.Filtered) {
		m.Cursor = max(0, len(m.Filtered)-1)
	}
}

// --- view ---

func (m Model) View() string {
	if m.Err != nil {
		return fmt.Sprintf("  Error: %v\n", m.Err)
	}

	w := m.Width
	if w == 0 {
		w = 60
	}
	sep := separatorStyle.Render(strings.Repeat("─", w-4))

	var b strings.Builder

	// title
	countStr := ""
	if len(m.Filtered) != len(m.Hosts) {
		countStr = countStyle.Render(fmt.Sprintf("  %d/%d", len(m.Filtered), len(m.Hosts)))
	} else {
		countStr = countStyle.Render(fmt.Sprintf("  %d", len(m.Hosts)))
	}
	b.WriteString(fmt.Sprintf("\n  %s%s\n", titleStyle.Render("shellport"), countStr))
	b.WriteString(fmt.Sprintf("  %s\n", sep))

	// filter
	if m.Query != "" {
		b.WriteString(fmt.Sprintf("  %s %s\n", dimStyle.Render("/"), m.Query))
	} else {
		b.WriteString(fmt.Sprintf("  %s\n", dimStyle.Render("/")))
	}
	b.WriteString(fmt.Sprintf("  %s\n", sep))

	// hosts
	if len(m.Filtered) == 0 {
		if len(m.Hosts) == 0 {
			b.WriteString("\n  No hosts. Run shellport add.\n")
		} else {
			b.WriteString("\n  No matches.\n")
		}
	} else {
		maxVisible := m.Height - 8
		if maxVisible < 3 {
			maxVisible = 10
		}

		start := 0
		if m.Cursor >= maxVisible {
			start = m.Cursor - maxVisible + 1
		}
		end := start + maxVisible
		if end > len(m.Filtered) {
			end = len(m.Filtered)
		}

		for i := start; i < end; i++ {
			h := m.Filtered[i]
			conn := fmt.Sprintf("%s@%s", h.User, h.Host)
			tagsStr := ""
			if len(h.Tags) > 0 {
				tagsStr = "[" + strings.Join(h.Tags, ", ") + "]"
			}

			pointer := "  "
			lbl := normalLabel.Render(fmt.Sprintf("%-22s", h.Label))
			connStr := dimStyle.Render(fmt.Sprintf("%-22s", conn))

			if i == m.Cursor {
				pointer = "▶ "
				lbl = selectedLabel.Render(fmt.Sprintf("%-22s", h.Label))
				connStr = connAccentStyle.Render(fmt.Sprintf("%-22s", conn))
			}

			tagsRendered := ""
			if tagsStr != "" {
				tagsRendered = dimStyle.Render(tagsStr)
			}

			b.WriteString(fmt.Sprintf("%s%s%s  %s\n", pointer, lbl, connStr, tagsRendered))
		}
	}

	b.WriteString(fmt.Sprintf("  %s\n", sep))

	footer := dimStyle.Render("↑↓ nav  |  enter connect  |  a add  |  e edit  |  d delete  |  q quit")
	b.WriteString(fmt.Sprintf("  %s\n", footer))

	return b.String()
}

// --- commands ---

func (m Model) connectToHost(h model.Host) tea.Cmd {
	args, err := ssh.BuildArgs(h)
	if err != nil {
		return func() tea.Msg {
			return sessionEndedMsg{err: fmt.Errorf("refusing to connect: %w", err)}
		}
	}
	watchPath := ssh.FindBinary("ssh-watch")
	bin := "ssh"
	if watchPath != "" {
		bin = watchPath
	}
	c := exec.Command(bin, args...)
	return tea.ExecProcess(c, func(err error) tea.Msg {
		return sessionEndedMsg{err: err}
	})
}

func (m Model) runSubcommand(args ...string) tea.Cmd {
	shellportPath := ssh.FindShellport()
	c := exec.Command(shellportPath, args...)
	return tea.ExecProcess(c, func(err error) tea.Msg {
		return tea.WindowSizeMsg{Width: m.Width, Height: m.Height}
	})
}

// --- entry point ---

// Run starts the interactive TUI.
func Run() error {
	p := tea.NewProgram(New(), tea.WithAltScreen())
	_, err := p.Run()
	return err
}
