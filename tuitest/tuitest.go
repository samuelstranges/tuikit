// Package tuitest drives a Bubble Tea model in tests the way the runtime
// would, but synchronously, and checks what it draws: that every frame
// fills the terminal exactly, and that screens match golden files.
package tuitest

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

// Harness runs a model: every command runs and its message is fed back
// until nothing is left.
type Harness struct {
	T     testing.TB
	Model tea.Model
	// Drop skips messages that only animate (timers, ticks), so a test never
	// waits on them. Quit and nil messages are always dropped.
	Drop func(tea.Msg) bool
}

// New sizes the model to w×h and returns its harness.
func New(t testing.TB, m tea.Model, w, h int, drop func(tea.Msg) bool) *Harness {
	t.Helper()
	hs := &Harness{T: t, Model: m, Drop: drop}
	hs.Send(tea.WindowSizeMsg{Width: w, Height: h})
	return hs
}

// Send updates the model with a message and runs what comes back.
func (h *Harness) Send(msg tea.Msg) {
	h.T.Helper()
	m, cmd := h.Model.Update(msg)
	h.Model = m
	h.Do(cmd)
}

// Do runs a command and feeds back what it returns.
func (h *Harness) Do(cmd tea.Cmd) {
	h.T.Helper()
	if cmd == nil {
		return
	}
	done := make(chan tea.Msg, 1)
	go func() { done <- cmd() }()
	var msg tea.Msg
	select {
	case msg = <-done:
	case <-time.After(10 * time.Second):
		h.T.Fatal("command did not finish")
	}
	switch msg := msg.(type) {
	case nil, tea.QuitMsg:
	case tea.BatchMsg:
		for _, c := range msg {
			h.Do(c)
		}
	default:
		if h.Drop == nil || !h.Drop(msg) {
			h.Send(msg)
		}
	}
}

// Keys presses keys: single characters, or names like "esc", "enter",
// "ctrl+d", "tab", "space".
func (h *Harness) Keys(keys ...string) {
	h.T.Helper()
	for _, k := range keys {
		h.Send(Key(k))
	}
}

// Type types text into whatever has focus.
func (h *Harness) Type(s string) {
	h.T.Helper()
	for _, r := range s {
		h.Send(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
}

// Click presses the left button at column x, row y. Two clicks on one cell
// within mouse.DoubleClickTime are a double click to an app reading them
// with a mouse.Reader.
func (h *Harness) Click(x, y int) {
	h.T.Helper()
	h.Send(tea.MouseMsg{X: x, Y: y, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress})
	h.Send(tea.MouseMsg{X: x, Y: y, Button: tea.MouseButtonLeft, Action: tea.MouseActionRelease})
}

// Scroll turns the wheel n steps at column x, row y: down for n > 0, up for
// n < 0.
func (h *Harness) Scroll(x, y, n int) {
	h.T.Helper()
	b := tea.MouseButtonWheelDown
	if n < 0 {
		b, n = tea.MouseButtonWheelUp, -n
	}
	for range n {
		h.Send(tea.MouseMsg{X: x, Y: y, Button: b, Action: tea.MouseActionPress})
	}
}

// Find is the cell where text first appears on screen, for clicking it.
// It fails the test if the text isn't there.
func (h *Harness) Find(text string) (x, y int) {
	h.T.Helper()
	for y, l := range strings.Split(h.Screen(), "\n") {
		if i := strings.Index(l, text); i >= 0 {
			return ansi.StringWidth(l[:i]), y
		}
	}
	h.T.Fatalf("%q is not on screen:\n%s", text, h.Screen())
	return 0, 0
}

// ClickOn clicks the first cell of text on screen.
func (h *Harness) ClickOn(text string) {
	h.T.Helper()
	h.Click(h.Find(text))
}

// Screen is the model's view without colors.
func (h *Harness) Screen() string { return ansi.Strip(h.Model.View()) }

var named = map[string]tea.KeyType{
	"esc": tea.KeyEsc, "enter": tea.KeyEnter, "space": tea.KeySpace, "tab": tea.KeyTab, "shift+tab": tea.KeyShiftTab,
	"backspace": tea.KeyBackspace, "up": tea.KeyUp, "down": tea.KeyDown, "left": tea.KeyLeft, "right": tea.KeyRight,
	"home": tea.KeyHome, "end": tea.KeyEnd,
	"ctrl+a": tea.KeyCtrlA, "ctrl+c": tea.KeyCtrlC, "ctrl+d": tea.KeyCtrlD, "ctrl+e": tea.KeyCtrlE, "ctrl+k": tea.KeyCtrlK,
	"ctrl+l": tea.KeyCtrlL, "ctrl+n": tea.KeyCtrlN, "ctrl+p": tea.KeyCtrlP, "ctrl+r": tea.KeyCtrlR, "ctrl+s": tea.KeyCtrlS,
	"ctrl+u": tea.KeyCtrlU, "ctrl+w": tea.KeyCtrlW, "ctrl+x": tea.KeyCtrlX,
}

// Key is the message for a key name, or for typed characters.
func Key(k string) tea.KeyMsg {
	if t, ok := named[k]; ok {
		return tea.KeyMsg{Type: t}
	}
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)}
}

// CheckFrame fails if the screen is not exactly w×h cells: a longer line
// would wrap and wreck the layout, a shorter one leaves a hole in the
// background.
func CheckFrame(t testing.TB, label, screen string, w, h int) {
	t.Helper()
	lines := strings.Split(screen, "\n")
	if len(lines) != h {
		t.Errorf("%s: %d lines, want %d", label, len(lines), h)
	}
	for i, l := range lines {
		if n := ansi.StringWidth(l); n != w {
			t.Errorf("%s: line %d is %d wide, want %d: %q", label, i, n, w, ansi.Strip(l))
			return
		}
	}
}

// Updating reports whether the test binary ran with -update. The flag is
// the test's to define (flag.Bool("update", …)), or a package's it imports,
// such as teatest's.
func Updating() bool {
	f := flag.Lookup("update")
	return f != nil && f.Value.String() == "true"
}

// Golden compares got with testdata/<name>.golden, or rewrites the file
// under -update. hint says how to update, in the failure.
func Golden(t testing.TB, name, got, hint string) {
	t.Helper()
	path := filepath.Join("testdata", name+".golden")
	if Updating() {
		if err := os.MkdirAll("testdata", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%v (%s)", err, hint)
	}
	if got != string(want) {
		t.Errorf("screen differs from %s (%s if intended)\n--- got ---\n%s\n--- want ---\n%s", path, hint, got, want)
	}
}
