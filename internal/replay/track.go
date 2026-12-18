package replay

import (
	"math"
	"slices"
	"sort"
	"time"
)

// Use a fast, continuous lap from this session. Reject pit visits, jumps
// and incomplete traces rather than joining distant parts of the circuit.
func outline(drivers []Driver) []Point {
	var best []Point
	var fastest time.Duration
	for _, d := range drivers {
		for _, lap := range d.Laps {
			if lap.Duration <= 0 || lap.Out || (fastest > 0 && lap.Duration >= fastest) {
				continue
			}
			if slices.ContainsFunc(d.Stops, func(stop Stop) bool { return stop.Lap == lap.Number }) {
				continue
			}
			from := sort.Search(len(d.Locations), func(i int) bool { return !d.Locations[i].At.Before(lap.Start) })
			trace := through(d.Locations[from:], lap.Start.Add(lap.Duration), locationTime)
			if !complete(trace, lap) {
				continue
			}
			fastest = lap.Duration
			best = make([]Point, len(trace))
			for i, p := range trace {
				best[i] = p.Point
			}
		}
	}
	return best
}

func complete(trace []Location, lap Lap) bool {
	if len(trace) < 40 || trace[0].At.Sub(lap.Start) > 2*time.Second || lap.Start.Add(lap.Duration).Sub(trace[len(trace)-1].At) > 2*time.Second {
		return false
	}
	var length, jump float64
	for i, p := range trace {
		if p.X == 0 && p.Y == 0 {
			return false
		}
		prev := trace[(i+len(trace)-1)%len(trace)]
		if p.At.Sub(prev.At) > 3*time.Second {
			return false
		}
		distance := math.Hypot(p.X-prev.X, p.Y-prev.Y)
		length += distance
		jump = max(jump, distance)
	}
	return length > 0 && jump < length*0.05
}

func locationTime(l Location) time.Time { return l.At }

func carAt(points []Location, at time.Time) (Point, bool) {
	n := len(through(points, at, locationTime))
	if n == 0 {
		return Point{}, false
	}
	a := points[n-1]
	if at.Sub(a.At) > 3*time.Second {
		return Point{}, false
	}
	if n == len(points) || points[n].At.Sub(a.At) > time.Second {
		return a.Point, true
	}
	b := points[n]
	fraction := float64(at.Sub(a.At)) / float64(b.At.Sub(a.At))
	return Point{X: a.X + (b.X-a.X)*fraction, Y: a.Y + (b.Y-a.Y)*fraction}, true
}
