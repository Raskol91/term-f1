package replay

import (
	"cmp"
	"slices"
	"sort"
	"time"
)

// Engine indexes the recording by the first car to begin each lap.
type Engine struct {
	Data       *Recording
	Start, End time.Time
	Track      []Point
	laps       []Lap
}

// New prepares the session timeline for playback and random access.
func New(data *Recording) *Engine {
	start, end := data.Bounds()
	e := &Engine{Data: data, Start: start, End: end, Track: outline(data.Drivers)}
	if data.Session.Raced() {
		first := map[int]Lap{}
		for _, d := range data.Drivers {
			for _, l := range d.Laps {
				if l.Start.Before(start) || l.Start.After(end) {
					continue
				}
				if prev, ok := first[l.Number]; !ok || l.Start.Before(prev.Start) {
					first[l.Number] = l
				}
			}
		}
		for _, l := range first {
			e.laps = append(e.laps, l)
		}
		slices.SortFunc(e.laps, func(a, b Lap) int { return a.Start.Compare(b.Start) })
	}
	return e
}

// Times holds a lap time followed by its three sector times.
type Times [4]time.Duration

// Times returns all four recorded durations for comparison.
func (l Lap) Times() Times { return Times{l.Duration, l.Sectors[0], l.Sectors[1], l.Sectors[2]} }

func (t *Times) include(l Lap) {
	for i, v := range l.Times() {
		if v > 0 && (t[i] == 0 || v < t[i]) {
			t[i] = v
		}
	}
}

// Entry is a timing tower row with only completed lap history.
type Entry struct {
	Driver         *Driver
	Rank, Lap, Age int
	Gap            Gap
	Compound       string
	History        []Lap
	Best           Times
	Point          Point
	Active         bool
}

// State is a snapshot of a replay at a single timestamp.
type State struct {
	At         time.Time
	Lap, Total int
	Tower      []Entry
	Best       Times
	Messages   []Message
	Weather    Weather
	Status     string
}

// through returns the observations up to and including at.
func through[T any](rows []T, at time.Time, stamp func(T) time.Time) []T {
	n := sort.Search(len(rows), func(i int) bool { return stamp(rows[i]).After(at) })
	return rows[:n]
}

func lapStart(l Lap) time.Time { return l.Start }

// At evaluates the same state regardless of playback direction.
func (e *Engine) At(at time.Time) State {
	state := State{At: at, Tower: make([]Entry, 0, len(e.Data.Drivers))}
	state.Messages = through(e.Data.Messages, at, func(m Message) time.Time { return m.At })
	state.Status = trackStatus(state.Messages)
	if obs := through(e.Data.Weather, at, func(w Weather) time.Time { return w.At }); len(obs) > 0 {
		state.Weather = obs[len(obs)-1]
	}
	if len(e.laps) > 0 {
		current := through(e.laps, at, lapStart)
		state.Lap = e.laps[max(0, len(current)-1)].Number
		state.Total = e.laps[len(e.laps)-1].Number
	}
	for i := range e.Data.Drivers {
		d := &e.Data.Drivers[i]
		row := Entry{Driver: d}
		row.Point, row.Active = carAt(d.Locations, at)
		if positions := through(d.Positions, at, func(p Position) time.Time { return p.At }); len(positions) > 0 {
			row.Rank = positions[len(positions)-1].Rank
		}
		if gaps := through(d.Gaps, at, func(g Gap) time.Time { return g.At }); len(gaps) > 0 {
			row.Gap = gaps[len(gaps)-1]
		}
		started := through(d.Laps, at, lapStart)
		if n := len(started); n > 0 {
			last := started[n-1]
			row.Lap = last.Number
			// Location feeds can keep repeating a retired car's garage position.
			if e.Data.Session.Raced() && n == len(d.Laps) && at.Sub(last.Start) > max(last.Duration+20*time.Second, 2*time.Minute) {
				row.Active = false
			}
			if last.Duration <= 0 || last.Start.Add(last.Duration).After(at) {
				n--
			}
			row.History = started[:n]
			for _, l := range row.History {
				row.Best.include(l)
				state.Best.include(l)
			}
		}
		for _, st := range d.Stints {
			if st.First <= row.Lap && (st.Last == 0 || st.Last >= row.Lap) {
				row.Compound = st.Compound
				row.Age = st.Age + row.Lap - st.First
			}
		}
		state.Tower = append(state.Tower, row)
	}
	slices.SortStableFunc(state.Tower, func(a, b Entry) int {
		if a.Rank == 0 || b.Rank == 0 {
			return cmp.Compare(b.Rank, a.Rank)
		}
		return cmp.Compare(a.Rank, b.Rank)
	})
	return state
}
