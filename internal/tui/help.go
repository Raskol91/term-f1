package tui

import "fmt"

var helpKeys = [][2]string{
	{"↑ ↓", "Choose a row or scroll"},
	{"Enter", "Choose or open driver"},
	{"r", "Refresh weekends or sessions"},
	{"Tab", "Switch timing / race control"},
	{"Space", "Pause or resume"},
	{"← →", "One lap in Race or Sprint"},
	{"← →", "60 seconds in timed sessions"},
	{"[ ]", "Set 1x, 2x, 5x or 10x"},
	{"Esc", "Back or cancel download"},
	{"?", "Toggle these keys"},
	{"q Ctrl+C", "Quit"},
}

func (m *model) helpLines() []string {
	lines := []string{"", "  " + bold.Render("term-f1   /   Keys"), ""}
	height := m.height - 5
	start := min(m.helpOffset, max(0, len(helpKeys)-height))
	for _, pair := range helpKeys[start:min(len(helpKeys), start+height)] {
		lines = append(lines, "  "+emphasis.Render(fmt.Sprintf("%-10s", pair[0]))+pair[1])
	}
	return append(lines, "", "  ↑↓ Scroll   ? or Esc Close")
}
