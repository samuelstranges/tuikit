package main

import (
	"flag"
	"fmt"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/samuelstranges/tuikit/paint"
	"github.com/samuelstranges/tuikit/theme"
	"github.com/samuelstranges/tuikit/tuitest"
)

var _ = flag.Bool("update", false, "rewrite golden files")

func init() { lipgloss.SetColorProfile(termenv.TrueColor) }

func TestDeleteWithACount(t *testing.T) {
	h := tuitest.New(t, newModel(), 60, 20, nil)
	h.Keys("3", "j", "2", "x")
	if !strings.Contains(h.Screen(), "Delete 2?") {
		t.Fatalf("no confirm:\n%s", h.Screen())
	}
	h.Keys("y")
	m := h.Model.(*model)
	if len(m.items) != 10 || m.items[3] != "Item 6" {
		t.Errorf("items = %v", m.items)
	}
}

func TestWhichKeyAndThemes(t *testing.T) {
	h := tuitest.New(t, newModel(), 60, 20, nil)
	h.Keys("space")
	if !strings.Contains(h.Screen(), "leader") {
		t.Errorf("no leader popup:\n%s", h.Screen())
	}
	h.Keys("t", "j")
	if h.Model.(*model).pal.T.ID != theme.All[1].ID {
		t.Error("j should preview the next theme")
	}
	h.Keys("esc")
	if h.Model.(*model).pal.T.ID != theme.All[0].ID || h.Model.(*model).themes != nil {
		t.Error("esc should restore the theme and close")
	}
}

// Every popup, in every theme and size, fills the terminal exactly.
func TestFrameFillsTerminal(t *testing.T) {
	for _, th := range theme.All {
		for _, sz := range [][2]int{{40, 12}, {80, 24}, {140, 40}} {
			for name, keys := range map[string][]string{"list": nil, "g": {"g"}, "leader": {"space"}, "help": {"?"}, "themes": {"T"}, "confirm": {"x"}} {
				m := newModel()
				m.pal = paint.New(th, false)
				h := tuitest.New(t, m, sz[0], sz[1], nil)
				h.Keys(keys...)
				tuitest.CheckFrame(t, fmt.Sprintf("%s %dx%d %s", th.ID, sz[0], sz[1], name), h.Model.View(), sz[0], sz[1])
			}
		}
	}
}
