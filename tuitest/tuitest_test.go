package tuitest

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

var _ = flag.Bool("update", false, "rewrite golden files")

// counter is a model that counts keys and asks for a follow-up message
// through a command, and for a timer the harness should drop.
type counter struct {
	keys, followUps int
	w, h            int
}

type followUp struct{}
type timer struct{}

func (c counter) Init() tea.Cmd { return nil }

func (c counter) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		c.w, c.h = msg.Width, msg.Height
	case tea.KeyMsg:
		c.keys++
		if msg.String() == "f" {
			return c, tea.Batch(func() tea.Msg { return followUp{} }, func() tea.Msg { return timer{} })
		}
	case followUp:
		c.followUps++
	case timer:
		panic("timers should be dropped")
	}
	return c, nil
}

func (c counter) View() string {
	line := strings.Repeat(".", c.w)
	return strings.TrimSuffix(strings.Repeat(line+"\n", c.h), "\n")
}

func TestHarnessRunsCommands(t *testing.T) {
	h := New(t, counter{}, 10, 3, func(m tea.Msg) bool { _, ok := m.(timer); return ok })
	h.Keys("j", "f", "esc")
	h.Type("ab")
	c := h.Model.(counter)
	if c.keys != 5 || c.followUps != 1 {
		t.Errorf("keys %d follow-ups %d", c.keys, c.followUps)
	}
	CheckFrame(t, "counter", h.Screen(), 10, 3)
}

func TestKeyNames(t *testing.T) {
	for name, want := range map[string]string{"esc": "esc", "ctrl+d": "ctrl+d", "space": " ", "shift+tab": "shift+tab", "G": "G"} {
		if got := Key(name).String(); got != want {
			t.Errorf("Key(%q) = %q", name, got)
		}
	}
}

func TestCheckFrameCatchesRaggedScreens(t *testing.T) {
	ft := &fakeT{TB: t}
	CheckFrame(ft, "ragged", "abc\nab", 3, 2)
	CheckFrame(ft, "short", "abc", 3, 2)
	if ft.errors != 2 {
		t.Errorf("errors = %d", ft.errors)
	}
}

func TestGolden(t *testing.T) {
	dir := t.TempDir()
	wd, _ := os.Getwd()
	os.Chdir(dir)
	defer os.Chdir(wd)
	flag.Set("update", "true")
	Golden(t, "screen", "hello\n", "make golden")
	flag.Set("update", "false")
	if data, _ := os.ReadFile(filepath.Join(dir, "testdata", "screen.golden")); string(data) != "hello\n" {
		t.Errorf("written = %q", data)
	}
	Golden(t, "screen", "hello\n", "make golden")
	ft := &fakeT{TB: t}
	Golden(ft, "screen", "changed\n", "make golden")
	if ft.errors != 1 {
		t.Error("a different screen should fail")
	}
}

type fakeT struct {
	testing.TB
	errors int
}

func (f *fakeT) Errorf(string, ...any) { f.errors++ }
func (f *fakeT) Fatalf(string, ...any) { f.errors++ }
func (f *fakeT) Helper()               {}

// clicks records mouse messages over a fixed screen.
type clicks struct{ got []tea.MouseMsg }

func (c *clicks) Init() tea.Cmd { return nil }
func (c *clicks) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if m, ok := msg.(tea.MouseMsg); ok {
		c.got = append(c.got, m)
	}
	return c, nil
}
func (c *clicks) View() string { return "one\nthe ★ two" }

func TestMouse(t *testing.T) {
	c := &clicks{}
	h := New(t, c, 9, 2, nil)
	h.ClickOn("two")
	if len(c.got) != 2 || c.got[0].X != 6 || c.got[0].Y != 1 || c.got[0].Action != tea.MouseActionPress || c.got[1].Action != tea.MouseActionRelease {
		t.Errorf("click = %+v", c.got)
	}
	c.got = nil
	h.Scroll(1, 0, -2)
	if len(c.got) != 2 || c.got[1].Button != tea.MouseButtonWheelUp {
		t.Errorf("scroll = %+v", c.got)
	}
}
