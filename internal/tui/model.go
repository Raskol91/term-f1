// Package tui implements the keyboard-driven replay interface.
package tui

import (
	"context"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

var (
	bold     = lipgloss.NewStyle().Bold(true)
	emphasis = lipgloss.NewStyle().Foreground(lipgloss.Color("214"))
)

type model struct {
	width, height int
}

// Run opens the alternate screen and restores the terminal on exit.
func Run(ctx context.Context) error {
	_, err := tea.NewProgram(&model{}, tea.WithContext(ctx)).Run()
	return err
}

func (m *model) Init() tea.Cmd { return nil }

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch value := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = value.Width, value.Height
	case tea.KeyPressMsg:
		switch value.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m *model) View() tea.View {
	lines := m.lines()
	for i, line := range lines {
		lines[i] = ansi.Truncate(line, max(0, m.width-1), "…")
	}
	v := tea.NewView(strings.Join(lines[:min(m.height, len(lines))], "\n"))
	v.AltScreen = true
	v.WindowTitle = "term-f1"
	return v
}

func (m *model) lines() []string {
	if m.width < 42 || m.height < 10 {
		return []string{"Resize to 42 × 10 to use term-f1"}
	}
	return []string{"", "  " + bold.Render("term-f1"), "", "  " + emphasis.Render("q") + " Quit"}
}
