package openf1

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"time"

	"term-f1/internal/replay"
)

func (c *Client) file(key int, name string) string {
	return filepath.Join(c.root, strconv.Itoa(key), name+".gob")
}

// Cached reports whether a complete session file exists.
func (c *Client) Cached(key int) bool {
	_, err := os.Stat(c.file(key, "session"))
	return err == nil
}

// Load reads a saved session or reports download progress for each dataset.
func (c *Client) Load(ctx context.Context, s replay.Session, progress func(string)) (*replay.Recording, error) {
	file := c.file(s.Key, "session")
	var cached replay.Recording
	if readCache(file, &cached) && cached.Session.Key == s.Key && len(cached.Drivers) > 0 {
		return &cached, nil
	}
	data := &replay.Recording{Session: s}
	d := decoder{data: data, index: make(map[int]int)}
	q := url.Values{"session_key": {strconv.Itoa(s.Key)}}
	for i, path := range []string{"drivers", "laps", "stints", "pit", "position", "race_control", "weather"} {
		progress(fmt.Sprintf("%d/9  %s", i+1, path))
		b, err := c.get(ctx, path, q)
		if err != nil {
			return nil, err
		}
		if err = d.decode(path, b); err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
	}
	if len(data.Drivers) == 0 {
		return nil, fmt.Errorf("no drivers available for session %d", s.Key)
	}
	start, end := data.Bounds()
	for i, path := range []string{"intervals", "location"} {
		if path == "intervals" && !s.Raced() {
			continue
		}
		step := []time.Duration{30 * time.Minute, 10 * time.Minute}[i]
		from := start.Add(-5 * time.Second)
		count := int((end.Sub(from) + step - 1) / step)
		for n := 1; from.Before(end); n++ {
			to := from.Add(step)
			if to.After(end) {
				to = end
			}
			progress(fmt.Sprintf("%d/9  %s   %d of %d", i+8, path, n, count))
			err := c.window(ctx, path, q, from, to, func(b []byte) error { return d.decode(path, b) })
			if err != nil {
				return nil, err
			}
			from = to
		}
	}
	for i := range data.Drivers {
		car := &data.Drivers[i]
		slices.SortStableFunc(car.Positions, func(a, b replay.Position) int { return a.At.Compare(b.At) })
		slices.SortStableFunc(car.Gaps, func(a, b replay.Gap) int { return a.At.Compare(b.At) })
		slices.SortStableFunc(car.Laps, func(a, b replay.Lap) int { return a.Start.Compare(b.Start) })
		slices.SortStableFunc(car.Locations, func(a, b replay.Location) int { return a.At.Compare(b.At) })
		slices.SortStableFunc(car.Stints, func(a, b replay.Stint) int { return a.First - b.First })
		slices.SortStableFunc(car.Stops, func(a, b replay.Stop) int { return a.At.Compare(b.At) })
	}
	slices.SortStableFunc(data.Messages, func(a, b replay.Message) int { return a.At.Compare(b.At) })
	slices.SortStableFunc(data.Weather, func(a, b replay.Weather) int { return a.At.Compare(b.At) })
	progress("Saving session")
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return data, save(file, data)
}

// Telemetry reads or downloads samples for just the requested driver.
func (c *Client) Telemetry(ctx context.Context, r *replay.Recording, number int) ([]replay.Sample, error) {
	key := r.Session.Key
	file := c.file(key, fmt.Sprintf("car-%d", number))
	var cached []replay.Sample
	if readCache(file, &cached) {
		return cached, nil
	}
	q := url.Values{"session_key": {strconv.Itoa(key)}, "driver_number": {strconv.Itoa(number)}}
	from, end := r.Bounds()
	var out []replay.Sample
	for from = from.Add(-time.Second); from.Before(end); {
		to := from.Add(30 * time.Minute)
		if to.After(end) {
			to = end
		}
		err := c.window(ctx, "car_data", q, from, to, func(b []byte) error {
			part, err := samples(b)
			out = append(out, part...)
			return err
		})
		if err != nil {
			return nil, err
		}
		from = to
	}
	slices.SortStableFunc(out, func(a, b replay.Sample) int { return a.At.Compare(b.At) })
	return out, save(file, out)
}
