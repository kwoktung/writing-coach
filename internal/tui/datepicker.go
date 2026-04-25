package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const pageSize = 10

var (
	styleHeader   = lipgloss.NewStyle().Faint(true)
	styleSelected = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("6"))
	styleArrow    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("6"))
	styleDone     = lipgloss.NewStyle().Foreground(lipgloss.Color("2"))
	stylePending  = lipgloss.NewStyle().Faint(true)
)

// DateItem represents one entry in the picker list.
type DateItem struct {
	Date      string
	Corrected bool
}

type datePickerModel struct {
	items     []DateItem
	cursor    int
	viewStart int
	selected  string
	quitting  bool
}

func (m datePickerModel) Init() tea.Cmd { return nil }

func (m datePickerModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
				if m.cursor < m.viewStart {
					m.viewStart = m.cursor
				}
			}
		case "down", "j":
			if m.cursor < len(m.items)-1 {
				m.cursor++
				if m.cursor >= m.viewStart+pageSize {
					m.viewStart = m.cursor - pageSize + 1
				}
			}
		case "enter":
			m.selected = m.items[m.cursor].Date
			m.quitting = true
			return m, tea.Quit
		case "q", "esc", "ctrl+c":
			m.quitting = true
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m datePickerModel) View() string {
	if m.quitting {
		return ""
	}

	var sb strings.Builder
	sb.WriteString(styleHeader.Render("Select a date to correct") + "\n")
	sb.WriteString(styleHeader.Render("(↑/↓ or j/k to navigate, Enter to select, q to cancel)") + "\n\n")

	end := m.viewStart + pageSize
	if end > len(m.items) {
		end = len(m.items)
	}

	if m.viewStart > 0 {
		sb.WriteString(styleHeader.Render(fmt.Sprintf("  ↑ %d more above\n", m.viewStart)))
	}

	for i := m.viewStart; i < end; i++ {
		item := m.items[i]
		arrow := "  "
		dateStr := item.Date
		if i == m.cursor {
			arrow = styleArrow.Render("▶ ")
			dateStr = styleSelected.Render(item.Date)
		}

		var status string
		if item.Corrected {
			status = styleDone.Render("✓ corrected")
		} else {
			status = stylePending.Render("· not yet")
		}

		sb.WriteString(fmt.Sprintf("%s%s  %s\n", arrow, dateStr, status))
	}

	if end < len(m.items) {
		sb.WriteString(styleHeader.Render(fmt.Sprintf("  ↓ %d more below\n", len(m.items)-end)))
	}

	return sb.String()
}

// RunDatePicker displays an interactive date picker and returns the selected
// date string (YYYY-MM-DD), or "" if the user cancelled.
func RunDatePicker(items []DateItem) (string, error) {
	if len(items) == 0 {
		return "", fmt.Errorf("no dates available")
	}

	m := datePickerModel{items: items}
	p := tea.NewProgram(m)
	result, err := p.Run()
	if err != nil {
		return "", err
	}
	return result.(datePickerModel).selected, nil
}
