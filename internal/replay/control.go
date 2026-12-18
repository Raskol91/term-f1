package replay

import "strings"

// Track-wide interventions override local yellows. A clear in one sector
// must not cancel a caution still active in another sector.
func trackStatus(messages []Message) string {
	status := "Green"
	yellow := make(map[int]bool)
	for _, m := range messages {
		switch {
		case m.Flag == "RED":
			status = "Red Flag"
			clear(yellow)
		case strings.Contains(m.Text, "VIRTUAL SAFETY CAR DEPLOYED") || m.Text == "VSC DEPLOYED":
			status = "VSC"
		case strings.Contains(m.Text, "SAFETY CAR DEPLOYED"):
			status = "SC"
		case m.Text == "VIRTUAL SAFETY CAR ENDING" || m.Text == "VSC ENDING":
			// Stay under VSC until race control announces green.
		case m.Text == "SAFETY CAR ENDED" || m.Text == "VIRTUAL SAFETY CAR ENDED" || m.Text == "SESSION RESUMED" || m.Text == "GREEN LIGHT" || (m.Flag == "GREEN" && m.Scope != "Sector" && !strings.Contains(m.Text, "PIT EXIT")):
			status = "Green"
			clear(yellow)
		case m.Flag == "YELLOW" || m.Flag == "DOUBLE YELLOW":
			yellow[m.Sector] = true
		case m.Flag == "CLEAR" || m.Flag == "GREEN" && m.Scope == "Sector":
			delete(yellow, m.Sector)
		}
	}
	if status == "Green" && len(yellow) > 0 {
		return "Yellow"
	}
	return status
}
