package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	styleViewerHeader = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("6"))
	styleViewerFooter = lipgloss.NewStyle().Faint(true)
	styleViewerLine   = lipgloss.NewStyle()
)

type viewerModel struct {
	title  string
	lines  []string
	offset int
	height int
	width  int
}

func (m viewerModel) Init() tea.Cmd { return nil }

func (m viewerModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.height = msg.Height - 3 // header + footer
		m.width = msg.Width
	case tea.KeyMsg:
		visibleHeight := m.height
		maxOffset := len(m.lines) - visibleHeight
		if maxOffset < 0 {
			maxOffset = 0
		}
		switch msg.String() {
		case "down", "j", "J":
			if m.offset < maxOffset {
				m.offset++
			}
		case "up", "k", "K":
			if m.offset > 0 {
				m.offset--
			}
		case "d", "ctrl+d":
			m.offset += visibleHeight / 2
			if m.offset > maxOffset {
				m.offset = maxOffset
			}
		case "u", "ctrl+u":
			m.offset -= visibleHeight / 2
			if m.offset < 0 {
				m.offset = 0
			}
		case "g":
			m.offset = 0
		case "G":
			m.offset = maxOffset
		case "q", "esc", "ctrl+c":
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m viewerModel) View() string {
	if m.height <= 0 {
		return ""
	}

	var sb strings.Builder

	sb.WriteString(styleViewerHeader.Render(m.title) + "\n")

	end := m.offset + m.height
	if end > len(m.lines) {
		end = len(m.lines)
	}
	for _, line := range m.lines[m.offset:end] {
		sb.WriteString(styleViewerLine.Render(line) + "\n")
	}

	pct := 0
	if len(m.lines) > 0 {
		pct = (m.offset + m.height) * 100 / len(m.lines)
		if pct > 100 {
			pct = 100
		}
	}
	footer := fmt.Sprintf("lines %d-%d/%d (%d%%)  ↑/↓ j/k scroll  d/u half-page  g/G top/bottom  q quit",
		m.offset+1, end, len(m.lines), pct)
	sb.WriteString(styleViewerFooter.Render(footer))

	return sb.String()
}

// RunViewer opens a scrollable viewer for the given content.
func RunViewer(title, content string) error {
	lines := strings.Split(content, "\n")
	m := viewerModel{title: title, lines: lines}
	p := tea.NewProgram(m, tea.WithAltScreen())
	_, err := p.Run()
	return err
}
