package replay

import (
	"testing"
	"time"
)

func testRace() *Engine {
	t := time.Date(2025, 9, 7, 13, 3, 34, 0, time.UTC)
	return New(&Recording{
		Session: Session{Name: "Race", Start: t.Add(-3 * time.Minute), End: t.Add(2 * time.Hour)},
		Drivers: []Driver{
			{Number: 4, Positions: []Position{{t.Add(-time.Hour), 2}, {t.Add(85 * time.Second), 1}},
				Laps: []Lap{{Number: 1, Start: t, Duration: 81 * time.Second}, {Number: 2, Start: t.Add(81 * time.Second), Duration: 75 * time.Second}}},
			{Number: 1, Positions: []Position{{t.Add(-time.Hour), 1}, {t.Add(85 * time.Second), 2}},
				Gaps:   []Gap{{At: t.Add(90 * time.Second), Leader: "+0.403"}},
				Stints: []Stint{{1, 2, 3, "MEDIUM"}},
				Laps:   []Lap{{Number: 1, Start: t, Duration: 80 * time.Second, Sectors: [3]time.Duration{25 * time.Second}}, {Number: 2, Start: t.Add(80 * time.Second), Duration: 80 * time.Second}}},
		},
	})
}

func TestTimeline(t *testing.T) {
	e := testRace()
	if e.Start.Sub(e.Data.Session.Start) != 3*time.Minute || e.End.Sub(e.Start) != 160*time.Second {
		t.Fatal(e.Start, e.End)
	}
	later := e.At(e.Start.Add(100 * time.Second))
	if later.Lap != 2 || later.Total != 2 || later.Tower[0].Driver.Number != 4 || later.Tower[1].Gap.Leader != "+0.403" || later.Tower[1].Age != 4 || later.Best[0] != 80*time.Second || later.Best[1] != 25*time.Second {
		t.Fatal(later)
	}
	early := e.At(e.Start.Add(60 * time.Second))
	if early.Lap != 1 || early.Tower[0].Driver.Number != 1 || early.Tower[0].Gap.Leader != "" || len(early.Tower[0].History) > 0 || early.Best[0] != 0 {
		t.Fatal(early)
	}
	if last := e.At(e.End); last.Best[0] != 75*time.Second || len(last.Tower[1].History) != 2 {
		t.Fatal(last)
	}
}
