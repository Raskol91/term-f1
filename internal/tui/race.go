package tui

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"term-f1/internal/replay"
)

type race struct {
	engine   *replay.Engine
	clock    replay.Clock
	feed     bool
	scroll   int
	state    replay.State
	last     time.Time
	selected int
	detail   *detail
}

func newRace(data *replay.Recording) *race {
	e := replay.New(data)
	state := e.At(e.Start)
	selected := state.Tower[0].Driver.Number
	for _, row := range state.Tower {
		if row.Active {
			selected = row.Driver.Number
			break
		}
	}
	return &race{engine: e, clock: e.Play(), state: state, last: time.Now(), selected: selected}
}

type tick struct {
	race *race
	now  time.Time
}

func (r *race) next() tea.Cmd {
	return tea.Tick(100*time.Millisecond, func(t time.Time) tea.Msg { return tick{r, t} })
}

func (r *race) advance(now time.Time) tea.Cmd {
	if now.After(r.last) {
		r.clock.Advance(now.Sub(r.last))
		r.last = now
		if !r.state.At.Equal(r.clock.At) {
			before := len(r.state.Messages)
			r.state = r.engine.At(r.clock.At)
			if r.scroll > 0 {
				r.scroll += len(r.state.Messages) - before
			}
		}
	}
	return r.next()
}

func (r *race) index() int {
	for i, d := range r.state.Tower {
		if d.Driver.Number == r.selected {
			return i
		}
	}
	return 0
}

func (m *model) raceKey(key string) tea.Cmd {
	r := m.race
	if r.detail != nil {
		switch key {
		case "esc":
			m.loader.stop()
			r.detail = nil
			return nil
		case "up", "down":
			step := 1
			if key == "up" {
				step = -1
			}
			r.detail.offset = max(0, min(len(r.detailRows())-(m.height-9), r.detail.offset+step))
			return nil
		case "tab", "enter":
			return nil
		}
	}
	switch key {
	case "esc":
		m.race = nil
	case "tab":
		r.feed = !r.feed
	case "enter":
		if !r.feed {
			return m.openDriver()
		}
	case "space", " ":
		r.clock.Toggle()
		r.scroll = 0
		r.last = time.Now()
		r.state = r.engine.At(r.clock.At)
	case "[", "]", "left", "right":
		step := 1
		if key == "[" || key == "left" {
			step = -1
		}
		if key == "[" || key == "]" {
			r.clock.Step(step)
		} else {
			r.clock.Seek(step)
			r.scroll = 0
			if r.detail != nil {
				r.detail.offset = 0
			}
			r.last = time.Now()
			r.state = r.engine.At(r.clock.At)
		}
	case "up", "down":
		if r.feed {
			if key == "up" {
				r.scroll = max(0, r.scroll-1)
			} else {
				r.scroll = min(max(0, len(r.state.Messages)-1), r.scroll+1)
			}
			return nil
		}
		i := r.index()
		if key == "up" {
			i = max(0, i-1)
		} else {
			i = min(len(r.state.Tower)-1, i+1)
		}
		r.selected = r.state.Tower[i].Driver.Number
	}
	return nil
}

func clock(d time.Duration) string {
	return fmt.Sprintf("%02d:%02d:%02d", int(d/time.Hour), int(d/time.Minute)%60, int(d/time.Second)%60)
}

func (r *race) header() []string {
	s := r.engine.Data.Session
	progress := clock(r.state.At.Sub(r.engine.Start))
	if s.Raced() {
		progress = fmt.Sprintf("Lap %d / %d", r.state.Lap, r.state.Total)
	}
	mode := "Playing"
	if r.state.At.Equal(r.engine.End) {
		mode = "Finished"
	} else if r.clock.Paused {
		mode = "Paused"
	}
	return []string{
		"  " + bold.Render(s.Meeting.Circuit) + "   " + s.Meeting.Name + "   ·   " + s.Name,
		fmt.Sprintf("  %s   %dx   %s   %s", emphasis.Render(progress), r.clock.Speed(), mode, badge(r.state.Status)),
		weather(r.state.Weather),
	}
}

var border = lipgloss.NewStyle().Foreground(lipgloss.Color("245"))

func panel(title string, width int, rows []string) []string {
	inner := width - 2
	title = ansi.Truncate(title, width-5, "…")
	top := border.Render("╭─ ") + title + border.Render(" "+strings.Repeat("─", width-5-ansi.StringWidth(title))+"╮")
	side := border.Render("│")
	lines := make([]string, 0, len(rows)+2)
	lines = append(lines, top)
	for _, row := range rows {
		row = ansi.Truncate(row, inner, "…")
		lines = append(lines, side+row+strings.Repeat(" ", inner-ansi.StringWidth(row))+side)
	}
	return append(lines, border.Render("╰"+strings.Repeat("─", inner)+"╯"))
}

func (m *model) raceLines() []string {
	r := m.race
	const timingWidth = 50
	width := m.width - 1
	trackWidth := width - timingWidth - 1
	lines := append(r.header(), "")
	// Allow four border rows, the timing column headings and the footer.
	available := m.height - len(lines) - 6
	feedHeight := min(7, max(3, available-len(r.state.Tower)))
	height := available - feedHeight
	selected := r.index()
	start := max(0, min(selected-height/2, len(r.state.Tower)-height))
	rows := make([]string, height+1)
	rows[0] = towerHead
	for i, entry := range r.state.Tower[start:min(start+height, len(r.state.Tower))] {
		rows[i+1] = r.towerRow(entry)
	}

	timingTitle, feedTitle := emphasis, bold
	if r.feed {
		timingTitle, feedTitle = bold, emphasis
	}
	title := bold.Render("Track")
	if row := r.state.Tower[selected]; !row.Active {
		title += "  " + row.Driver.Code + " location unavailable"
	}
	timing := panel(timingTitle.Render("Timing"), timingWidth, rows)
	track := panel(title, trackWidth, r.trackMap(trackWidth-2, len(rows)))
	for i := range timing {
		lines = append(lines, timing[i]+" "+track[i])
	}
	lines = append(lines, panel(feedTitle.Render("Race control"), width, r.messages(width-3, feedHeight))...)
	return append(lines, "  ↑↓ Move  Tab Focus  Enter Driver  Space Play  ←→ Seek  [] Speed  ? Help  Esc  q Quit")
}

const towerHead = "     P  CAR       GAP      INT  TYRE       LAST"

func color(s, c string) string { return lipgloss.NewStyle().Foreground(lipgloss.Color(c)).Render(s) }

func team(s string, d *replay.Driver) string {
	if _, err := strconv.ParseUint(d.Color, 16, 24); err != nil || len(d.Color) != 6 {
		return s
	}
	return color(s, "#"+d.Color)
}

func compound(name string) string {
	switch name {
	case "SOFT":
		return color("S", "#ff555f")
	case "MEDIUM":
		return color("M", "#ffd451")
	case "HARD":
		return color("H", "#ffffff")
	case "INTERMEDIATE", "INTER":
		return color("I", "#49dd83")
	case "WET":
		return color("W", "#459aff")
	}
	return "·"
}

func reading(s string) string {
	if s == "" {
		return "·"
	}
	return s
}

func lapTime(t time.Duration) string {
	if t <= 0 {
		return "·"
	}
	return fmt.Sprintf("%d:%02d.%03d", int(t/time.Minute), int(t/time.Second)%60, t.Milliseconds()%1000)
}

func highlight(label string, v, personal, overall time.Duration) string {
	if v > 0 && v == overall {
		return color(label, "#cc80ff")
	}
	if v > 0 && v == personal {
		return color(label, "#51dc91")
	}
	return label
}

func (r *race) towerRow(d replay.Entry) string {
	marker := " "
	if d.Driver.Number == r.selected {
		marker = emphasis.Render("›")
	}
	gap, interval := reading(d.Gap.Leader), reading(d.Gap.Ahead)
	pos := "·"
	if d.Rank > 0 {
		pos = strconv.Itoa(d.Rank)
	}
	if d.Rank == 1 {
		gap, interval = "Leader", "·"
	}
	tyre := "  · "
	if d.Compound != "" {
		tyre = compound(d.Compound) + fmt.Sprintf("%3d", d.Age)
	}
	var last time.Duration
	if len(d.History) > 0 {
		last = d.History[len(d.History)-1].Duration
	}
	return fmt.Sprintf("  %s %2s  %s %9s %8s  %s  %s", marker, pos, team(fmt.Sprintf("%-3s", d.Driver.Code), d.Driver), gap, interval, tyre, highlight(fmt.Sprintf("%9s", lapTime(last)), last, d.Best[0], r.state.Best[0]))
}
