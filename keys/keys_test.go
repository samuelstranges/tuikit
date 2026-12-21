package keys

import (
	"slices"
	"testing"
)

// keymap is a small app's: moves, a prefix with digits, a leader menu and
// keys for some views only.
var keymap = []Binding{
	B("j", "down", "down", "Move", ""),
	B("down", "down", "down", "Move", ""),
	B("k", "up", "up", "Move", ""),
	B("g g", "top", "first row", "Move", ""),
	B("G", "bottom", "last row", "Move", ""),
	B("ctrl+d", "halfdown", "half page down", "Move", ""),
	B("g r", "view.ready", "ready", "Views", ""),
	B("tab", "nextview", "next view", "Views", ""),
	B("d", "done", "done", "Tasks", "ready,all"),
	B("d", "done", "reopen", "Tasks", "done"),
	B("x", "delete", "delete", "Tasks", "ready"),
	B("x", "remove", "remove", "Tasks", "quotes"),
	B("s 1", "sched.1pm", "1pm", "Schedule", ""),
	B("s 5", "sched.5pm", "5pm", "Schedule", ""),
	B("s t", "sched.eod", "end of day", "Schedule", ""),
	B("s space", "sched.custom", "pick a date…", "Schedule", ""),
	B("q", "quit", "quit", "App", ""),
	B("ctrl+c", "quit", "quit", "App", ""),
	B("space t", "themes", "themes", "App", ""),
	B("space ?", "help", "help", "App", ""),
}

var prefixes = map[string]string{"g": "go", "s": "schedule", "space": "leader"}

func parser(view string) *Parser {
	p := New(keymap, prefixes)
	p.SetView(view)
	return p
}

// feed types keys and returns the last result.
func feed(p *Parser, keys ...string) Result {
	var r Result
	for _, k := range keys {
		r = p.Feed(k)
	}
	return r
}

func TestParser(t *testing.T) {
	for _, c := range []struct {
		keys   []string
		action string
		count  int
	}{
		{[]string{"j"}, "down", 0},
		{[]string{"5", "j"}, "down", 5},
		{[]string{"1", "2", "G"}, "bottom", 12},
		{[]string{"g", "g"}, "top", 0},
		{[]string{"s", "5"}, "sched.5pm", 0}, // a digit after a prefix is a key, not a count
		{[]string{"3", "s", "t"}, "sched.eod", 3},
		{[]string{"s", " "}, "sched.custom", 0},
		{[]string{" ", "t"}, "themes", 0},
		{[]string{" ", "j"}, "down", 0},      // not a leader key: runs as usual
		{[]string{" ", "5", "j"}, "down", 5}, // a count after the leader, too
		{[]string{"tab"}, "nextview", 0},
		{[]string{"ctrl+d"}, "halfdown", 0},
	} {
		p := parser("ready")
		r := feed(p, c.keys...)
		if r.Action != c.action || r.Count != c.count {
			t.Errorf("%q → %q ×%d, want %q ×%d", c.keys, r.Action, r.Count, c.action, c.count)
		}
		if p.Pending() || p.Count() != 0 {
			t.Errorf("%q left state behind: %q", c.keys, p.Typed())
		}
	}
}

func TestZeroIsNotACountOnItsOwn(t *testing.T) {
	p := parser("ready")
	if r := p.Feed("0"); r.Known {
		t.Errorf("0 alone should be unbound, got %+v", r)
	}
	if r := feed(p, "1", "0", "j"); r.Count != 10 {
		t.Errorf("10j count = %d", r.Count)
	}
}

func TestUnknownSequenceResets(t *testing.T) {
	p := parser("ready")
	if r := feed(p, "5", "s", "q"); r.Known || r.Action != "" {
		t.Errorf("s q should be unknown, got %+v", r)
	}
	if p.Pending() || p.Typed() != "" {
		t.Errorf("state not reset: %q", p.Typed())
	}
}

func TestEscClears(t *testing.T) {
	p := parser("ready")
	feed(p, "3", "g")
	if r := p.Feed("esc"); r.Action != "esc" || p.Pending() {
		t.Errorf("esc: %+v, pending %v", r, p.Pending())
	}
}

func TestTypedAndTitle(t *testing.T) {
	p := parser("ready")
	feed(p, "4", "s")
	if got := p.Typed(); got != "4s" {
		t.Errorf("Typed = %q", got)
	}
	if got := p.Title(); got != "4s  schedule" {
		t.Errorf("Title = %q", got)
	}
	p.Reset()
	feed(p, " ")
	if got := p.Title(); got != "␣  leader" || !p.Leader() {
		t.Errorf("leader Title = %q, Leader %v", got, p.Leader())
	}
	feed(p, "backspace")
	if got := p.Title(); got != "base layer  (␣ leader)" {
		t.Errorf("base Title = %q", got)
	}
}

func TestHints(t *testing.T) {
	p := parser("ready")
	feed(p, "s")
	hints := p.Hints()
	got := map[string]string{}
	for _, h := range hints {
		got[h.Key] = h.Desc
	}
	for k, want := range map[string]string{"t": "end of day", "5": "5pm", "␣": "pick a date…"} {
		if got[k] != want {
			t.Errorf("hint %s = %q, want %q", k, got[k], want)
		}
	}
	if hints[0].Key != "1" {
		t.Errorf("digits should sort first, got %s", hints[0].Key)
	}
}

func TestHintsNameNestedPrefixes(t *testing.T) {
	p := New([]Binding{{Keys: K("space", "g", "x"), Action: "x", Desc: "x"}}, map[string]string{"space g": "git"})
	p.Feed(" ")
	if h := p.Hints(); len(h) != 1 || h[0].Desc != "+git" || !h[0].Folder {
		t.Errorf("hints = %+v", h)
	}
}

func TestHintsShareCellsForOneAction(t *testing.T) {
	p := parser("ready")
	feed(p, " ", "backspace")
	var quit, down []string
	for _, h := range p.Hints() {
		switch h.Desc {
		case "quit":
			quit = append(quit, h.Key)
		case "down":
			down = append(down, h.Key)
		}
	}
	if !slices.Equal(quit, []string{"q ctrl+c"}) || !slices.Equal(down, []string{"j ↓"}) {
		t.Errorf("cells = %q %q", quit, down)
	}
}

func TestViews(t *testing.T) {
	p := parser("ready")
	if r := p.Feed("x"); r.Action != "delete" {
		t.Errorf("x in ready = %+v", r)
	}
	p.SetView("quotes")
	if r := p.Feed("x"); r.Action != "remove" {
		t.Errorf("x in quotes = %+v", r)
	}
	if r := p.Feed("d"); r.Known {
		t.Errorf("d in quotes = %+v", r)
	}
	// A binding can belong to several views.
	p.SetView("all")
	if r := p.Feed("d"); r.Action != "done" {
		t.Errorf("d in all = %+v", r)
	}
	p.SetView("done")
	var descs []string
	for _, b := range p.Bindings() {
		if b.Action == "done" {
			descs = append(descs, b.Desc)
		}
	}
	if !slices.Equal(descs, []string{"reopen"}) {
		t.Errorf("done's keymap = %q", descs)
	}
}

func TestRemap(t *testing.T) {
	b, unknown := Remap(keymap, map[string][]string{"done": {"D", "g x"}, "nope": {"z"}})
	if !slices.Equal(unknown, []string{"nope"}) {
		t.Errorf("unknown = %v", unknown)
	}
	p := New(b, prefixes)
	p.SetView("ready")
	if r := p.Feed("d"); r.Action == "done" {
		t.Error("old key d still runs done")
	}
	if r := p.Feed("D"); r.Action != "done" {
		t.Errorf("D = %+v", r)
	}
	if r := feed(p, "g", "x"); r.Action != "done" {
		t.Errorf("g x = %+v", r)
	}
	if r := feed(p, "g", "g"); r.Action != "top" {
		t.Errorf("gg broken by remap: %+v", r)
	}
	// An action bound in several views keeps them all.
	p.SetView("done")
	if r := p.Feed("D"); r.Action != "done" {
		t.Errorf("D in done = %+v", r)
	}
}

// Ported from vi-ble's space_backspace_shows_the_base_layer.
func TestBaseLayer(t *testing.T) {
	p := parser("ready")
	if r := feed(p, " ", "backspace"); r.Action != "" || !r.Known || !p.Base() || p.Pending() {
		t.Fatalf("space ⌫: %+v base %v", r, p.Base())
	}
	got := map[string]string{}
	for _, h := range p.Hints() {
		got[h.Key] = h.Desc
	}
	for k, want := range map[string]string{"j ↓": "down", "s": "+schedule", "g": "+go", "␣": "+leader", "d": "done"} {
		if got[k] != want {
			t.Errorf("base hint %q = %q, want %q (all: %v)", k, got[k], want, got)
		}
	}
	if _, ok := got["5"]; ok {
		t.Error("base layer shows a key from under a prefix")
	}
	// The next key runs as usual and closes it.
	if r := feed(p, "5", "j"); r.Action != "down" || r.Count != 5 || p.Base() {
		t.Fatalf("5j from base: %+v base %v", r, p.Base())
	}
	// Space goes back to the leader; backspace twice then closes everything.
	feed(p, " ", "backspace", " ")
	if p.Base() || !p.Leader() {
		t.Fatalf("space from base: base %v leader %v", p.Base(), p.Leader())
	}
	feed(p, "backspace")
	if !p.Base() {
		t.Fatal("⌫ from leader should reopen the base layer")
	}
	if r := p.Feed("backspace"); r.Action != "" || p.Base() || p.Pending() || p.Typed() != "" {
		t.Fatalf("⌫ from base should close: %+v base %v typed %q", r, p.Base(), p.Typed())
	}
	feed(p, " ", "backspace")
	if r := p.Feed("esc"); r.Action != "" || p.Base() {
		t.Fatalf("esc in base: %+v", r)
	}
}

func TestBackspaceClimbsOutOfAPrefix(t *testing.T) {
	p := parser("ready")
	feed(p, "3", "s")
	if r := p.Feed("backspace"); r.Action != "" || p.Pending() || p.Base() || p.Count() != 0 {
		t.Fatalf("s ⌫: %+v pending %v base %v count %d", r, p.Pending(), p.Base(), p.Count())
	}
	if r := feed(p, "g", "backspace", "g", "g"); r.Action != "top" {
		t.Errorf("g ⌫ gg = %+v", r)
	}
	if r := p.Feed("backspace"); r.Known {
		t.Errorf("lone ⌫ = %+v", r)
	}
}
