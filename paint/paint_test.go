package paint

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"

	"github.com/samuelstranges/tuikit/theme"
)

func init() { lipgloss.SetColorProfile(termenv.TrueColor) }

func TestFitPadsAndCuts(t *testing.T) {
	bg := lipgloss.Color("#000000")
	if got := ansi.Strip(Fit("ab", 5, bg)); got != "ab   " {
		t.Errorf("pad = %q", got)
	}
	if got := ansi.Strip(Fit("abcdef", 4, bg)); got != "abc…" {
		t.Errorf("cut = %q", got)
	}
	if Fit("x", 0, bg) != "" || Cut("abc", 0) != "" || Cut("abc", 5) != "abc" {
		t.Error("edge cases")
	}
}

func TestBoxIsExactlyItsSize(t *testing.T) {
	p := New(theme.All[0], false)
	b := FootedBox([]string{"one", strings.Repeat("x", 50)}, 20, 3, "Title", "foot", p.Accent, p.Overlay, p.Accent, p.Muted)
	lines := strings.Split(ansi.Strip(b), "\n")
	if len(lines) != 5 {
		t.Fatalf("%d lines", len(lines))
	}
	for _, l := range lines {
		if ansi.StringWidth(l) != 22 {
			t.Errorf("line %q is %d wide", l, ansi.StringWidth(l))
		}
	}
	if !strings.HasPrefix(lines[0], "╭─ Title ") || !strings.HasSuffix(lines[4], " foot ─╯") {
		t.Errorf("borders: %q / %q", lines[0], lines[4])
	}
}

func TestPlace(t *testing.T) {
	got := ansi.Strip(Place("aaaaa\nbbbbb\nccccc", "XY", 2, 1))
	if got != "aaaaa\nbbXYb\nccccc" {
		t.Errorf("Place = %q", got)
	}
	if got := ansi.Strip(Center("....\n....\n....", "#", 4, 3)); got != "....\n.#..\n...." {
		t.Errorf("Center = %q", got)
	}
}

func TestChips(t *testing.T) {
	p := New(theme.All[0], false)
	tags := []string{"one", "two", "three"}
	if got := ansi.Strip(p.Chips(tags, 30, p.T.Bg)); got != " one   two   three " {
		t.Errorf("all fit = %q", got)
	}
	if got := ansi.Strip(p.Chips(tags, 12, p.T.Bg)); got != " one  +2" {
		t.Errorf("Chips keeps room for +N: %q", got)
	}
	if got := ansi.Strip(p.ChipsGreedy(tags, 14, p.T.Bg)); got != " one   two  +1" {
		t.Errorf("ChipsGreedy = %q", got)
	}
	if ChipsWidth(tags) != 19 {
		t.Errorf("ChipsWidth = %d", ChipsWidth(tags))
	}
}

// Tag chips and pills put colored text on a tint of itself: it must stay
// readable in every theme, on the plain, cursor and raised backgrounds, and
// keep its tint wherever a faint one would do.
func TestChipsAndPillsAreReadable(t *testing.T) {
	for _, th := range theme.All {
		colors := []string{th.Tag, th.Accent, th.Accent2, th.OK, th.Warn, th.Error}
		for _, c := range colors {
			for name, bg := range map[string]string{"bg": th.Bg, "selection": th.Selection, "surface": th.Surface} {
				for _, want := range []float64{chipTint, pillTint} {
					tinted := Tint(bg, c, want)
					if r := theme.Contrast(c, tinted); r < 3 {
						t.Errorf("%s: %s on its tint over %s is %.2f:1", th.ID, c, name, r)
					}
					if tinted == bg && theme.Contrast(c, BlendHex(bg, c, 0.06)) >= 3 {
						t.Errorf("%s: %s over %s lost its tint needlessly", th.ID, c, name)
					}
				}
			}
		}
	}
}

func TestTagColorsAreStable(t *testing.T) {
	p := New(theme.All[0], false)
	if p.TagColor("homelab") != p.TagColor("homelab") {
		t.Fatal("same tag, different colors")
	}
	seen := map[string]bool{}
	for _, tag := range []string{"homelab", "next", "buy", "read", "band", "family", "faith"} {
		seen[p.TagColor(tag)] = true
	}
	if len(seen) < 3 {
		t.Errorf("7 tags share only %d colors", len(seen))
	}
}

func TestGaugeAndTransparency(t *testing.T) {
	p := New(theme.All[0], true)
	if _, ok := p.Bg.(lipgloss.NoColor); !ok {
		t.Error("transparent Bg should be no color")
	}
	if _, ok := p.Color(p.T.Bg).(lipgloss.NoColor); !ok {
		t.Error("Color(bg) should be no color when transparent")
	}
	if got := ansi.Strip(p.Gauge(10, 0.3, p.T.Accent, p.T.Bg)); got != strings.Repeat("━", 10) {
		t.Errorf("gauge = %q", got)
	}
	if got := ansi.Strip(p.Gauge(4, 2, p.T.Accent, p.T.Bg)); got != "━━━━" {
		t.Errorf("an overfull gauge stays its width: %q", got)
	}
}
