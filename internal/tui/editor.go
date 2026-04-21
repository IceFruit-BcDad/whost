package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textarea"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Run opens a full-screen nano-style editor on the given content.
// Returns the edited content, a saved flag, and any error.
// saved=false means the user exited without saving (content may still differ).
func Run(path, content string) (string, bool, error) {
	m := newModel(path, content)
	p := tea.NewProgram(m, tea.WithAltScreen())
	final, err := p.Run()
	if err != nil {
		return content, false, err
	}
	fm := final.(model)
	if !fm.saved {
		return content, false, nil
	}
	return fm.area.Value(), true, nil
}

type model struct {
	path     string
	original string
	area     textarea.Model
	width    int
	height   int

	status   string
	showHelp bool
	confirm  string // empty, or "exit-unsaved"
	saved    bool
	quit     bool
}

func newModel(path, content string) model {
	ta := textarea.New()
	ta.Prompt = ""
	ta.ShowLineNumbers = true
	ta.CharLimit = 0
	ta.SetValue(content)
	ta.Focus()
	return model{
		path:     path,
		original: content,
		area:     ta,
	}
}

func (m model) Init() tea.Cmd { return textarea.Blink }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.area.SetWidth(msg.Width)
		// leave 1 row for header, 2 for footer
		m.area.SetHeight(max(1, msg.Height-3))
		return m, nil

	case tea.KeyMsg:
		// Confirmation modal takes priority.
		if m.confirm != "" {
			switch msg.String() {
			case "y", "Y":
				m.quit = true
				return m, tea.Quit
			case "n", "N", "esc":
				m.confirm = ""
				m.status = ""
				return m, nil
			}
			return m, nil
		}

		switch msg.String() {
		case "ctrl+x":
			if m.area.Value() != m.original && !m.saved {
				m.confirm = "exit-unsaved"
				m.status = "Quit without saving? (y/n)"
				return m, nil
			}
			m.quit = true
			return m, tea.Quit

		case "ctrl+s":
			m.saved = true
			m.original = m.area.Value()
			m.status = "Saved."
			return m, nil

		case "ctrl+k":
			m.toggleCurrentLine()
			m.status = "Toggled current line."
			return m, nil

		case "ctrl+g":
			m.showHelp = !m.showHelp
			return m, nil
		}
	}

	m.area, cmd = m.area.Update(msg)
	if m.status != "" && !m.showHelp && m.confirm == "" {
		// Clear transient status on keypresses.
		if _, ok := msg.(tea.KeyMsg); ok {
			m.status = ""
		}
	}
	return m, cmd
}

func (m model) View() string {
	header := m.renderHeader()
	body := m.area.View()
	footer := m.renderFooter()
	return lipgloss.JoinVertical(lipgloss.Left, header, body, footer)
}

func (m model) renderHeader() string {
	modified := ""
	if m.area.Value() != m.original {
		modified = "  [MODIFIED]"
	}
	title := fmt.Sprintf(" WHOST  %s%s", m.path, modified)
	style := lipgloss.NewStyle().
		Background(lipgloss.Color("63")).
		Foreground(lipgloss.Color("230")).
		Bold(true).
		Width(max(1, m.width))
	return style.Render(padRight(title, m.width))
}

func (m model) renderFooter() string {
	if m.showHelp {
		help := "^S Save  ^X Exit  ^K Toggle line on/off  ^G Hide help"
		return footerStyle(m.width).Render(padRight(" "+help, m.width))
	}
	if m.confirm != "" || m.status != "" {
		return footerStyle(m.width).Render(padRight(" "+m.status, m.width))
	}
	bar := " ^S Save   ^X Exit   ^K Toggle   ^G Help"
	return footerStyle(m.width).Render(padRight(bar, m.width))
}

func footerStyle(w int) lipgloss.Style {
	return lipgloss.NewStyle().
		Background(lipgloss.Color("236")).
		Foreground(lipgloss.Color("252")).
		Width(max(1, w))
}

// toggleCurrentLine flips a `#` prefix on the line containing the cursor.
// This is a textual approximation since textarea gives us the raw string.
func (m *model) toggleCurrentLine() {
	lines := strings.Split(m.area.Value(), "\n")
	row := m.area.Line()
	if row < 0 || row >= len(lines) {
		return
	}
	line := lines[row]
	trim := strings.TrimLeft(line, " \t")
	leading := line[:len(line)-len(trim)]
	if strings.HasPrefix(trim, "# ") {
		trim = strings.TrimPrefix(trim, "# ")
	} else if strings.HasPrefix(trim, "#") {
		trim = strings.TrimPrefix(trim, "#")
	} else {
		trim = "# " + trim
	}
	lines[row] = leading + trim
	m.area.SetValue(strings.Join(lines, "\n"))
}

func padRight(s string, w int) string {
	if w <= 0 {
		return s
	}
	if len(s) >= w {
		return s[:w]
	}
	return s + strings.Repeat(" ", w-len(s))
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
