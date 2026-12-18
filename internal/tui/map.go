package tui

import (
	"math"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"term-f1/internal/replay"
)

// Each terminal cell contains two columns and four rows of Braille dots.
type projection struct{ scale, left, top float64 }

func project(points []replay.Point, w, h int) projection {
	x0, x1, y0, y1 := points[0].X, points[0].X, points[0].Y, points[0].Y
	for _, p := range points {
		x0, x1 = min(x0, p.X), max(x1, p.X)
		y0, y1 = min(y0, p.Y), max(y1, p.Y)
	}
	width, height := float64(w*2-1), float64(h*4-1)
	scale := min((width-4)/max(1, x1-x0), (height-4)/max(1, y1-y0))
	return projection{scale, (width - scale*(x1+x0)) / 2, (height + scale*(y1+y0)) / 2}
}

func (p projection) dot(point replay.Point) (int, int) {
	return int(math.Round(p.left + p.scale*point.X)), int(math.Round(p.top - p.scale*point.Y))
}

var braille = [4][2]byte{{1, 8}, {2, 16}, {4, 32}, {64, 128}}

func traceTrack(track []replay.Point, p projection, width, height int) []byte {
	cells := make([]byte, width*height)
	x, y := p.dot(track[len(track)-1])
	for _, point := range track {
		u, v := p.dot(point)
		steps := max(1, int(math.Abs(float64(u-x))), int(math.Abs(float64(v-y))))
		for i := 0; i < steps; i++ {
			a, b := x+(u-x)*i/steps, y+(v-y)*i/steps
			cells[b/4*width+a/2] |= braille[b%4][a%2]
		}
		x, y = u, v
	}
	return cells
}

func (r *race) trackMap(width, height int) []string {
	lines := make([]string, height)
	track := r.engine.Track
	if len(track) == 0 {
		lines[height/2] = "  No complete location trace"
		return lines
	}
	p := project(track, width, height)
	cells := traceTrack(track, p, width, height)
	overlay := make(map[int]string)
	// Reserve the selected car and label first. Pack other cars into the
	// closest free cells when several occupy one character on the grid.
	selected := r.index()
	for offset := range len(r.state.Tower) {
		row := r.state.Tower[(selected+offset)%len(r.state.Tower)]
		if !row.Active {
			continue
		}
		a, b := p.dot(row.Point)
		if a < 0 || b < 0 || a >= width*2 || b >= height*4 {
			continue
		}
		x, y := a/2, b/4
		pos := nearestFree(overlay, x, y, width, height)
		if offset == 0 {
			overlay[pos] = team("◉", row.Driver)
			label := ansi.Truncate(row.Driver.Code, 3, "")
			size := ansi.StringWidth(label)
			start, space := x+2, x+1
			if start+size > width {
				start, space = x-size-1, x-1
			}
			overlay[y*width+space] = " "
			overlay[y*width+start] = bold.Render(team(label, row.Driver))
			for i := 1; i < size; i++ {
				overlay[y*width+start+i] = " "
			}
		} else {
			overlay[pos] = team("●", row.Driver)
		}
	}
	for y := range height {
		var line strings.Builder
		for x := 0; x < width; x++ {
			i := y*width + x
			if s, ok := overlay[i]; ok {
				line.WriteString(s)
				x += max(1, ansi.StringWidth(s)) - 1
			} else if cells[i] != 0 {
				line.WriteRune(0x2800 + rune(cells[i]))
			} else {
				line.WriteByte(' ')
			}
		}
		lines[y] = line.String()
	}
	return lines
}

func nearestFree(used map[int]string, x, y, w, h int) int {
	if _, ok := used[y*w+x]; !ok {
		return y*w + x
	}
	best, dist := 0, w*w+4*h*h
	for b := max(0, y-4); b <= min(h-1, y+4); b++ {
		for a := max(0, x-8); a <= min(w-1, x+8); a++ {
			d := (a-x)*(a-x) + 4*(b-y)*(b-y)
			if _, ok := used[b*w+a]; !ok && d < dist {
				best, dist = b*w+a, d
			}
		}
	}
	return best
}
