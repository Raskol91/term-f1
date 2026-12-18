// Package tui implements the keyboard-driven replay interface.
package tui

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"time"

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
	ctx           context.Context
	loader        loader
	picker        picker
	race          *race
	help          bool
	helpOffset    int
}

// Run opens the alternate screen and restores the terminal on exit.
func Run(ctx context.Context) error {
	root, err := os.UserCacheDir()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	m := newModel(ctx, filepath.Join(root, "term-f1", "cache"))
	_, err = tea.NewProgram(m, tea.WithContext(ctx)).Run()
	return err
}

func newModel(ctx context.Context, root string) *model {
	m := &model{ctx: ctx, loader: newLoader(root)}
	for year := time.Now().Year(); year >= 2023; year-- {
		m.picker.years = append(m.picker.years, year)
	}
	return m
}

func (m *model) Init() tea.Cmd { return nil }

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch value := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = value.Width, value.Height
	case loadMsg:
		return m, m.loaded(value)
	case tick:
		if m.race != nil && m.race == value.race {
			return m, m.race.advance(value.now)
		}
	case tea.KeyPressMsg:
		key := value.String()
		if key == "q" || key == "ctrl+c" {
			m.loader.stop()
			return m, tea.Quit
		}
		if key == "?" || value.Text == "?" || (m.help && key == "esc") {
			m.help = !m.help
			m.helpOffset = 0
			return m, nil
		}
		if m.help {
			if key == "up" {
				m.helpOffset = max(0, m.helpOffset-1)
			}
			if key == "down" {
				m.helpOffset = min(max(0, len(helpKeys)-max(1, m.height-5)), m.helpOffset+1)
			}
			return m, nil
		}
		if m.race == nil {
			return m, m.pick(key)
		}
		return m, m.raceKey(key)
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
	if m.race != nil && !m.help && (m.width < 88 || m.height < 24) {
		return []string{"Resize to 88 × 24 for the replay   ·   Esc Back"}
	}
	if m.width < 42 || m.height < 10 {
		return []string{"Resize to 42 × 10 to use term-f1"}
	}
	if m.help {
		return m.helpLines()
	}
	if m.race != nil {
		if m.race.detail != nil {
			return m.detailLines()
		}
		return m.raceLines()
	}
	return m.pickerLines()
}
