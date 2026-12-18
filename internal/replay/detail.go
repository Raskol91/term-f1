package replay

import "time"

// SampleAt finds the last known reading without carrying stale telemetry
// through a red flag or a long gap in the feed.
func SampleAt(samples []Sample, at time.Time) (Sample, bool) {
	rows := through(samples, at, func(s Sample) time.Time { return s.At })
	if len(rows) == 0 {
		return Sample{}, false
	}
	s := rows[len(rows)-1]
	return s, at.Sub(s.At) <= 3*time.Second
}

// Stops returns completed pit visits in this replay snapshot.
func (e Entry) Stops(at time.Time) []Stop {
	return through(e.Driver.Stops, at, func(s Stop) time.Time { return s.At })
}

// Stints returns sets fitted so far, hiding the length of the current stint.
func (e Entry) Stints() []Stint {
	var stints []Stint
	for _, s := range e.Driver.Stints {
		if s.First > e.Lap {
			break
		}
		if s.Last > e.Lap || s.Last == 0 {
			s.Last = e.Lap
		}
		stints = append(stints, s)
	}
	return stints
}
