package tui

import (
	"fmt"
	"time"

	"term-f1/internal/replay"
)

type detail struct {
	samples []replay.Sample
	notice  string
	offset  int
}

func (d *detail) telemetry(at time.Time) string {
	if d.notice != "" {
		return "  " + d.notice
	}
	sample, ok := replay.SampleAt(d.samples, at)
	if !ok {
		return "  No telemetry at this time"
	}
	return fmt.Sprintf("  Speed %3s km/h     Throttle %3s%%     Brake %3s%%", reading(sample.Speed), reading(sample.Throttle), reading(sample.Brake))
}

func seconds(d time.Duration) string {
	if d <= 0 {
		return "·"
	}
	return fmt.Sprintf("%.3f", d.Seconds())
}

func (r *race) detailRows() []string {
	row := r.state.Tower[r.index()]
	lines := []string{"  " + bold.Render("Tire stints")}
	stints := row.Stints()
	for _, s := range stints {
		lines = append(lines, fmt.Sprintf("    %s  %-13s  Laps %2d–%-2d   %d laps at fit", compound(s.Compound), s.Compound, s.First, s.Last, s.Age))
	}
	if len(stints) == 0 {
		lines = append(lines, "    No stints recorded")
	}
	lines = append(lines, "", "  "+bold.Render("Pit stops"))
	stops := row.Stops(r.state.At)
	for _, s := range stops {
		lines = append(lines, fmt.Sprintf("    Lap %2d    %s UTC    Lane %s s    Stop %s s", s.Lap, s.At.UTC().Format("15:04:05"), seconds(s.Lane), seconds(s.Stationary)))
	}
	if len(stops) == 0 {
		lines = append(lines, "    No stops recorded")
	}
	lines = append(lines, "", "  "+bold.Render("Lap history"), "    LAP       TIME         S1         S2         S3")
	for i := len(row.History) - 1; i >= 0; i-- {
		lap := row.History[i]
		line := fmt.Sprintf("    %3d", lap.Number)
		for j, v := range lap.Times() {
			value := seconds(v)
			if j == 0 {
				value = lapTime(v)
			}
			line += "  " + highlight(fmt.Sprintf("%9s", value), v, row.Best[j], r.state.Best[j])
		}
		lines = append(lines, line)
	}
	if len(row.History) == 0 {
		lines = append(lines, "    Waiting for the first lap")
	}
	return lines
}

func (m *model) detailLines() []string {
	r := m.race
	d := r.state.Tower[r.index()].Driver
	title := fmt.Sprintf("  %s   #%d  %s   ·   %s", bold.Render(team(d.Code, d)), d.Number, d.Name, d.Team)
	lines := append(r.header(), "", title, r.detail.telemetry(r.state.At), "")
	rows := r.detailRows()
	height := m.height - len(lines) - 2
	start := min(r.detail.offset, max(0, len(rows)-height))
	lines = append(lines, rows[start:min(len(rows), start+height)]...)
	return append(lines, "", "  ↑↓ Scroll   Space Play/pause   ←→ Seek   [] Speed   ? Keys   Esc Race   q Quit")
}
