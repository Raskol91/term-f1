package replay

import (
	"testing"
	"time"
)

func TestClock(t *testing.T) {
	e := testRace()
	c := e.Play()
	for _, want := range []int{2, 5, 10, 10} {
		c.Step(1)
		if c.Speed() != want {
			t.Fatal(c.Speed())
		}
	}
	c.Advance(time.Second)
	c.Toggle()
	c.Advance(time.Minute)
	if c.At.Sub(e.Start) != 10*time.Second {
		t.Fatal(c.At)
	}
	c.Seek(1)
	if c.At.Sub(e.Start) != 80*time.Second || !c.Paused {
		t.Fatal(c)
	}
	c.Seek(-1)
	c.Seek(-1)
	if !c.At.Equal(e.Start) {
		t.Fatal(c)
	}
	c.Toggle()
	c.Advance(time.Minute)
	if !c.Paused || !c.At.Equal(e.End) {
		t.Fatal(c)
	}
	c.Toggle()
	if c.Paused || !c.At.Equal(e.Start) {
		t.Fatal(c)
	}
	e.Data.Session.Name = "Sprint Qualifying"
	c = New(e.Data).Play()
	c.Seek(1)
	if c.At.Sub(e.Data.Session.Start) != time.Minute {
		t.Fatal(c)
	}
	c.Seek(-1)
	c.Seek(-1)
	if !c.At.Equal(e.Data.Session.Start) {
		t.Fatal(c)
	}
}
