package tui

import (
	"strings"
	"testing"
	"time"

	"term-f1/internal/replay"
)

func TestDriverDetailFollowsSeek(t *testing.T) {
	t0 := time.Unix(0, 0)
	m := newModel(t.Context(), t.TempDir())
	m.width, m.height = 105, 26
	m.race = newRace(&replay.Recording{
		Session: replay.Session{Name: "Practice 1", Start: t0, End: t0.Add(time.Hour)},
		Drivers: []replay.Driver{{Number: 1, Code: "VER", Name: "Max VERSTAPPEN",
			Laps:   []replay.Lap{{Number: 1, Start: t0, Duration: 59 * time.Second, Sectors: [3]time.Duration{20 * time.Second}}, {Number: 2, Start: t0.Add(59 * time.Second)}},
			Stops:  []replay.Stop{{At: t0.Add(45 * time.Second), Lap: 1, Stationary: 2 * time.Second}},
			Stints: []replay.Stint{{First: 1, Last: 1, Compound: "MEDIUM"}, {First: 2, Last: 14, Compound: "HARD"}},
		}},
	})
	cmd := m.raceKey("enter")
	if cmd == nil || !strings.Contains(m.View().Content, "Loading telemetry") {
		t.Fatal(m.View().Content)
	}
	id := m.loader.id
	m.loaded(loadMsg{id: id, samples: []replay.Sample{{At: t0, Speed: "0"}, {At: t0.Add(time.Minute), Speed: "301", Throttle: "100", Brake: "0"}}})
	m.raceKey("right")
	view := m.View().Content
	for _, s := range []string{"301 km/h", "0:59.000", "20.000", "Stop 2.000", "HARD"} {
		if !strings.Contains(view, s) {
			t.Fatalf("missing %q in %s", s, view)
		}
	}
	m.raceKey("left")
	view = m.View().Content
	if strings.Contains(view, "HARD") || strings.Contains(view, "301 km/h") || strings.Contains(view, "Stop 2.000") {
		t.Fatal(view)
	}
	m.raceKey("esc")
	m.raceKey("enter")
	m.raceKey("esc")
	m.loaded(loadMsg{id: id, samples: []replay.Sample{{Speed: "301"}}})
	if m.race.detail != nil {
		t.Fatal("stale telemetry reopened detail")
	}
}
