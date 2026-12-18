package replay

import (
	"math"
	"testing"
	"time"
)

func TestTraceAndInterpolation(t *testing.T) {
	start := time.Unix(0, 0)
	d := Driver{Laps: []Lap{{Start: start, Number: 2, Duration: time.Minute}}}
	for i := range 240 {
		angle := float64(i) * math.Pi / 120
		d.Locations = append(d.Locations, Location{At: start.Add(time.Duration(i) * 250 * time.Millisecond), Point: Point{X: 100 * math.Cos(angle), Y: 100 * math.Sin(angle)}})
	}
	if track := outline([]Driver{d}); len(track) != 240 {
		t.Fatal(len(track))
	}
	p, ok := carAt(d.Locations, start.Add(125*time.Millisecond))
	if !ok || p.Y != d.Locations[1].Y/2 {
		t.Fatal(p)
	}
	d.Locations[10].X = 8000
	if track := outline([]Driver{d}); len(track) > 0 {
		t.Fatal("accepted location spike")
	}
	d.Locations[10] = d.Locations[9]
	d.Stops = []Stop{{Lap: 2}}
	if track := outline([]Driver{d}); len(track) > 0 {
		t.Fatal("accepted pit lane")
	}
}
