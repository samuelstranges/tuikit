package widget

import (
	"strings"

	"github.com/charmbracelet/bubbles/cursor"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/samuelstranges/tuikit/keys"
	"github.com/samuelstranges/tuikit/mouse"
	"github.com/samuelstranges/tuikit/paint"
)

// Help lists every key of a keymap once per action, grouped, with a filter.
type Help struct {
	lines  []helpLine
	scroll int
	filter *textinput.Model
}

type helpLine struct {
	group bool
	keys  string
	desc  string
}

// NewHelp lists bindings by group, in the order of groups; bindings in
// other groups are left out. An action's keys share a line.
func NewHelp(bindings []keys.Binding, groups []string) *Help {
	type entry struct {
		keys []string
		desc string
	}
	byGroup := map[string][]*entry{}
	seen := map[string]*entry{}
	for _, b := range bindings {
		var shown []string
		for _, k := range b.Keys {
			shown = append(shown, keys.Display(k))
		}
		ks := strings.Join(shown, "")
		id := b.Group + "/" + b.Action
		if e, ok := seen[id]; ok {
			e.keys = append(e.keys, ks)
			continue
		}
		e := &entry{keys: []string{ks}, desc: b.Desc}
		seen[id] = e
		byGroup[b.Group] = append(byGroup[b.Group], e)
	}
	h := &Help{}
	for _, g := range groups {
		if len(byGroup[g]) == 0 {
			continue
		}
		h.lines = append(h.lines, helpLine{group: true, desc: g})
		for _, e := range byGroup[g] {
			h.lines = append(h.lines, helpLine{keys: strings.Join(e.keys, " "), desc: e.desc})
		}
	}
	return h
}

// HelpRows is how many lines of keys fit on a screen h rows high.
func HelpRows(h int) int { return max(h-10, 5) }

// visible is the help after the filter.
func (h *Help) visible() []helpLine {
	if h.filter == nil || h.filter.Value() == "" {
		return h.lines
	}
	q := strings.ToLower(h.filter.Value())
	var out []helpLine
	for _, l := range h.lines {
		if !l.group && (strings.Contains(strings.ToLower(l.desc), q) || strings.Contains(strings.ToLower(l.keys), q)) {
			out = append(out, l)
		}
	}
	return out
}

// Key handles a keypress; closed means the help should go. rows is
// HelpRows of the screen.
func (h *Help) Key(msg tea.KeyMsg, rows int) (closed bool, cmd tea.Cmd) {
	if h.filter != nil && h.filter.Focused() {
		switch msg.String() {
		case "esc":
			h.filter = nil
		case "enter":
			h.filter.Blur()
		default:
			*h.filter, cmd = h.filter.Update(msg)
			h.scroll = 0
			return false, cmd
		}
		return false, nil
	}
	maxScroll := max(len(h.visible())-rows, 0)
	switch msg.String() {
	case "j", "down":
		h.scroll = min(h.scroll+1, maxScroll)
	case "k", "up":
		h.scroll = max(h.scroll-1, 0)
	case "ctrl+d":
		h.scroll = min(h.scroll+rows/2, maxScroll)
	case "ctrl+u":
		h.scroll = max(h.scroll-rows/2, 0)
	case "g":
		h.scroll = 0
	case "G":
		h.scroll = maxScroll
	case "/":
		in := textinput.New()
		in.Cursor.SetMode(cursor.CursorStatic)
		in.Prompt = "/"
		in.Focus()
		h.filter = &in
	case "esc", "q", "?", "ctrl+c":
		if h.filter != nil {
			h.filter = nil
			return false, nil
		}
		return true, nil
	}
	return false, nil
}

// Mouse scrolls the help with the wheel. rows is HelpRows of the screen.
func (h *Help) Mouse(ev mouse.Event, rows int) {
	maxScroll := max(len(h.visible())-rows, 0)
	switch ev {
	case mouse.WheelDown:
		h.scroll = min(h.scroll+3, maxScroll)
	case mouse.WheelUp:
		h.scroll = max(h.scroll-3, 0)
	}
}

// View draws the help for a screen width wide, with rows lines of keys.
func (h *Help) View(p paint.Palette, width, rows int, title string) string {
	w := min(width-6, 64)
	vis := h.visible()
	var lines []string
	for i := h.scroll; i < min(h.scroll+rows, len(vis)); i++ {
		l := vis[i]
		if l.group {
			lines = append(lines, spaces(1, p.Overlay)+on(p.Accent2, p.Overlay).Bold(true).Render(l.desc))
			continue
		}
		lines = append(lines, spaces(3, p.Overlay)+fit(on(p.Accent, p.Overlay).Bold(true).Render(l.keys), 16, p.Overlay)+on(p.Fg, p.Overlay).Render(cut(l.desc, w-20)))
	}
	for len(lines) < rows {
		lines = append(lines, "")
	}
	footer := on(p.Subtle, p.Overlay).Render("j/k scroll · / filter · esc close")
	if h.filter != nil {
		in := *h.filter
		paint.StyleInput(&in, p.Fg, p.Subtle, p.Overlay)
		footer = in.View()
	}
	lines = append(lines, "", spaces(1, p.Overlay)+footer)
	return paint.Box(lines, w, len(lines), title, p.Accent, p.Overlay, p.Accent)
}
