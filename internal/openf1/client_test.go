package openf1

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"reflect"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

type roundTrip func(*http.Request) *http.Response

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r), nil }

func reply(status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Status: http.StatusText(status), Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}
}

func TestMonzaCache(t *testing.T) {
	b, err := os.ReadFile("testdata/monza.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture map[string]json.RawMessage
	if err := json.Unmarshal(b, &fixture); err != nil {
		t.Fatal(err)
	}
	var intervals []row
	if err := json.Unmarshal(fixture["intervals"], &intervals); err != nil || intervals[1].Leader != "+0.160" || intervals[2].Leader != "" || intervals[3].Leader != "+1 LAP" {
		t.Fatalf("mixed gaps: %v %v", intervals, err)
	}
	c := New(t.TempDir())
	calls := map[string]int{}
	c.http.Transport = roundTrip(func(req *http.Request) *http.Response {
		path := strings.TrimPrefix(req.URL.Path, "/v1/")
		q := req.URL.Query()
		if path == "car_data" && (q.Get("driver_number") != "1" || q.Get("session_key") != "9912") {
			t.Fatal(q)
		}
		if path == "car_data" || path == "intervals" || path == "location" {
			if !q.Has("date>") || !q.Has("date<") {
				t.Fatalf("unbounded %v", req.URL)
			}
		}
		calls[path]++
		return reply(200, string(fixture[path]))
	})
	synctest.Test(t, func(t *testing.T) {
		// The virtual clock starts in 2000, before the Monza fixture.
		time.Sleep(time.Until(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)))
		ctx := context.Background()
		for pass := 0; pass < 2; pass++ {
			ms, err := c.Meetings(ctx, 2025, false)
			if err != nil || len(ms) != 1 || ms[0].Circuit != "Monza" {
				t.Fatal(ms, err)
			}
			ss, err := c.Sessions(ctx, ms[0], false)
			if err != nil || len(ss) != 1 || ss[0].Key != 9912 {
				t.Fatal(ss, err)
			}
			r, err := c.Load(ctx, ss[0], func(string) {})
			if err != nil {
				t.Fatal(err)
			}
			if !c.Cached(9912) || len(r.Drivers) != 2 || len(r.Messages) != 1 || r.Weather[0].Rain != "0" {
				t.Fatal("incomplete session")
			}
			d := r.Drivers[0]
			if d.Code != "VER" || d.Laps[0].Duration != 87498*time.Millisecond || d.Laps[0].Sectors[0] != 29893*time.Millisecond || d.Locations[0].X != -1130 || d.Stops[0].Stationary != 2300*time.Millisecond || d.Stints[0].Compound != "MEDIUM" {
				t.Fatal(d)
			}
			if pass == 0 && calls["car_data"] != 0 {
				t.Fatal("eager telemetry")
			}
			samples, err := c.Telemetry(ctx, r, 1)
			if err != nil || len(samples) != 1 || samples[0].Brake != "100" || samples[0].Speed != "0" {
				t.Fatal(samples, err)
			}
			c = New(c.root)
			c.http.Transport = roundTrip(func(r *http.Request) *http.Response { t.Fatalf("network call on cached replay: %s", r.URL); return nil })
		}
	})
}

func TestSparseSession(t *testing.T) {
	c := New("")
	c.http.Transport = roundTrip(func(*http.Request) *http.Response { return reply(404, "no data") })
	if b, err := c.get(t.Context(), "pit", nil); err != nil || string(b) != "[]" {
		t.Fatalf("missing stops: %s, %v", b, err)
	}
	if _, err := c.get(t.Context(), "drivers", nil); err == nil {
		t.Fatal("accepted a missing roster")
	}
	var r struct {
		Gap      gap
		Interval gap
	}
	if err := json.Unmarshal([]byte(`{"Gap":null,"Interval":"+2 LAPS"}`), &r); err != nil || r.Gap != "" || r.Interval != "+2 LAPS" {
		t.Fatal(r, err)
	}
	var rows []row
	for _, b := range []string{"[]", "null", `[{"date": null,"lap_duration":null,"compound":null}]`} {
		if err := json.Unmarshal([]byte(b), &rows); err != nil {
			t.Fatal(err)
		}
	}
}

func TestLimitAndBackoff(t *testing.T) {
	start := time.Unix(1, 0)
	var l limiter
	for i := range 30 {
		now := start.Add(time.Duration(i/3) * time.Second)
		if d := l.reserve(now); d != 0 {
			t.Fatal(i, d)
		}
		if i%3 == 2 && l.reserve(now) < time.Second {
			t.Fatal("fourth request within a second")
		}
	}
	if wait := l.reserve(start.Add(10 * time.Second)); wait != 50*time.Second {
		t.Fatal(wait)
	}
	if wait := l.reserve(start.Add(time.Minute)); wait != 0 {
		t.Fatal(wait)
	}
	synctest.Test(t, func(t *testing.T) {
		c := New("")
		var at []time.Duration
		start := time.Now()
		c.http.Transport = roundTrip(func(*http.Request) *http.Response {
			at = append(at, time.Since(start))
			switch len(at) {
			case 1:
				r := reply(429, "")
				r.Header.Set("Retry-After", "4")
				return r
			case 2:
				return reply(503, "")
			default:
				return reply(200, "[]")
			}
		})
		_, err := c.get(t.Context(), "sessions", nil)
		if err != nil || !reflect.DeepEqual(at, []time.Duration{0, 4 * time.Second, 6 * time.Second}) {
			t.Fatal(at, err)
		}
	})
}

func TestSplitRejectedWindow(t *testing.T) {
	c := New("")
	var windows []url.Values
	c.http.Transport = roundTrip(func(r *http.Request) *http.Response {
		windows = append(windows, r.URL.Query())
		if len(windows) == 1 {
			return reply(422, "too much data")
		}
		return reply(200, "[]")
	})
	start := time.Unix(0, 0).UTC()
	err := c.window(t.Context(), "location", url.Values{}, start, start.Add(10*time.Minute), func([]byte) error { return nil })
	if err != nil || len(windows) != 3 || windows[1].Get("date<") != "1970-01-01T00:04:59.999999Z" || windows[2].Get("date>") != "1970-01-01T00:05:00Z" {
		t.Fatal(windows, err)
	}
}
