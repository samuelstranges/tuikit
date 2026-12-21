package widget

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"

	"github.com/samuelstranges/tuikit/keys"
	"github.com/samuelstranges/tuikit/mouse"
	"github.com/samuelstranges/tuikit/paint"
	"github.com/samuelstranges/tuikit/theme"
)

func init() { lipgloss.SetColorProfile(termenv.TrueColor) }

var pal = paint.New(theme.All[0], false)

func key(k string) tea.KeyMsg {
	switch k {
	case "esc":
		return tea.KeyMsg{Type: tea.KeyEsc}
	case "enter":
		return tea.KeyMsg{Type: tea.KeyEnter}
	}
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)}
}

var keymap = []keys.Binding{
	{Keys: keys.K("j"), Action: "down", Desc: "down", Group: "Move"},
	{Keys: keys.K("down"), Action: "down", Desc: "down", Group: "Move"},
	{Keys: keys.K("r", "1"), Action: "rate.1", Desc: "★", Group: "Rate"},
	{Keys: keys.K("r", "x"), Action: "rate.0", Desc: "clear", Group: "Rate"},
	{Keys: keys.K("space", "t"), Action: "themes", Desc: "themes", Group: "App"},
	{Keys: keys.K("q"), Action: "quit", Desc: "quit", Group: "Secret"},
}

// square checks a popup is a rectangle: every line as wide as the first.
func square(t *testing.T, label, s string) []string {
	t.Helper()
	lines := strings.Split(ansi.Strip(s), "\n")
	for _, l := range lines {
		if ansi.StringWidth(l) != ansi.StringWidth(lines[0]) {
			t.Errorf("%s: ragged line %q", label, l)
		}
	}
	return lines
}

func TestWhichKey(t *testing.T) {
	p := keys.New(keymap, map[string]string{"r": "rate", "space": "leader"})
	p.Feed("r")
	stars := lipgloss.Color("#ff0000")
	view := WhichKey(pal, p, 100, 30, func(h keys.Hint) lipgloss.TerminalColor {
		if strings.HasPrefix(h.Desc, "★") {
			return stars
		}
		return nil
	})
	lines := square(t, "which-key", view)
	if !strings.HasPrefix(lines[0], "╭─ r  rate ") || !strings.Contains(lines[1], "1 → ★") || !strings.Contains(lines[1], "x → clear") {
		t.Errorf("which-key:\n%s", strings.Join(lines, "\n"))
	}
	if !strings.Contains(view, "38;2;255;0;0") {
		t.Error("the color hook was not used")
	}
	p.Reset()
	p.Feed(" ")
	if lines := square(t, "leader", WhichKey(pal, p, 100, 30, nil)); !strings.Contains(lines[len(lines)-1], "⌫ base layer · esc close") {
		t.Errorf("leader footer: %q", lines[len(lines)-1])
	}
	if WhichKey(pal, p, 100, 5, nil) != "" {
		t.Error("a tiny screen shows no hints")
	}
}

func TestHelp(t *testing.T) {
	h := NewHelp(keymap, []string{"Move", "Rate", "App"})
	view := ansi.Strip(h.View(pal, 80, 8, "Keys"))
	for _, want := range []string{"Keys", "Move", "j ↓", "r1", "␣t"} {
		if !strings.Contains(view, want) {
			t.Errorf("help lacks %q:\n%s", want, view)
		}
	}
	if strings.Contains(view, "Secret") {
		t.Error("groups not asked for are left out")
	}
	h.Key(key("/"), 8)
	for _, r := range "clear" {
		h.Key(key(string(r)), 8)
	}
	if view := ansi.Strip(h.View(pal, 80, 8, "Keys")); strings.Contains(view, "down") || !strings.Contains(view, "clear") {
		t.Errorf("filtered:\n%s", view)
	}
	h.Key(key("esc"), 8) // clears the filter
	if closed, _ := h.Key(key("esc"), 8); !closed {
		t.Error("esc should close the help")
	}
}

func TestConfirm(t *testing.T) {
	ran := ""
	c := &Confirm{Title: "Delete?", Body: []string{"• one"}, Note: "u undoes it", Yes: func() tea.Cmd { ran = "yes"; return nil }}
	if !strings.Contains(ansi.Strip(c.View(pal, 80)), " n  no   u undoes it") {
		t.Error("note missing")
	}
	if closed, run := c.Key(key("z")); closed || run != nil {
		t.Error("other keys do nothing")
	}
	if closed, run := c.Key(key("y")); !closed || run == nil {
		t.Fatal("y should run yes")
	} else {
		run()
	}
	if closed, run := c.Key(key("n")); !closed || run != nil || ran != "yes" {
		t.Error("n closes without running")
	}
	choice := &Confirm{Title: "Which?", Opts: []Option{{"t", "this one", func() tea.Cmd { ran = "t"; return nil }}, {"a", "all", func() tea.Cmd { ran = "a"; return nil }}}}
	if _, run := choice.Key(key("enter")); run == nil {
		t.Fatal("enter picks the first")
	} else {
		run()
	}
	if ran != "t" {
		t.Errorf("ran %q", ran)
	}
	square(t, "choice", choice.View(pal, 80))
}

func TestThemes(t *testing.T) {
	th := NewThemes("nord")
	if th.Current().ID != "nord" {
		t.Errorf("opens on %s", th.Current().ID)
	}
	if th.Key(key("j")) != ThemePreview || th.Current().ID != "everforest" {
		t.Errorf("j → %s", th.Current().ID)
	}
	if th.Key(key("j")) != ThemePreview || th.Current().ID != "everforest" {
		t.Error("j at the end stays")
	}
	if th.Key(key("g")) != ThemePreview || th.Current().ID != theme.All[0].ID {
		t.Error("g goes to the top")
	}
	if th.Key(key("z")) != ThemeNothing || th.Key(key("enter")) != ThemeChosen || th.Key(key("esc")) != ThemeCancel || th.Before().ID != "nord" {
		t.Error("events")
	}
	lines := square(t, "themes", th.View(pal))
	if len(lines) != len(theme.All)+4 || !strings.Contains(lines[1], "▌ Tokyo Night") {
		t.Errorf("themes:\n%s", strings.Join(lines, "\n"))
	}
}

// find is the cell where text first appears in a drawn popup.
func find(t *testing.T, view, text string) (x, y int) {
	t.Helper()
	for y, l := range strings.Split(ansi.Strip(view), "\n") {
		if i := strings.Index(l, text); i >= 0 {
			return ansi.StringWidth(l[:i]), y
		}
	}
	t.Fatalf("%q not in\n%s", text, ansi.Strip(view))
	return 0, 0
}

func TestWhichKeyAt(t *testing.T) {
	p := keys.New(keymap, map[string]string{"r": "rate", "space": "leader"})
	p.Feed("r")
	view := WhichKey(pal, p, 100, 30, nil)
	x, y := find(t, view, "clear")
	if got := WhichKeyAt(p, 100, 30, x, y); got != "x" {
		t.Errorf("click on clear = %q", got)
	}
	x, y = find(t, view, "1 →")
	if got := WhichKeyAt(p, 100, 30, x, y); got != "1" {
		t.Errorf("click on 1 = %q", got)
	}
	if got := WhichKeyAt(p, 100, 30, 0, 0); got != "" {
		t.Errorf("click on the border = %q", got)
	}
	p.Reset()
	p.Feed(" ")
	p.Feed("backspace")
	view = WhichKey(pal, p, 100, 30, nil)
	x, y = find(t, view, "+leader")
	if got := WhichKeyAt(p, 100, 30, x, y); got != "space" {
		t.Errorf("click on the leader folder = %q", got)
	}
}

func TestConfirmClick(t *testing.T) {
	ran := false
	c := &Confirm{Title: "Delete?", Body: []string{"• one", "• two"}, Note: "u undoes it", Yes: func() tea.Cmd { ran = true; return nil }}
	view := c.View(pal, 80)
	x, y := find(t, view, "yes")
	if closed, run := c.Click(x, y); !closed || run == nil {
		t.Fatal("a click on yes should run it")
	} else {
		run()
	}
	x, y = find(t, view, " n ")
	if closed, run := c.Click(x+1, y); !closed || run != nil {
		t.Error("a click on n closes without running")
	}
	x, y = find(t, view, "• one")
	if closed, _ := c.Click(x, y); closed {
		t.Error("a click on the body does nothing")
	}
	x, y = find(t, view, "u undoes")
	if closed, _ := c.Click(x, y); closed {
		t.Error("a click on the note does nothing")
	}
	if !ran {
		t.Error("yes did not run")
	}
	choice := &Confirm{Title: "Which?", Opts: []Option{{"t", "this one", nil}, {"a", "all", func() tea.Cmd { return nil }}}}
	x, y = find(t, choice.View(pal, 80), "all")
	if closed, run := choice.Click(x, y); !closed || run == nil {
		t.Error("a click on all should pick it")
	}
}

func TestThemesMouse(t *testing.T) {
	th := NewThemes(theme.All[0].ID)
	x, y := find(t, th.View(pal), theme.All[2].Name)
	if th.Mouse(mouse.Click, x, y) != ThemePreview || th.Current().ID != theme.All[2].ID {
		t.Errorf("click previews, got %s", th.Current().ID)
	}
	if th.Mouse(mouse.Click, x, y) != ThemeChosen {
		t.Error("a click on the shown theme keeps it")
	}
	if th.Mouse(mouse.WheelDown, 0, 0) != ThemePreview || th.Current().ID != theme.All[3].ID {
		t.Error("the wheel moves")
	}
	if th.Mouse(mouse.Click, 0, 0) != ThemeNothing {
		t.Error("a click on the border does nothing")
	}
}

func TestHelpWheel(t *testing.T) {
	h := NewHelp(keymap, []string{"Move", "Rate", "App"})
	h.Mouse(mouse.WheelDown, 2)
	if !strings.Contains(ansi.Strip(h.View(pal, 80, 2, "Keys")), "clear") {
		t.Errorf("wheel did not scroll:\n%s", ansi.Strip(h.View(pal, 80, 2, "Keys")))
	}
	h.Mouse(mouse.WheelUp, 2)
	if !strings.Contains(ansi.Strip(h.View(pal, 80, 2, "Keys")), "Move") {
		t.Error("wheel up did not scroll back")
	}
}
