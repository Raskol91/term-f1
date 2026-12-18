package tui

import (
	"context"

	tea "charm.land/bubbletea/v2"

	"term-f1/internal/openf1"
	"term-f1/internal/replay"
)

type loader struct {
	client *openf1.Client
	cancel context.CancelFunc
	id     int
	status string
}

func newLoader(root string) loader { return loader{client: openf1.New(root)} }

type loadMsg struct {
	id        int
	err       error
	meetings  []replay.Meeting
	sessions  []replay.Session
	cached    map[int]bool
	recording *replay.Recording
	samples   []replay.Sample
	status    string
	next      tea.Cmd
}

func (l *loader) stop() {
	if l.cancel != nil {
		l.cancel()
		l.cancel = nil
	}
	l.id++
	l.status = ""
}

func (m *model) load(level int, refresh bool) tea.Cmd {
	l, p := &m.loader, &m.picker
	l.stop()
	ctx, cancel := context.WithCancel(m.ctx)
	l.cancel = cancel
	result := loadMsg{id: l.id}
	client := l.client
	switch level {
	case season:
		l.status = "Loading weekends…"
		year := p.years[p.cursor[season]]
		return func() tea.Msg {
			result.meetings, result.err = client.Meetings(ctx, year, refresh)
			return result
		}
	case weekend:
		l.status = "Loading sessions…"
		meeting := p.meetings[p.cursor[weekend]]
		return func() tea.Msg {
			result.sessions, result.err = client.Sessions(ctx, meeting, refresh)
			result.cached = map[int]bool{}
			for _, s := range result.sessions {
				result.cached[s.Key] = client.Cached(s.Key)
			}
			return result
		}
	}
	l.status = "Opening session…"
	s := p.sessions[p.cursor[session]]
	updates := make(chan loadMsg)
	var receive tea.Cmd
	receive = func() tea.Msg {
		select {
		case msg := <-updates:
			return msg
		case <-ctx.Done():
			return nil
		}
	}
	return tea.Batch(receive, func() tea.Msg {
		result.recording, result.err = client.Load(ctx, s, func(status string) {
			select {
			case updates <- loadMsg{id: result.id, status: status, next: receive}:
			case <-ctx.Done():
			}
		})
		select {
		case updates <- result:
		case <-ctx.Done():
		}
		return nil
	})
}

func (m *model) loaded(msg loadMsg) tea.Cmd {
	if msg.id != m.loader.id {
		return nil
	}
	if msg.next != nil {
		m.loader.status = msg.status
		return msg.next
	}
	m.loader.stop()
	if m.race != nil && m.race.detail != nil {
		d := m.race.detail
		d.samples, d.notice = msg.samples, ""
		if msg.err != nil {
			d.notice = "Telemetry unavailable   ·   " + msg.err.Error()
		}
		return nil
	}
	p := &m.picker
	switch {
	case msg.err != nil:
		p.notice = msg.err.Error()
	case msg.meetings != nil:
		p.level, p.meetings, p.cursor[weekend] = weekend, msg.meetings, 0
	case msg.sessions != nil:
		p.level, p.sessions, p.cached, p.cursor[session] = session, msg.sessions, msg.cached, 0
	case msg.recording != nil:
		p.cached[msg.recording.Session.Key] = true
		m.race = newRace(msg.recording)
		return m.race.next()
	}
	return nil
}

func (m *model) openDriver() tea.Cmd {
	m.loader.stop()
	ctx, cancel := context.WithCancel(m.ctx)
	m.loader.cancel = cancel
	m.race.detail = &detail{notice: "Loading telemetry…"}
	data, number := m.race.engine.Data, m.race.selected
	client, id := m.loader.client, m.loader.id
	return func() tea.Msg {
		samples, err := client.Telemetry(ctx, data, number)
		return loadMsg{id: id, samples: samples, err: err}
	}
}
