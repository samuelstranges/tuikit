// Package paint turns a theme into lipgloss colors and draws the small
// pieces every screen shares: padded cells, rounded boxes, popups laid over
// the screen, tag chips, pills and gauges.
//
// Every piece of text sets its own background, so a reset inside a line
// never leaves a gap, and a frame always fills the terminal exactly.
package paint

import (
	"fmt"
	"hash/fnv"
	"strings"

	"github.com/charmbracelet/bubbles/cursor"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/lucasb-eyer/go-colorful"

	"github.com/samuelstranges/tuikit/theme"
)

// Palette is a theme as lipgloss colors.
type Palette struct {
	T           theme.Theme
	Transparent bool // Bg is no color, so terminal blur shows through

	Bg, Surface, Overlay, Border, Selection lipgloss.TerminalColor
	Fg, Muted, Subtle, Accent, Accent2      lipgloss.TerminalColor
	OK, Warn, Err, Tag                      lipgloss.TerminalColor
}

// New is the palette for a theme.
func New(t theme.Theme, transparent bool) Palette {
	c := func(h string) lipgloss.TerminalColor { return lipgloss.Color(h) }
	p := Palette{
		T: t, Transparent: transparent,
		Bg: c(t.Bg), Surface: c(t.Surface), Overlay: c(t.Overlay), Border: c(t.Border), Selection: c(t.Selection),
		Fg: c(t.Fg), Muted: c(t.Muted), Subtle: c(t.Subtle), Accent: c(t.Accent), Accent2: c(t.Accent2),
		OK: c(t.OK), Warn: c(t.Warn), Err: c(t.Error), Tag: c(t.Tag),
	}
	if transparent {
		p.Bg = lipgloss.NoColor{}
	}
	return p
}

// Color turns a background hex into a terminal color, leaving the plain
// background out when transparent.
func (p Palette) Color(hex string) lipgloss.TerminalColor {
	if p.Transparent && hex == p.T.Bg {
		return lipgloss.NoColor{}
	}
	return lipgloss.Color(hex)
}

// On is a text style with fg on bg.
func On(fg, bg lipgloss.TerminalColor) lipgloss.Style {
	return lipgloss.NewStyle().Foreground(fg).Background(bg)
}

// Blend mixes two hex colors; t=0 gives a, t=1 gives b.
func Blend(a, b string, t float64) lipgloss.TerminalColor {
	ca, err1 := colorful.Hex(a)
	cb, err2 := colorful.Hex(b)
	if err1 != nil || err2 != nil {
		return lipgloss.Color(a)
	}
	return lipgloss.Color(ca.BlendLab(cb, t).Clamped().Hex())
}

// BlendHex is Blend as a hex string.
func BlendHex(a, b string, t float64) string {
	if c, ok := Blend(a, b, t).(lipgloss.Color); ok {
		return string(c)
	}
	return a
}

// Fit pads or cuts a styled string to exactly w cells, padding with bg.
func Fit(s string, w int, bg lipgloss.TerminalColor) string {
	if w <= 0 {
		return ""
	}
	n := ansi.StringWidth(s)
	if n > w {
		return ansi.Truncate(s, w, "…")
	}
	return s + Spaces(w-n, bg)
}

// Spaces is n cells of bg.
func Spaces(n int, bg lipgloss.TerminalColor) string {
	if n <= 0 {
		return ""
	}
	return lipgloss.NewStyle().Background(bg).Render(strings.Repeat(" ", n))
}

// Cut shortens plain text to w cells with an ellipsis.
func Cut(s string, w int) string {
	if w <= 0 {
		return ""
	}
	if ansi.StringWidth(s) <= w {
		return s
	}
	return ansi.Truncate(s, w, "…")
}

// Box draws lines inside a rounded border, each line padded to w, with a
// title set into the top border.
func Box(lines []string, w, h int, title string, borderColor, bg, titleColor lipgloss.TerminalColor) string {
	return FootedBox(lines, w, h, title, "", borderColor, bg, titleColor, borderColor)
}

// FootedBox is Box with a label set into the right of the bottom border.
func FootedBox(lines []string, w, h int, title, footer string, borderColor, bg, titleColor, footerColor lipgloss.TerminalColor) string {
	bs := On(borderColor, bg)
	var b strings.Builder
	if title != "" {
		t := " " + Cut(title, w-3) + " "
		rest := w - 1 - ansi.StringWidth(t)
		b.WriteString(bs.Render("╭─") + On(titleColor, bg).Bold(true).Render(t) + bs.Render(strings.Repeat("─", max(rest, 0))+"╮"))
	} else {
		b.WriteString(bs.Render("╭" + strings.Repeat("─", w) + "╮"))
	}
	for i := 0; i < h; i++ {
		line := ""
		if i < len(lines) {
			line = lines[i]
		}
		b.WriteString("\n" + bs.Render("│") + Fit(line, w, bg) + bs.Render("│"))
	}
	if footer != "" {
		f := " " + Cut(footer, w-3) + " "
		rest := w - 1 - ansi.StringWidth(f)
		b.WriteString("\n" + bs.Render("╰"+strings.Repeat("─", max(rest, 0))) + On(footerColor, bg).Render(f) + bs.Render("─╯"))
	} else {
		b.WriteString("\n" + bs.Render("╰"+strings.Repeat("─", w)+"╯"))
	}
	return b.String()
}

// Place draws fg over bg with its top-left corner at column x, row y.
func Place(bg, fg string, x, y int) string {
	bl := strings.Split(bg, "\n")
	for i, line := range strings.Split(fg, "\n") {
		row := y + i
		if row < 0 || row >= len(bl) {
			continue
		}
		base := bl[row]
		w := ansi.StringWidth(line)
		left := ansi.Truncate(base, x, "")
		if pad := x - ansi.StringWidth(left); pad > 0 {
			left += strings.Repeat(" ", pad)
		}
		right := ansi.TruncateLeft(base, x+w, "")
		bl[row] = left + "\x1b[0m" + line + "\x1b[0m" + right
	}
	return strings.Join(bl, "\n")
}

// Center draws popup in the middle of screen, which is w×h cells.
func Center(screen, popup string, w, h int) string {
	x, y := Centered(popup, w, h)
	return Place(screen, popup, x, y)
}

// Centered is where Center puts popup's top-left corner on a w×h screen,
// for turning a click into a cell of the popup.
func Centered(popup string, w, h int) (x, y int) {
	pw, ph := lipgloss.Width(popup), lipgloss.Height(popup)
	return max((w-pw)/2, 0), max((h-ph)/2, 0)
}

// Inside reports whether column x, row y, counted from popup's corner, is
// on the popup.
func Inside(popup string, x, y int) bool {
	return x >= 0 && y >= 0 && x < lipgloss.Width(popup) && y < lipgloss.Height(popup)
}

// StyleInput gives a text input colors on the background it sits on, with
// a cursor that doesn't blink.
func StyleInput(in *textinput.Model, fg, placeholder, bg lipgloss.TerminalColor) {
	in.TextStyle = On(fg, bg)
	in.PromptStyle = On(fg, bg)
	in.PlaceholderStyle = On(placeholder, bg)
	in.Cursor.Style = On(fg, bg)
	in.Cursor.TextStyle = On(fg, bg)
	in.Cursor.SetMode(cursor.CursorStatic)
}

// ---- chips, pills and gauges ----

const (
	chipTint = 0.16
	pillTint = 0.2
)

// Tint mixes color c into bgHex by up to want, backing off until c stays
// readable (3:1) on the result, so chips and pills work in every theme.
func Tint(bgHex, c string, want float64) string {
	for t := want; t > 0.01; t -= 0.02 {
		if mixed := BlendHex(bgHex, c, t); theme.Contrast(c, mixed) >= 3 {
			return mixed
		}
	}
	return bgHex
}

// TagColor gives a tag the same color everywhere and on every run. Red is
// left out: it means trouble.
func (p Palette) TagColor(tag string) string {
	h := fnv.New32a()
	h.Write([]byte(tag))
	cs := []string{p.T.Tag, p.T.Accent, p.T.Accent2, p.T.OK, p.T.Warn}
	return cs[h.Sum32()%uint32(len(cs))]
}

// Chip is a tag as a soft tinted label on the background bgHex.
func (p Palette) Chip(tag, bgHex string) string {
	c := p.TagColor(tag)
	return On(lipgloss.Color(c), lipgloss.Color(Tint(bgHex, c, chipTint))).Render(" " + tag + " ")
}

// ChipsWidth is how wide Chips draws tags with room to spare.
func ChipsWidth(tags []string) int {
	n := 0
	for i, t := range tags {
		n += ansi.StringWidth(t) + 2
		if i > 0 {
			n++
		}
	}
	return n
}

// Chips draws tags as chips in at most w cells, ending in "+N" when some do
// not fit. Room for the "+N" is kept from the start, so a column of chips
// lines up.
func (p Palette) Chips(tags []string, w int, bgHex string) string {
	bg := p.Color(bgHex)
	out, used := "", 0
	for i, t := range tags {
		cw := ansi.StringWidth(t) + 2
		gap := 0
		if i > 0 {
			gap = 1
		}
		room := w
		if len(tags)-i-1 > 0 {
			room = w - 3 // keep space for "+N"
		}
		if used+gap+cw > room {
			more := fmt.Sprintf("+%d", len(tags)-i)
			if used > 0 {
				more = " " + more
			}
			return out + On(p.Subtle, bg).Render(Cut(more, w-used))
		}
		if gap > 0 {
			out += Spaces(1, bg)
		}
		out += p.Chip(t, bgHex)
		used += gap + cw
	}
	return out
}

// ChipsGreedy draws as many chips as fit in w cells, then "+N": for a
// single line of chips, as in a detail pane.
func (p Palette) ChipsGreedy(tags []string, w int, bgHex string) string {
	bg := p.Color(bgHex)
	out, used := "", 0
	for i, t := range tags {
		cw := ansi.StringWidth(t) + 2
		if i > 0 {
			if used+1+cw > w {
				return out + On(p.Subtle, bg).Render(Cut(fmt.Sprintf(" +%d", len(tags)-i), w-used))
			}
			out += Spaces(1, bg)
			used++
		}
		out += p.Chip(t, bgHex)
		used += cw
	}
	return out
}

// Pill is a short value on a faint tint of its color.
func (p Palette) Pill(text, color, bgHex string, bold bool) string {
	st := On(lipgloss.Color(color), lipgloss.Color(Tint(bgHex, color, pillTint)))
	if bold {
		st = st.Bold(true)
	}
	return st.Render(" " + text + " ")
}

// Gauge is a thin bar w cells wide: a heavy line in fillHex for the done
// part, a faint one for the rest, on bgHex.
func (p Palette) Gauge(w int, frac float64, fillHex, bgHex string) string {
	frac = max(0, min(frac, 1))
	done := int(frac*float64(w) + 0.5)
	bg := p.Color(bgHex)
	track := Blend(p.T.Border, bgHex, 0.35)
	return On(lipgloss.Color(fillHex), bg).Render(strings.Repeat("━", done)) + On(track, bg).Render(strings.Repeat("━", w-done))
}
