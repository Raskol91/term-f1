package replay

import "time"

// Bounds aligns a race to its first lap and follows the last finisher.
// Timed sessions retain the session clock, including gaps between runs.
func (r *Recording) Bounds() (time.Time, time.Time) {
	start, end := r.Session.Start, r.Session.End
	for _, msg := range r.Messages {
		if msg.Text == "SESSION STARTED" && msg.At.After(start) && msg.At.Before(end) {
			start = msg.At
			break
		}
	}
	var first, last time.Time
	for _, d := range r.Drivers {
		for _, l := range d.Laps {
			if l.Start.Before(r.Session.Start.Add(-time.Minute)) {
				continue
			}
			if first.IsZero() || l.Start.Before(first) {
				first = l.Start
			}
			if t := l.Start.Add(l.Duration); t.After(last) {
				last = t
			}
		}
	}
	if r.Session.Raced() && !first.IsZero() && last.After(first) {
		return first, last
	}
	if last.After(end) {
		end = last
	}
	return start, end
}
