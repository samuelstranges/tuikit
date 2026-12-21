package widget

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/samuelstranges/tuikit/paint"
)

// Confirm asks before doing something: y or n, or a choice of options.
type Confirm struct {
	Title string
	Body  []string
	Yes   func() tea.Cmd // for a yes/no question
	Opts  []Option       // set instead of Yes for a choice; enter picks the first
	Note  string         // a quiet line after y / n, such as "u undoes it"
}

// Option is one answer to a choice.
type Option struct {
	Key, Label string
	Run        func() tea.Cmd
}

// Key handles a keypress. closed means the box should go; run, when set, is
// what to do then. Remove the box before calling run, as run may open
// another one.
func (c *Confirm) Key(msg tea.KeyMsg) (closed bool, run func() tea.Cmd) {
	k := msg.String()
	if c.Opts != nil {
		if k == "esc" || k == "q" || k == "ctrl+c" {
			return true, nil
		}
		for i, o := range c.Opts {
			if k == o.Key || k == "enter" && i == 0 {
				return true, o.Run
			}
		}
		return false, nil
	}
	switch k {
	case "y", "Y", "enter":
		return true, c.Yes
	case "n", "N", "esc", "q", "ctrl+c":
		return true, nil
	}
	return false, nil
}

// Click handles a click at column x, row y of the box (0, 0 is its
// corner): on an answer, it is that key. Elsewhere in the box it does
// nothing; a click outside the box is the app's to treat as no.
func (c *Confirm) Click(x, y int) (closed bool, run func() tea.Cmd) {
	if y != len(c.Body)+3 {
		return false, nil
	}
	// The answers sit after the border and two spaces; each is a key, then
	// its label.
	at := 3
	hit := func(key, label string) bool {
		w := ansi.StringWidth(" "+key+" ") + ansi.StringWidth(label)
		in := x >= at && x < at+w
		at += w
		return in
	}
	if c.Opts != nil {
		for _, o := range c.Opts {
			if hit(o.Key, " "+o.Label+"   ") {
				return true, o.Run
			}
		}
		return false, nil
	}
	if hit("y", " yes   ") {
		return true, c.Yes
	}
	if hit("n", " no") {
		return true, nil
	}
	return false, nil
}

// View draws the box for a screen width wide: a warning color for yes/no,
// the accent for a choice.
func (c *Confirm) View(p paint.Palette, width int) string {
	w := 44
	for _, l := range c.Body {
		w = max(w, ansi.StringWidth(l)+4)
	}
	w = min(w, width-4)
	lines := []string{""}
	for _, l := range c.Body {
		lines = append(lines, spaces(2, p.Overlay)+on(p.Fg, p.Overlay).Render(cut(l, w-4)))
	}
	if c.Opts != nil {
		keys := spaces(2, p.Overlay)
		for i, o := range c.Opts {
			st := on(p.Fg, p.Border).Bold(true)
			if i == 0 {
				st = on(p.Bg, p.Accent).Bold(true)
			}
			keys += st.Render(" "+o.Key+" ") + on(p.Fg, p.Overlay).Render(" "+o.Label+"   ")
		}
		lines = append(lines, "", keys+on(p.Subtle, p.Overlay).Render("esc"))
		return paint.Box(lines, w, len(lines), c.Title, p.Accent, p.Overlay, p.Accent)
	}
	answer := spaces(2, p.Overlay) +
		on(p.Bg, p.Warn).Bold(true).Render(" y ") + on(p.Fg, p.Overlay).Render(" yes   ") +
		on(p.Fg, p.Border).Bold(true).Render(" n ")
	if c.Note != "" {
		answer += on(p.Fg, p.Overlay).Render(" no   ") + on(p.Subtle, p.Overlay).Render(c.Note)
	} else {
		answer += on(p.Fg, p.Overlay).Render(" no")
	}
	lines = append(lines, "", answer)
	return paint.Box(lines, w, len(lines), c.Title, p.Warn, p.Overlay, p.Warn)
}
