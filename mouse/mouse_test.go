package mouse

import (
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

func press(x, y int) tea.MouseMsg {
	return tea.MouseMsg{X: x, Y: y, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress}
}

func TestReader(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	r := Reader{Now: func() time.Time { return now }}
	step := func(d time.Duration) { now = now.Add(d) }

	if e := r.Read(press(3, 4)); e != Click {
		t.Errorf("first press = %v", e)
	}
	step(100 * time.Millisecond)
	if e := r.Read(press(3, 4)); e != DoubleClick {
		t.Errorf("second press = %v", e)
	}
	step(100 * time.Millisecond)
	if e := r.Read(press(3, 4)); e != Click {
		t.Errorf("a third press starts over, got %v", e)
	}
	step(100 * time.Millisecond)
	if e := r.Read(press(4, 4)); e != Click {
		t.Errorf("another cell is a click, got %v", e)
	}
	step(time.Second)
	if e := r.Read(press(4, 4)); e != Click {
		t.Errorf("too slow is a click, got %v", e)
	}
	for msg, want := range map[tea.MouseMsg]Event{
		{Button: tea.MouseButtonWheelUp, Action: tea.MouseActionPress}:   WheelUp,
		{Button: tea.MouseButtonWheelDown, Action: tea.MouseActionPress}: WheelDown,
		{Button: tea.MouseButtonLeft, Action: tea.MouseActionRelease}:    None,
		{Button: tea.MouseButtonLeft, Action: tea.MouseActionMotion}:     None,
		{Button: tea.MouseButtonRight, Action: tea.MouseActionPress}:     None,
	} {
		if e := r.Read(msg); e != want {
			t.Errorf("%v = %v, want %v", msg, e, want)
		}
	}
}

func TestZones(t *testing.T) {
	var z Zones
	z.Add("row", 0, 0, 2, 80, 1)
	z.Add("row", 1, 0, 3, 80, 1)
	z.Add("popup", 0, 10, 1, 20, 5)
	z.Add("empty", 0, 0, 0, 0, 1)
	for _, c := range []struct {
		x, y int
		id   string
		n    int
	}{
		{5, 2, "row", 0},
		{79, 3, "row", 1},
		{15, 3, "popup", 0}, // the later zone is on top
		{80, 3, "", 0},
		{0, 0, "", 0},
	} {
		got, ok := z.At(c.x, c.y)
		if ok != (c.id != "") || got.ID != c.id || got.N != c.n {
			t.Errorf("At(%d, %d) = %+v %v, want %s %d", c.x, c.y, got, ok, c.id, c.n)
		}
	}
	z.Reset()
	if _, ok := z.At(5, 2); ok {
		t.Error("Reset left zones behind")
	}
}
