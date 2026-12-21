package theme

import "testing"

func TestEveryThemeIsReadable(t *testing.T) {
	for _, th := range All {
		for _, p := range th.Pairs() {
			if c := Contrast(p.Fg, p.Bg); c < p.Required {
				t.Errorf("%s: %s is %.2f:1, needs %.1f:1 (%s on %s)", th.ID, p.Name, c, p.Required, p.Fg, p.Bg)
			}
		}
	}
}

func TestIDsAreUnique(t *testing.T) {
	seen := map[string]bool{}
	for _, th := range All {
		if seen[th.ID] {
			t.Errorf("duplicate theme %s", th.ID)
		}
		seen[th.ID] = true
	}
}
