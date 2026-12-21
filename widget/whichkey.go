// Package widget holds the popups a vim-like TUI shares: which-key hints,
// the help screen, a yes/no confirm and the theme picker. Each draws itself
// from a paint.Palette and handles its own keys; the app decides what the
// result means.
package widget

import (
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/samuelstranges/tuikit/keys"
	"github.com/samuelstranges/tuikit/paint"
)

var (
	on     = paint.On
	fit    = paint.Fit
	spaces = paint.Spaces
	cut    = paint.Cut
)

// WhichKey is the hints popup for what can follow the keys typed so far,
// in columns, never wider than 80 columns (120 for the long base layer). It
// is empty when there is nothing to show; w and h are the screen's. Dock it
// at the bottom, above the status line, with paint.Place.
//
// color picks a hint's description color; nil, or a nil result, keeps the
// default (prefixes in the second accent, the rest in the text color).
func WhichKey(p paint.Palette, parser *keys.Parser, width, height int, color func(keys.Hint) lipgloss.TerminalColor) string {
	l, ok := layout(parser, width, height)
	if !ok {
		return ""
	}
	var lines []string
	for r := 0; r < l.rows; r++ {
		line := spaces(1, p.Overlay)
		for _, h := range l.hints[r*l.cols : min((r+1)*l.cols, len(l.hints))] {
			desc := on(p.Fg, p.Overlay)
			if h.Folder {
				desc = on(p.Accent2, p.Overlay)
			}
			if color != nil {
				if c := color(h); c != nil {
					desc = on(c, p.Overlay)
				}
			}
			key := on(p.Accent, p.Overlay).Bold(true).Render(h.Key)
			line += spaces(l.keyW-ansi.StringWidth(h.Key), p.Overlay) + key + on(p.Subtle, p.Overlay).Render(" → ") +
				fit(desc.Render(cut(h.Desc, l.descW)), l.descW, p.Overlay) + spaces(2, p.Overlay)
		}
		lines = append(lines, line)
	}
	footer := ""
	switch {
	case parser.Base():
		footer = "␣ leader · esc close"
	case parser.Leader():
		footer = "⌫ base layer · esc close"
	}
	return paint.FootedBox(lines, l.w, len(lines), parser.Title(), footer, p.Accent, p.Overlay, p.Accent, p.Muted)
}

// WhichKeyAt is the key to feed for the hint at column x, row y of the
// popup WhichKey draws for the same parser and screen (0, 0 is its corner),
// or "" if no hint is there.
func WhichKeyAt(parser *keys.Parser, width, height, x, y int) string {
	l, ok := layout(parser, width, height)
	if !ok || y < 1 || y > l.rows || x < 2 {
		return ""
	}
	col := (x - 2) / l.cellW()
	i := (y-1)*l.cols + col
	if col >= l.cols || i >= len(l.hints) {
		return ""
	}
	return l.hints[i].Next
}

// whichKeyLayout is how the hints fall into rows and columns.
type whichKeyLayout struct {
	hints                   []keys.Hint
	keyW, descW, cols, rows int
	w                       int // inside the border
}

func (l whichKeyLayout) cellW() int { return l.keyW + 3 + l.descW + 2 }

func layout(parser *keys.Parser, width, height int) (whichKeyLayout, bool) {
	hints := parser.Hints()
	if len(hints) == 0 || height < 6 {
		return whichKeyLayout{}, false
	}
	limit := 80
	if len(hints) > 24 {
		limit = 120
	}
	l := whichKeyLayout{hints: hints, keyW: 1, descW: 1, w: min(width, limit) - 2}
	for _, h := range hints {
		l.keyW = max(l.keyW, ansi.StringWidth(h.Key))
		l.descW = max(l.descW, ansi.StringWidth(h.Desc))
	}
	l.descW = min(l.descW, 30)
	l.cols = max((l.w-2)/l.cellW(), 1)
	if l.cols == 1 {
		l.descW = max(l.w-2-l.keyW-3, 4)
	} else {
		// Shrink to the content: few hints need no 80-column box.
		rows := (len(hints) + l.cols - 1) / l.cols
		l.cols = (len(hints) + rows - 1) / rows
		l.w = min(l.w, max(l.cols*l.cellW()+1, 36))
	}
	l.rows = min((len(hints)+l.cols-1)/l.cols, height-4)
	return l, true
}
