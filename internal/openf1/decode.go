package openf1

import (
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"term-f1/internal/replay"
)

type gap string

func (g *gap) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		*g = ""
		return nil
	}
	if b[0] == '"' {
		var s string
		if err := json.Unmarshal(b, &s); err != nil {
			return err
		}
		*g = gap(clean(s))
		return nil
	}
	n, err := strconv.ParseFloat(string(b), 64)
	if err != nil {
		return err
	}
	*g = gap(fmt.Sprintf("%+.3f", n))
	return nil
}

func duration(s float64) time.Duration { return time.Duration(s*1000+0.5) * time.Millisecond }

type row struct {
	Driver     int         `json:"driver_number"`
	At         time.Time   `json:"date"`
	Code       string      `json:"name_acronym"`
	Name       string      `json:"full_name"`
	Team       string      `json:"team_name"`
	Color      string      `json:"team_colour"`
	Rank       int         `json:"position"`
	Leader     gap         `json:"gap_to_leader"`
	Ahead      gap         `json:"interval"`
	Lap        int         `json:"lap_number"`
	Start      time.Time   `json:"date_start"`
	Duration   float64     `json:"lap_duration"`
	S1         float64     `json:"duration_sector_1"`
	S2         float64     `json:"duration_sector_2"`
	S3         float64     `json:"duration_sector_3"`
	Out        bool        `json:"is_pit_out_lap"`
	Compound   string      `json:"compound"`
	First      int         `json:"lap_start"`
	Last       int         `json:"lap_end"`
	Age        int         `json:"tyre_age_at_start"`
	Lane       float64     `json:"pit_duration"`
	Stationary float64     `json:"stop_duration"`
	Flag       string      `json:"flag"`
	Text       string      `json:"message"`
	Scope      string      `json:"scope"`
	Sector     int         `json:"sector"`
	Air        json.Number `json:"air_temperature"`
	Track      json.Number `json:"track_temperature"`
	Rain       json.Number `json:"rainfall"`
}

type decoder struct {
	data  *replay.Recording
	index map[int]int
}

func (d decoder) decode(path string, b []byte) error {
	if path == "location" {
		var rows []struct {
			Driver int       `json:"driver_number"`
			At     time.Time `json:"date"`
			X, Y   *float64
		}
		if err := json.Unmarshal(b, &rows); err != nil {
			return err
		}
		for _, r := range rows {
			i, ok := d.index[r.Driver]
			if !ok || r.At.IsZero() || r.X == nil || r.Y == nil || (*r.X == 0 && *r.Y == 0) {
				continue
			}
			car := &d.data.Drivers[i]
			car.Locations = append(car.Locations, replay.Location{At: r.At, Point: replay.Point{X: *r.X, Y: *r.Y}})
		}
		return nil
	}
	var rows []row
	if err := json.Unmarshal(b, &rows); err != nil {
		return err
	}
	for _, r := range rows {
		switch path {
		case "drivers":
			if _, ok := d.index[r.Driver]; ok || r.Driver <= 0 {
				continue
			}
			code := clean(r.Code)
			if code == "" {
				code = strconv.Itoa(r.Driver)
			}
			d.index[r.Driver] = len(d.data.Drivers)
			d.data.Drivers = append(d.data.Drivers, replay.Driver{Number: r.Driver, Code: code, Name: clean(r.Name), Team: clean(r.Team), Color: clean(r.Color)})
			continue
		case "race_control":
			if !r.At.IsZero() {
				d.data.Messages = append(d.data.Messages, replay.Message{At: r.At, Flag: r.Flag, Text: clean(r.Text), Scope: r.Scope, Sector: r.Sector})
			}
			continue
		case "weather":
			if !r.At.IsZero() {
				d.data.Weather = append(d.data.Weather, replay.Weather{At: r.At, Air: r.Air.String(), Track: r.Track.String(), Rain: r.Rain.String()})
			}
			continue
		}
		i, ok := d.index[r.Driver]
		if !ok {
			continue
		}
		car := &d.data.Drivers[i]
		switch path {
		case "laps":
			if r.Lap > 0 && !r.Start.IsZero() {
				car.Laps = append(car.Laps, replay.Lap{Start: r.Start, Number: r.Lap, Duration: duration(r.Duration), Sectors: [3]time.Duration{duration(r.S1), duration(r.S2), duration(r.S3)}, Out: r.Out})
			}
		case "stints":
			car.Stints = append(car.Stints, replay.Stint{First: r.First, Last: r.Last, Age: r.Age, Compound: clean(r.Compound)})
		case "position":
			if !r.At.IsZero() && r.Rank > 0 {
				car.Positions = append(car.Positions, replay.Position{At: r.At, Rank: r.Rank})
			}
		case "intervals":
			if !r.At.IsZero() {
				car.Gaps = append(car.Gaps, replay.Gap{At: r.At, Leader: string(r.Leader), Ahead: string(r.Ahead)})
			}
		case "pit":
			if !r.At.IsZero() {
				car.Stops = append(car.Stops, replay.Stop{At: r.At, Lap: r.Lap, Lane: duration(r.Lane), Stationary: duration(r.Stationary)})
			}
		}
	}
	return nil
}

func samples(b []byte) ([]replay.Sample, error) {
	var rows []struct {
		At                     time.Time `json:"date"`
		Speed, Throttle, Brake json.Number
	}
	if err := json.Unmarshal(b, &rows); err != nil {
		return nil, err
	}
	out := make([]replay.Sample, 0, len(rows))
	for _, r := range rows {
		if !r.At.IsZero() {
			out = append(out, replay.Sample{At: r.At, Speed: r.Speed.String(), Throttle: r.Throttle.String(), Brake: r.Brake.String()})
		}
	}
	return out, nil
}
