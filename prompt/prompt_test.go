package prompt

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func key(k string) tea.KeyMsg {
	switch k {
	case "up":
		return tea.KeyMsg{Type: tea.KeyUp}
	case "down":
		return tea.KeyMsg{Type: tea.KeyDown}
	case "tab":
		return tea.KeyMsg{Type: tea.KeyTab}
	case "shift+tab":
		return tea.KeyMsg{Type: tea.KeyShiftTab}
	case "ctrl+w":
		return tea.KeyMsg{Type: tea.KeyCtrlW}
	}
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)}
}

func TestHistoryKeepsTheDraft(t *testing.T) {
	l := New("dra", []string{"one", "two"})
	l.Update(key("ft"))
	l.Update(key("up"))
	if l.Value() != "two" {
		t.Errorf("up = %q", l.Value())
	}
	l.Update(key("up"))
	l.Update(key("up"))
	if l.Value() != "one" {
		t.Errorf("up at the top = %q", l.Value())
	}
	l.Update(key("down"))
	l.Update(key("down"))
	if l.Value() != "draft" {
		t.Errorf("back to the draft = %q", l.Value())
	}
}

func TestCompletionCycles(t *testing.T) {
	l := New("read +ho", nil)
	l.Words = func(w string) []string {
		var out []string
		for _, t := range []string{"+home", "+homelab", "+work"} {
			if strings.HasPrefix(t, w) {
				out = append(out, t)
			}
		}
		return out
	}
	l.Update(key("tab"))
	if l.Value() != "read +home" {
		t.Errorf("tab = %q", l.Value())
	}
	l.Update(key("tab"))
	if l.Value() != "read +homelab" {
		t.Errorf("tab again = %q", l.Value())
	}
	l.Update(key("shift+tab"))
	if l.Value() != "read +home" {
		t.Errorf("shift+tab = %q", l.Value())
	}
	// Typing starts a fresh completion.
	l.Update(key("ctrl+w"))
	l.Update(key("+w"))
	l.Update(key("tab"))
	if l.Value() != "read +work" {
		t.Errorf("fresh completion = %q", l.Value())
	}
}

func TestSeparators(t *testing.T) {
	l := New("a,b", nil)
	l.Separators = " ,"
	l.Words = func(w string) []string { return []string{w + "ook"} }
	l.Update(key("tab"))
	if l.Value() != "a,book" {
		t.Errorf("value = %q", l.Value())
	}
}

func TestHistoryFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "s", "history.json")
	h := LoadHistory(path)
	for _, e := range []string{"a", "b", "a", "  ", "c"} {
		h.Add("search", e)
	}
	h.Save(path)
	if got := LoadHistory(path)["search"]; !slices.Equal(got, []string{"b", "a", "c"}) {
		t.Errorf("history = %v", got)
	}
	for i := 0; i < 250; i++ {
		h.Add("x", strings.Repeat("y", i+1))
	}
	if len(h["x"]) != 200 {
		t.Errorf("kept %d", len(h["x"]))
	}
	t.Setenv("XDG_STATE_HOME", "/state")
	if got := HistoryPath("twig"); got != "/state/twig/history.json" {
		t.Errorf("HistoryPath = %s", got)
	}
}
