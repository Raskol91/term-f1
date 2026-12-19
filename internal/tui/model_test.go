package tui

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"term-f1/internal/replay"
)

func TestReplayKeysAndResize(t *testing.T) {
	m := newModel(t.Context(), t.TempDir())
	key := func(k rune) { m.Update(tea.KeyPressMsg{Code: k}) }
	size := func(w, h int) string {
		m.Update(tea.WindowSizeMsg{Width: w, Height: h})
		v := m.View()
		if !v.AltScreen || len(strings.Split(v.Content, "\n")) > h {
			t.Fatal(v.Content)
		}
		for _, line := range strings.Split(v.Content, "\n") {
			if ansi.StringWidth(line) > w {
				t.Fatalf("row exceeds %d: %q", w, line)
			}
		}
		return ansi.Strip(v.Content)
	}
	start := time.Unix(0, 0)
	m.race = newRace(&replay.Recording{
		Session:  replay.Session{Name: "Qualifying", Start: start, End: start.Add(time.Hour)},
		Drivers:  []replay.Driver{{Number: 4, Code: "NOR"}, {Number: 1, Code: "VER", Locations: []replay.Location{{At: start, Point: replay.Point{X: 5}}}}},
		Messages: []replay.Message{{At: start, Text: "First"}, {At: start, Text: "Second"}},
	})
	if m.race.selected != 1 {
		t.Fatal("expected a car with a location")
	}
	if v := size(87, 24); !strings.Contains(v, "Resize") {
		t.Fatal(v)
	}
	if v := size(88, 24); !strings.Contains(v, "Timing") || strings.Index(v, "Second") > strings.Index(v, "First") {
		t.Fatal(v)
	}
	key(tea.KeySpace)
	key(']')
	key(tea.KeyRight)
	key(tea.KeyUp)
	if v := size(120, 32); !strings.Contains(v, "00:01:00   2x   Paused") || !strings.Contains(v, "NOR location unavailable") {
		t.Fatal(v)
	}
	key(tea.KeyTab)
	key(tea.KeyDown)
	if m.race.scroll != 1 || m.race.selected != 4 {
		t.Fatal("feed focus moved the driver")
	}
	key('?')
	if v := size(42, 10); !strings.Contains(v, "Keys") {
		t.Fatal(v)
	}
	key(tea.KeyEsc)
	if m.race == nil || m.help {
		t.Fatal("back did not close help")
	}
	key(tea.KeyEsc)
	if v := size(48, 14); !strings.Contains(v, "Season") {
		t.Fatal(v)
	}
	for _, press := range []tea.KeyPressMsg{{Code: 'q'}, {Code: 'c', Mod: tea.ModCtrl}} {
		_, cmd := m.Update(press)
		if _, ok := cmd().(tea.QuitMsg); !ok {
			t.Fatal(press)
		}
	}
}

func TestCancelThenRetry(t *testing.T) {
	m := newModel(t.Context(), t.TempDir())
	m.pick("enter")
	old := m.loader.id
	m.pick("esc")
	m.pick("enter")
	defer m.loader.stop()
	m.loaded(loadMsg{id: old, meetings: []replay.Meeting{{Name: "Late response"}}})
	if m.picker.level != season || m.loader.cancel == nil {
		t.Fatal("stale result interrupted the retry")
	}
}

func TestRacePanelBorders(t *testing.T) {
	m := newModel(t.Context(), t.TempDir())
	m.race = newRace(&replay.Recording{
		Drivers:  []replay.Driver{{Number: 4, Code: "NOR", Color: "FF8700"}},
		Messages: []replay.Message{{Text: strings.Repeat("TRACK LIMITS ", 12)}},
	})
	for _, size := range [][2]int{{88, 24}, {120, 35}} {
		m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		view := ansi.Strip(m.View().Content)
		for _, title := range []string{"╭─ Timing ", "╭─ Track  NOR location unavailable", "╭─ Race control "} {
			if !strings.Contains(view, title) {
				t.Fatalf("missing %q at %v\n%s", title, size, view)
			}
		}
		if strings.Count(view, "╯") != 3 || !strings.Contains(view, "╯ ╰") {
			t.Fatalf("incomplete borders at %v\n%s", size, view)
		}
		for _, line := range strings.Split(view, "\n") {
			if strings.HasPrefix(line, "│") && (!strings.HasSuffix(line, "│") || ansi.StringWidth(line) != size[0]-1) {
				t.Fatalf("misaligned panel at %v: %q", size, line)
			}
		}
	}
}
