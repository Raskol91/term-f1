package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"term-f1/internal/replay"
)

func TestBrailleProjection(t *testing.T) {
	track := []replay.Point{{X: -10, Y: 10}, {X: 10, Y: 10}, {X: 10, Y: -10}, {X: -10, Y: -10}}
	p := project(track, 40, 10)
	x, y := p.dot(track[0])
	u, v := p.dot(track[2])
	if u-x != v-y || x+u != 79 || y+v != 39 || u-x != 35 {
		t.Fatal(x, y, u, v)
	}
	cells := traceTrack([]replay.Point{{X: 0, Y: 0}, {X: 1, Y: 0}, {X: 1, Y: -3}, {X: 0, Y: -3}}, projection{scale: 1}, 1, 1)
	if cells[0] != 255 {
		t.Fatalf("expected all eight Braille dots, got %08b", cells[0])
	}
}

func TestLabelAndGrid(t *testing.T) {
	track := []replay.Point{{X: -100}, {Y: 20}, {X: 100}, {Y: -20}}
	r := &race{engine: &replay.Engine{Track: track}}
	for n := range 20 {
		code := "OTH"
		if n == 0 {
			code = "VER"
		} else if n == 1 {
			code = "NOR"
		}
		d := &replay.Driver{Number: n, Code: code, Color: "4781D7"}
		r.state.Tower = append(r.state.Tower, replay.Entry{Driver: d, Active: true, Point: track[(n%2)*2]})
	}
	for selected, code := range []string{"VER", "NOR"} {
		r.selected = selected
		lines := r.trackMap(36, 12)
		for _, line := range lines {
			if ansi.StringWidth(line) != 36 {
				t.Fatalf("width %d, %q", ansi.StringWidth(line), line)
			}
		}
		raw := strings.Join(lines, "\n")
		plain := ansi.Strip(raw)
		if strings.Count(plain, "●") != 19 || strings.Count(plain, "◉") != 1 || !strings.Contains(plain, code) || strings.Contains(plain, "OTH") || strings.Contains(plain, []string{"NOR", "VER"}[selected]) || raw == plain {
			t.Fatal(plain)
		}
	}
}
