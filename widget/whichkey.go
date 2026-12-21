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
	hints := parser.Hints()
	if len(hints) == 0 || height < 6 {
		return ""
	}
	limit := 80
	if len(hints) > 24 {
		limit = 120
	}
	w := min(width, limit) - 2 // inside the border
	keyW, descW := 1, 1
	for _, h := range hints {
		keyW = max(keyW, ansi.StringWidth(h.Key))
		descW = max(descW, ansi.StringWidth(h.Desc))
	}
	descW = min(descW, 30)
	cellW := keyW + 3 + descW + 2
	cols := max((w-2)/cellW, 1)
	if cols == 1 {
		descW = max(w-2-keyW-3, 4)
	} else {
		// Shrink to the content: few hints need no 80-column box.
		rows := (len(hints) + cols - 1) / cols
		cols = (len(hints) + rows - 1) / rows
		w = min(w, max(cols*cellW+1, 36))
	}
	var lines []string
	for i := 0; i < len(hints); i += cols {
		line := spaces(1, p.Overlay)
		for _, h := range hints[i:min(i+cols, len(hints))] {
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
			line += spaces(keyW-ansi.StringWidth(h.Key), p.Overlay) + key + on(p.Subtle, p.Overlay).Render(" → ") +
				fit(desc.Render(cut(h.Desc, descW)), descW, p.Overlay) + spaces(2, p.Overlay)
		}
		lines = append(lines, line)
	}
	if room := height - 4; len(lines) > room {
		lines = lines[:room]
	}
	footer := ""
	switch {
	case parser.Base():
		footer = "␣ leader · esc close"
	case parser.Leader():
		footer = "⌫ base layer · esc close"
	}
	return paint.FootedBox(lines, w, len(lines), parser.Title(), footer, p.Accent, p.Overlay, p.Accent, p.Muted)
}
