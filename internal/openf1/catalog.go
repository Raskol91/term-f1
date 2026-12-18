package openf1

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"term-f1/internal/replay"
)

func clean(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, strings.TrimSpace(s))
}

// Meetings lists weekends in calendar order. Refresh bypasses the saved list.
func (c *Client) Meetings(ctx context.Context, year int, refresh bool) ([]replay.Meeting, error) {
	path := filepath.Join(c.root, fmt.Sprintf("season-%d.gob", year))
	var list []replay.Meeting
	if !refresh && readCache(path, &list) {
		return list, nil
	}
	body, err := c.get(ctx, "meetings", url.Values{"year": {strconv.Itoa(year)}})
	if err != nil {
		return nil, err
	}
	var rows []struct {
		Key       int       `json:"meeting_key"`
		Name      string    `json:"meeting_name"`
		Circuit   string    `json:"circuit_short_name"`
		Start     time.Time `json:"date_start"`
		Cancelled bool      `json:"is_cancelled"`
	}
	if err := json.Unmarshal(body, &rows); err != nil {
		return nil, err
	}
	list = nil
	for _, r := range rows {
		if r.Key > 0 && !r.Cancelled && !r.Start.After(time.Now()) {
			list = append(list, replay.Meeting{Key: r.Key, Name: clean(r.Name), Circuit: clean(r.Circuit), Start: r.Start})
		}
	}
	slices.SortFunc(list, func(a, b replay.Meeting) int { return a.Start.Compare(b.Start) })
	if len(list) == 0 {
		return nil, fmt.Errorf("no past weekends in %d yet", year)
	}
	return list, save(path, list)
}

// Sessions lists completed sessions at a weekend.
func (c *Client) Sessions(ctx context.Context, m replay.Meeting, refresh bool) ([]replay.Session, error) {
	path := filepath.Join(c.root, fmt.Sprintf("meeting-%d.gob", m.Key))
	var list []replay.Session
	if !refresh && readCache(path, &list) {
		return list, nil
	}
	body, err := c.get(ctx, "sessions", url.Values{"meeting_key": {strconv.Itoa(m.Key)}})
	if err != nil {
		return nil, err
	}
	var rows []struct {
		Key       int       `json:"session_key"`
		Name      string    `json:"session_name"`
		Start     time.Time `json:"date_start"`
		End       time.Time `json:"date_end"`
		Cancelled bool      `json:"is_cancelled"`
	}
	if err := json.Unmarshal(body, &rows); err != nil {
		return nil, err
	}
	list = nil
	for _, r := range rows {
		if r.Key > 0 && !r.Cancelled && !r.Start.IsZero() && r.End.After(r.Start) && r.End.Before(time.Now()) {
			list = append(list, replay.Session{Key: r.Key, Name: clean(r.Name), Meeting: m, Start: r.Start, End: r.End})
		}
	}
	slices.SortFunc(list, func(a, b replay.Session) int { return a.Start.Compare(b.Start) })
	if len(list) == 0 {
		return nil, fmt.Errorf("no completed sessions at %s yet", m.Name)
	}
	return list, save(path, list)
}
