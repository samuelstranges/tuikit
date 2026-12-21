// Package theme holds the built-in color themes. Each is a small set of
// semantic tokens; the UI derives every style from them.
package theme

import (
	"math"
	"strconv"
	"strings"
)

// Theme is one palette, all hex colors.
type Theme struct {
	ID   string
	Name string
	Dark bool

	Bg        string // app background
	Surface   string // bars and the inactive pane
	Overlay   string // popups
	Border    string
	Selection string // cursor row
	Fg        string
	Muted     string // secondary text
	Subtle    string // hints, empty values
	Accent    string // focus, headers, the cursor bar
	Accent2   string // second accent: counts, flashes
	OK        string
	Warn      string
	Error     string
	Tag       string
}

// All lists the built-in themes; the first is the default.
var All = []Theme{
	{
		ID: "tokyo-night", Name: "Tokyo Night", Dark: true,
		Bg: "#1a1b26", Surface: "#1f2335", Overlay: "#24283b", Border: "#3b4261", Selection: "#283457",
		Fg: "#c0caf5", Muted: "#a9b1d6", Subtle: "#7a83ad",
		Accent: "#7aa2f7", Accent2: "#bb9af7", OK: "#9ece6a", Warn: "#e0af68", Error: "#f7768e", Tag: "#7dcfff",
	},
	{
		ID: "tokyo-night-day", Name: "Tokyo Night Day",
		Bg: "#e1e2e7", Surface: "#d9dae0", Overlay: "#e9e9ed", Border: "#a8aecb", Selection: "#ced2e5",
		Fg: "#2b4fa3", Muted: "#414e80", Subtle: "#5f6585",
		Accent: "#2e5fc9", Accent2: "#7a3ad6", OK: "#4a6430", Warn: "#7a5a24", Error: "#c41f4f", Tag: "#006180",
	},
	{
		ID: "catppuccin-mocha", Name: "Catppuccin Mocha", Dark: true,
		Bg: "#1e1e2e", Surface: "#181825", Overlay: "#313244", Border: "#45475a", Selection: "#2f3044",
		Fg: "#cdd6f4", Muted: "#bac2de", Subtle: "#9399b2",
		Accent: "#89b4fa", Accent2: "#cba6f7", OK: "#a6e3a1", Warn: "#f9e2af", Error: "#f38ba8", Tag: "#94e2d5",
	},
	{
		ID: "catppuccin-latte", Name: "Catppuccin Latte",
		Bg: "#eff1f5", Surface: "#e6e9ef", Overlay: "#f5f6f9", Border: "#bcc0cc", Selection: "#dce0e8",
		Fg: "#4c4f69", Muted: "#5c5f77", Subtle: "#6c6f85",
		Accent: "#1e5fe0", Accent2: "#7a2fdb", OK: "#2f7a1f", Warn: "#9a5f0c", Error: "#c20e35", Tag: "#11706f",
	},
	{
		ID: "rose-pine", Name: "Rosé Pine", Dark: true,
		Bg: "#191724", Surface: "#1f1d2e", Overlay: "#26233a", Border: "#403d52", Selection: "#2a2840",
		Fg: "#e0def4", Muted: "#c4c1dc", Subtle: "#908caa",
		Accent: "#c4a7e7", Accent2: "#ebbcba", OK: "#9ccfd8", Warn: "#f6c177", Error: "#eb6f92", Tag: "#9ccfd8",
	},
	{
		ID: "rose-pine-dawn", Name: "Rosé Pine Dawn",
		Bg: "#faf4ed", Surface: "#f2e9e1", Overlay: "#fffaf3", Border: "#dfdad9", Selection: "#ece2d8",
		Fg: "#575279", Muted: "#625e80", Subtle: "#6f6b8a",
		Accent: "#7a6496", Accent2: "#b0605c", OK: "#286983", Warn: "#a7671a", Error: "#a5536b", Tag: "#3f7a84",
	},
	{
		ID: "gruvbox-dark", Name: "Gruvbox Dark", Dark: true,
		Bg: "#282828", Surface: "#32302f", Overlay: "#3c3836", Border: "#504945", Selection: "#3c3836",
		Fg: "#ebdbb2", Muted: "#d5c4a1", Subtle: "#a89984",
		Accent: "#83a598", Accent2: "#d3869b", OK: "#b8bb26", Warn: "#fabd2f", Error: "#fb4934", Tag: "#8ec07c",
	},
	{
		ID: "kanagawa", Name: "Kanagawa", Dark: true,
		Bg: "#1f1f28", Surface: "#2a2a37", Overlay: "#363646", Border: "#54546d", Selection: "#2b3045",
		Fg: "#dcd7ba", Muted: "#c8c093", Subtle: "#9a9888",
		Accent: "#7e9cd8", Accent2: "#957fb8", OK: "#98bb6c", Warn: "#e6c384", Error: "#ff5d62", Tag: "#7fb4ca",
	},
	{
		ID: "nord", Name: "Nord", Dark: true,
		Bg: "#2e3440", Surface: "#3b4252", Overlay: "#434c5e", Border: "#4c566a", Selection: "#3b4252",
		Fg: "#eceff4", Muted: "#d8dee9", Subtle: "#a3abbd",
		Accent: "#88c0d0", Accent2: "#b48ead", OK: "#a3be8c", Warn: "#ebcb8b", Error: "#e8949b", Tag: "#8fbcbb",
	},
	{
		ID: "everforest", Name: "Everforest", Dark: true,
		Bg: "#2d353b", Surface: "#343f44", Overlay: "#3d484d", Border: "#475258", Selection: "#3d484d",
		Fg: "#d3c6aa", Muted: "#c4bda5", Subtle: "#9da9a0",
		Accent: "#7fbbb3", Accent2: "#d699b6", OK: "#a7c080", Warn: "#dbbc7f", Error: "#e67e80", Tag: "#83c092",
	},
}

// Get finds a theme by ID, falling back to the default.
func Get(id string) Theme {
	for _, t := range All {
		if t.ID == id {
			return t
		}
	}
	return All[0]
}

// Index is the position of a theme in All, or 0.
func Index(id string) int {
	for i, t := range All {
		if t.ID == id {
			return i
		}
	}
	return 0
}

// Pair is a text color on a background that must stay readable.
type Pair struct {
	Name     string
	Fg, Bg   string
	Required float64
}

// Pairs lists every text/background combination the UI draws, with the
// WCAG contrast it needs: 4.5 for body text, 3 for colored labels.
func (t Theme) Pairs() []Pair {
	var ps []Pair
	for _, bg := range []struct{ name, c string }{{"bg", t.Bg}, {"surface", t.Surface}, {"selection", t.Selection}, {"overlay", t.Overlay}} {
		ps = append(ps,
			Pair{"fg/" + bg.name, t.Fg, bg.c, 4.5},
			Pair{"muted/" + bg.name, t.Muted, bg.c, 4.5},
			Pair{"subtle/" + bg.name, t.Subtle, bg.c, 3},
			Pair{"accent/" + bg.name, t.Accent, bg.c, 3},
			Pair{"accent2/" + bg.name, t.Accent2, bg.c, 3},
			Pair{"ok/" + bg.name, t.OK, bg.c, 3},
			Pair{"warn/" + bg.name, t.Warn, bg.c, 3},
			Pair{"error/" + bg.name, t.Error, bg.c, 3},
			Pair{"tag/" + bg.name, t.Tag, bg.c, 3},
		)
	}
	// Text on the accent badge (mode, active tab).
	ps = append(ps, Pair{"bg/accent", t.Bg, t.Accent, 4.5})
	return ps
}

// Contrast is the WCAG contrast ratio of two hex colors.
func Contrast(a, b string) float64 {
	la, lb := luminance(a), luminance(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

func luminance(hex string) float64 {
	hex = strings.TrimPrefix(hex, "#")
	v, err := strconv.ParseUint(hex, 16, 32)
	if err != nil || len(hex) != 6 {
		return 0
	}
	ch := func(c uint64) float64 {
		s := float64(c) / 255
		if s <= 0.03928 {
			return s / 12.92
		}
		return math.Pow((s+0.055)/1.055, 2.4)
	}
	return 0.2126*ch(v>>16&0xff) + 0.7152*ch(v>>8&0xff) + 0.0722*ch(v&0xff)
}
