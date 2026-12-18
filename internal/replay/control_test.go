package replay

import (
	"testing"
	"time"
)

func TestFlagsAndWeather(t *testing.T) {
	e := testRace()
	e.Data.Messages = []Message{
		{Flag: "DOUBLE YELLOW", Sector: 3}, {Flag: "YELLOW", Sector: 4}, {Flag: "CLEAR", Sector: 3},
		{Text: "VIRTUAL SAFETY CAR DEPLOYED"}, {Flag: "CLEAR", Sector: 4}, {Text: "VIRTUAL SAFETY CAR ENDING"},
		{Flag: "GREEN", Scope: "Track"}, {Text: "SAFETY CAR DEPLOYED"}, {Text: "SAFETY CAR IN THIS LAP"},
		{Flag: "RED"}, {Flag: "GREEN", Text: "GREEN LIGHT - PIT EXIT OPEN"}, {Text: "SESSION RESUMED"},
	}
	for i := range e.Data.Messages {
		e.Data.Messages[i].At = e.Start.Add(time.Duration(i) * time.Second)
	}
	e.Data.Weather = []Weather{{At: e.Start, Rain: "0"}, {At: e.Start.Add(5 * time.Second), Rain: "1"}}
	for i, want := range []string{"Yellow", "Yellow", "Yellow", "VSC", "VSC", "VSC", "Green", "SC", "SC", "Red Flag", "Red Flag", "Green"} {
		state := e.At(e.Data.Messages[i].At)
		if state.Status != want || len(state.Messages) != i+1 || (state.Weather.Rain == "1") != (i >= 5) {
			t.Fatal(i, state)
		}
	}
	if s := e.At(e.Start.Add(-time.Second)); len(s.Messages) > 0 || s.Status != "Green" || s.Weather.Rain != "" {
		t.Fatal(s)
	}
}
