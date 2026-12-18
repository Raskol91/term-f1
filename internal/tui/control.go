package tui

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"term-f1/internal/replay"
)

func badge(status string) string {
	c := "#ffd451"
	switch status {
	case "Red Flag":
		c = "#ff555f"
	case "Green":
		c = "#51dc91"
	}
	return color("["+status+"]", c)
}

func panel(title string, focused bool) string {
	if focused {
		return emphasis.Render("  " + title)
	}
	return "  " + bold.Render(title)
}

func weather(w replay.Weather) string {
	rain := "·"
	if v, err := strconv.ParseFloat(w.Rain, 64); err == nil {
		rain = "Dry"
		if v > 0 {
			rain = color("Wet", "#62aaff")
		}
	}
	temp := func(s string) string {
		if s == "" {
			return "·"
		}
		return s + "°C"
	}
	return fmt.Sprintf("  Air %s   Track %s   %s", temp(w.Air), temp(w.Track), rain)
}

func (r *race) messages(width, height int) []string {
	msgs := r.state.Messages
	var lines []string
	if len(msgs) == 0 {
		lines = append(lines, "  No messages yet")
	}
	for i := len(msgs) - 1 - r.scroll; i >= 0 && len(lines) < height; i-- {
		msg := msgs[i]
		prefix := "  " + msg.At.UTC().Format("15:04:05") + "  "
		for _, part := range strings.Split(ansi.Wrap(msg.Text, width-len(prefix), ""), "\n") {
			if len(lines) == height {
				break
			}
			lines = append(lines, prefix+part)
			prefix = "            "
		}
	}
	for len(lines) < height {
		lines = append(lines, "")
	}
	return lines
}
