// Package openf1 downloads and caches historical sessions from OpenF1.
package openf1

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"sync"
	"time"
)

// Client shares one rolling request budget across the picker and replay.
type Client struct {
	root  string
	http  *http.Client
	limit limiter
}

// New uses root for the session cache.
func New(root string) *Client {
	return &Client{root: root, http: &http.Client{Timeout: 45 * time.Second}}
}

type limiter struct {
	mu      sync.Mutex
	recent  []time.Time
	retryAt time.Time
}

func (l *limiter) reserve(now time.Time) time.Duration {
	l.mu.Lock()
	defer l.mu.Unlock()
	times := l.recent
	for len(times) > 0 && now.Sub(times[0]) >= time.Minute {
		times = times[1:]
	}
	l.recent = times
	next := l.retryAt.Sub(now)
	if n := len(times); n >= 3 {
		next = max(next, time.Second-now.Sub(times[n-3]))
	}
	if len(times) >= 30 {
		next = max(next, time.Minute-now.Sub(times[0]))
	}
	if next <= 0 {
		l.recent = append(times, now)
		return 0
	}
	return next
}

func wait(ctx context.Context, d time.Duration) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(d):
		return nil
	}
}

var errVolume = errors.New("request window too large")

func (c *Client) get(ctx context.Context, path string, q url.Values) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.openf1.org/v1/"+path+"?"+q.Encode(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "term-f1/1.0")
	for attempt := 0; ; attempt++ {
		for {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			delay := c.limit.reserve(time.Now())
			if delay == 0 {
				break
			}
			if err := wait(ctx, delay); err != nil {
				return nil, err
			}
		}
		delay := time.Second << attempt
		resp, err := c.http.Do(req)
		if err == nil {
			body, readErr := io.ReadAll(resp.Body)
			resp.Body.Close()
			status := resp.StatusCode
			switch {
			case status == http.StatusOK:
				if readErr == nil && json.Valid(body) {
					return body, nil
				}
				err = errors.New("incomplete JSON response")
			case status == http.StatusUnprocessableEntity:
				return nil, errVolume
			case status == http.StatusNotFound && path != "drivers" && path != "meetings" && path != "sessions":
				// Empty time windows and optional feeds can return 404 instead of [].
				return []byte("[]"), nil
			case status == http.StatusTooManyRequests:
				after := resp.Header.Get("Retry-After")
				if seconds, e := strconv.Atoi(after); e == nil {
					delay = max(delay, time.Duration(seconds)*time.Second)
				} else if date, e := http.ParseTime(after); e == nil {
					delay = max(delay, time.Until(date))
				}
				c.limit.mu.Lock()
				c.limit.retryAt = time.Now().Add(delay)
				c.limit.mu.Unlock()
				err = errors.New(resp.Status)
			case status >= 500:
				err = errors.New(resp.Status)
			default:
				return nil, fmt.Errorf("OpenF1 %s: %s", path, resp.Status)
			}
		}
		if attempt >= 4 || errors.Is(err, context.DeadlineExceeded) && q.Has("date>") {
			return nil, fmt.Errorf("OpenF1 %s: %w", path, err)
		}
		if err := wait(ctx, delay); err != nil {
			return nil, err
		}
	}
}

// Bounded requests use inclusive starts and exclusive ends. OpenF1 reads
// date>= as the query key "date>" followed by the usual equals sign.
func (c *Client) window(ctx context.Context, path string, q url.Values, from, to time.Time, decode func([]byte) error) error {
	q.Set("date>", from.UTC().Format(time.RFC3339Nano))
	// The API uses microsecond precision and an inclusive upper bound.
	q.Set("date<", to.Add(-time.Microsecond).UTC().Format(time.RFC3339Nano))
	body, err := c.get(ctx, path, q)
	if err == nil {
		return decode(body)
	}
	if ctx.Err() == nil && (errors.Is(err, errVolume) || errors.Is(err, context.DeadlineExceeded)) && to.Sub(from) > time.Minute {
		mid := from.Add(to.Sub(from) / 2).Truncate(time.Microsecond)
		if err := c.window(ctx, path, q, from, mid, decode); err != nil {
			return err
		}
		return c.window(ctx, path, q, mid, to, decode)
	}
	return fmt.Errorf("%s: %w", path, err)
}
