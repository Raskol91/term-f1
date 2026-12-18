package replay

import "time"

var speeds = [...]int{1, 2, 5, 10}

// Clock tracks replay time independently of the terminal's frame rate.
type Clock struct {
	engine *Engine
	At     time.Time
	Paused bool
	speed  int
}

// Play starts a clock at the first replay timestamp.
func (e *Engine) Play() Clock { return Clock{engine: e, At: e.Start} }

// Speed returns the current playback multiplier.
func (c Clock) Speed() int { return speeds[c.speed] }

// Step changes playback speed by one setting in either direction.
func (c *Clock) Step(direction int) { c.speed = max(0, min(len(speeds)-1, c.speed+direction)) }

// Toggle resumes from the start when the replay has ended.
func (c *Clock) Toggle() {
	if c.At.Equal(c.engine.End) {
		c.At = c.engine.Start
	}
	c.Paused = !c.Paused
}

// Advance applies elapsed wall time to a running clock.
func (c *Clock) Advance(elapsed time.Duration) {
	if !c.Paused && elapsed > 0 {
		c.set(c.At.Add(elapsed * time.Duration(c.Speed())))
	}
}

// Seek jumps to the adjacent lap start, or by one minute in a timed session.
func (c *Clock) Seek(direction int) {
	laps := c.engine.laps
	if len(laps) == 0 {
		c.set(c.At.Add(time.Duration(direction) * time.Minute))
		return
	}
	i := len(through(laps, c.At, lapStart)) - 1 + direction
	switch {
	case i < 0:
		c.set(c.engine.Start)
	case i >= len(laps):
		c.set(c.engine.End)
	default:
		c.set(laps[i].Start)
	}
}

func (c *Clock) set(t time.Time) {
	switch {
	case t.Before(c.engine.Start):
		c.At = c.engine.Start
	case !t.Before(c.engine.End):
		c.At = c.engine.End
		c.Paused = true
	default:
		c.At = t
	}
}
