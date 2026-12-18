package tui

import (
	"fmt"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"

	"term-f1/internal/replay"
)

const (
	season = iota
	weekend
	session
)

type picker struct {
	level    int
	cursor   [3]int
	years    []int
	meetings []replay.Meeting
	sessions []replay.Session
	cached   map[int]bool
	notice   string
}

func (p *picker) count() int { return [3]int{len(p.years), len(p.meetings), len(p.sessions)}[p.level] }

func (m *model) pick(key string) tea.Cmd {
	p := &m.picker
	if m.loader.cancel != nil {
		if key == "esc" {
			m.loader.stop()
		}
		return nil
	}
	p.notice = ""
	cursor := &p.cursor[p.level]
	switch key {
	case "up":
		*cursor = max(0, *cursor-1)
	case "down":
		*cursor = min(p.count()-1, *cursor+1)
	case "enter":
		return m.load(p.level, false)
	case "r":
		if p.level > season {
			return m.load(p.level-1, true)
		}
	case "esc":
		p.level = max(season, p.level-1)
	}
	return nil
}

func (p *picker) row(i int) string {
	switch p.level {
	case season:
		return strconv.Itoa(p.years[i])
	case weekend:
		meet := p.meetings[i]
		return meet.Start.UTC().Format("02 Jan") + "   " + meet.Name + "  ·  " + meet.Circuit
	default:
		s := p.sessions[i]
		label := s.Start.UTC().Format("Mon 15:04 UTC") + "   " + s.Name
		if p.cached[s.Key] {
			label += "   " + emphasis.Render("cached")
		}
		return label
	}
}

func (m *model) pickerLines() []string {
	p := &m.picker
	parts := []string{bold.Render("term-f1")}
	if p.level >= weekend {
		parts = append(parts, strconv.Itoa(p.years[p.cursor[season]]))
	}
	if p.level == session {
		parts = append(parts, p.meetings[p.cursor[weekend]].Name)
	}
	title := []string{"Season", "Race weekend", "Session"}[p.level]
	i := p.cursor[p.level]
	lines := []string{"", "  " + strings.Join(parts, "  /  "), "", fmt.Sprintf("  %s   %d/%d", bold.Render(title), i+1, p.count()), ""}
	if m.loader.status != "" {
		return append(lines, "  "+p.row(i), "  "+emphasis.Render(m.loader.status), "", "  Esc Cancel   q Quit")
	}
	height := m.height - 9
	start := max(0, min(i-height/2, p.count()-height))
	for j := start; j < min(p.count(), start+height); j++ {
		label := "    " + p.row(j)
		if i == j {
			label = "  " + emphasis.Render("›") + " " + bold.Render(p.row(j))
		}
		lines = append(lines, label)
	}
	footer := "  ↑↓ Move   Enter Choose   ? Keys   q Quit"
	if p.level != season {
		footer += "   Esc Back   r Refresh"
	}
	return append(lines, "", "  "+emphasis.Render(p.notice), footer)
}
