// Package mouse turns Bubble Tea's mouse messages into what a list app acts
// on: clicks, double clicks and wheel steps, and which part of the last
// frame was under the pointer.
//
// The screen is drawn as text, so nothing remembers where a row or a tab
// landed. An app records Zones while it draws, and looks the pointer up in
// them when a mouse message comes in.
package mouse

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

// Event is what a mouse message means.
type Event int

const (
	None        Event = iota // motion, a release, or another button
	Click                    // the left button went down
	DoubleClick              // a second click on the same cell, soon after the first
	WheelUp
	WheelDown
)

// DoubleClickTime is how soon a second click must follow to count as a
// double click.
const DoubleClickTime = 400 * time.Millisecond

// Reader tells clicks from double clicks. Its zero value is ready to use.
type Reader struct {
	Now func() time.Time // nil means time.Now; tests can fix the clock

	last   time.Time
	lx, ly int
}

// Read says what msg is. A double click resets, so a third click is a
// click again.
func (r *Reader) Read(msg tea.MouseMsg) Event {
	switch {
	case msg.Button == tea.MouseButtonWheelUp:
		return WheelUp
	case msg.Button == tea.MouseButtonWheelDown:
		return WheelDown
	case msg.Button != tea.MouseButtonLeft || msg.Action != tea.MouseActionPress:
		return None
	}
	now := time.Now
	if r.Now != nil {
		now = r.Now
	}
	t := now()
	if !r.last.IsZero() && t.Sub(r.last) <= DoubleClickTime && msg.X == r.lx && msg.Y == r.ly {
		r.last = time.Time{}
		return DoubleClick
	}
	r.last, r.lx, r.ly = t, msg.X, msg.Y
	return Click
}

// Zone is a rectangle of the screen and what is drawn there: an ID such as
// "row" or "tab", and N, which one.
type Zone struct {
	ID         string
	N          int
	X, Y, W, H int
}

// Contains reports whether the cell x, y is inside the zone.
func (z Zone) Contains(x, y int) bool {
	return x >= z.X && x < z.X+z.W && y >= z.Y && y < z.Y+z.H
}

// Zones are the parts of a frame that answer to the mouse. Reset them at
// the start of View and Add as things are drawn; zones added later are on
// top.
type Zones struct{ list []Zone }

// Reset forgets the last frame's zones.
func (z *Zones) Reset() { z.list = z.list[:0] }

// Add records a w×h rectangle at column x, row y.
func (z *Zones) Add(id string, n, x, y, w, h int) {
	if w > 0 && h > 0 {
		z.list = append(z.list, Zone{ID: id, N: n, X: x, Y: y, W: w, H: h})
	}
}

// At is the topmost zone under x, y.
func (z *Zones) At(x, y int) (Zone, bool) {
	for i := len(z.list) - 1; i >= 0; i-- {
		if z.list[i].Contains(x, y) {
			return z.list[i], true
		}
	}
	return Zone{}, false
}
