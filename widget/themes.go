package widget

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/samuelstranges/tuikit/mouse"
	"github.com/samuelstranges/tuikit/paint"
	"github.com/samuelstranges/tuikit/theme"
)

// Themes picks a theme, previewing each as the cursor lands on it.
type Themes struct {
	cursor int
	before string
}

// NewThemes opens the picker on the current theme.
func NewThemes(current string) *Themes {
	return &Themes{cursor: theme.Index(current), before: current}
}

// ThemeEvent is what a key did in the theme picker.
type ThemeEvent int

const (
	ThemeNothing ThemeEvent = iota
	ThemePreview            // show Current() as a preview
	ThemeChosen             // keep Current(): save it, and close
	ThemeCancel             // put Before() back, and close
)

// Current is the theme under the cursor.
func (t *Themes) Current() theme.Theme { return theme.All[t.cursor] }

// Before is the theme the picker opened on.
func (t *Themes) Before() theme.Theme { return theme.Get(t.before) }

// Key handles a keypress.
func (t *Themes) Key(msg tea.KeyMsg) ThemeEvent {
	last := len(theme.All) - 1
	switch msg.String() {
	case "j", "down", "ctrl+n":
		t.cursor = min(t.cursor+1, last)
	case "k", "up", "ctrl+p":
		t.cursor = max(t.cursor-1, 0)
	case "g", "home":
		t.cursor = 0
	case "G", "end":
		t.cursor = last
	case "enter":
		return ThemeChosen
	case "esc", "q", "ctrl+c":
		return ThemeCancel
	default:
		return ThemeNothing
	}
	return ThemePreview
}

// Mouse handles a mouse event at column x, row y of the picker (0, 0 is
// its corner): the wheel moves, a click previews a theme, and a click on
// the one already shown keeps it.
func (t *Themes) Mouse(ev mouse.Event, x, y int) ThemeEvent {
	switch ev {
	case mouse.WheelDown:
		return t.Key(tea.KeyMsg{Type: tea.KeyDown})
	case mouse.WheelUp:
		return t.Key(tea.KeyMsg{Type: tea.KeyUp})
	case mouse.Click, mouse.DoubleClick:
		i := y - 1
		if i < 0 || i >= len(theme.All) || x < 1 || x > themesWidth {
			return ThemeNothing
		}
		if i == t.cursor {
			return ThemeChosen
		}
		t.cursor = i
		return ThemePreview
	}
	return ThemeNothing
}

const themesWidth = 36

// View draws the list, each theme with a row of its colors.
func (t *Themes) View(p paint.Palette) string {
	w := themesWidth
	var lines []string
	for i, th := range theme.All {
		bg := p.Overlay
		bar := spaces(1, bg)
		if i == t.cursor {
			bg = p.Selection
			bar = on(p.Accent, bg).Render("▌")
		}
		swatches := ""
		for _, c := range []string{th.Bg, th.Accent, th.Accent2, th.OK, th.Warn, th.Error, th.Tag} {
			swatches += lipgloss.NewStyle().Foreground(lipgloss.Color(c)).Background(bg).Render("●")
		}
		lines = append(lines, fit(bar+spaces(1, bg)+fit(on(p.Fg, bg).Render(th.Name), 20, bg)+swatches, w, bg))
	}
	lines = append(lines, "", spaces(1, p.Overlay)+on(p.Subtle, p.Overlay).Render("j/k move · enter apply · esc cancel"))
	return paint.Box(lines, w, len(lines), "Themes", p.Accent, p.Overlay, p.Accent)
}
