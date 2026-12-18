// Package replay models historical sessions and their time series.
package replay

import "time"

// Meeting identifies a race weekend.
type Meeting struct {
	Key           int
	Name, Circuit string
	Start         time.Time
}

// Session describes one completed event at a meeting.
type Session struct {
	Meeting    Meeting
	Key        int
	Name       string
	Start, End time.Time
}

// Raced reports whether progress is measured in laps.
func (s Session) Raced() bool { return s.Name == "Race" || s.Name == "Sprint" }

// Recording holds chronological observations grouped by driver.
type Recording struct {
	Session  Session
	Drivers  []Driver
	Messages []Message
	Weather  []Weather
}

// Driver pairs an entrant with the data recorded for that car.
type Driver struct {
	Number                  int
	Code, Name, Team, Color string
	Positions               []Position
	Gaps                    []Gap
	Laps                    []Lap
	Stints                  []Stint
	Stops                   []Stop
	Locations               []Location
}

// Position is a change in the running order.
type Position struct {
	At   time.Time
	Rank int
}

// Gap contains the reported differences to the leader and previous car.
type Gap struct {
	At            time.Time
	Leader, Ahead string
}

// Lap measures a driver's lap and sectors. Zero means no time was recorded.
type Lap struct {
	Start    time.Time
	Number   int
	Duration time.Duration
	Sectors  [3]time.Duration
	Out      bool
}

// Stint describes the laps on a single set of tires.
type Stint struct {
	First, Last, Age int
	Compound         string
}

// Stop records time in the pit lane and at the box.
type Stop struct {
	At               time.Time
	Lap              int
	Lane, Stationary time.Duration
}

// Point is a location in the circuit's local coordinate system.
type Point struct{ X, Y float64 }

// Location is a car position at a known instant.
type Location struct {
	At time.Time
	Point
}

// Message is a race control announcement.
type Message struct {
	At                time.Time
	Flag, Text, Scope string
	Sector            int
}

// Weather is a trackside observation. Empty readings are unavailable.
type Weather struct {
	At               time.Time
	Air, Track, Rain string
}

// Sample holds one car's telemetry at an instant.
type Sample struct {
	At                     time.Time
	Speed, Throttle, Brake string
}
