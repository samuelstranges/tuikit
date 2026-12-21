// Package prompt is a one-line input with history and tab completion, for
// prompt lines, change popups and fields edited in place. Bubbles' textinput
// gives the emacs keys: ctrl+a/e, ctrl+w, ctrl+u, ctrl+k, alt+b/f, alt+d.
package prompt

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/bubbles/cursor"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

// Line is the input. Embed it in an app's prompt to add what the prompt is
// for.
type Line struct {
	Input textinput.Model
	// Words lists completions for the word before the cursor; nil turns
	// completion off.
	Words func(prefix string) []string
	// Separators end a word for completion; " " when empty.
	Separators string

	matches []string
	match   int

	history []string
	hpos    int
	draft   string
}

// New is a focused line holding value, with the cursor at the end. hist is
// its history, oldest first.
func New(value string, hist []string) Line {
	in := textinput.New()
	in.Cursor.SetMode(cursor.CursorStatic)
	in.Prompt = ""
	in.SetValue(value)
	in.CursorEnd()
	in.Focus()
	return Line{Input: in, history: hist, hpos: len(hist)}
}

// Value is the text typed.
func (l *Line) Value() string { return l.Input.Value() }

// Update handles the keys the line owns: history (↑ ↓, ctrl+p ctrl+n),
// completion (tab, shift+tab) and editing.
func (l *Line) Update(msg tea.KeyMsg) tea.Cmd {
	switch msg.String() {
	case "up", "ctrl+p":
		if l.hpos > 0 {
			if l.hpos == len(l.history) {
				l.draft = l.Input.Value()
			}
			l.hpos--
			l.Input.SetValue(l.history[l.hpos])
			l.Input.CursorEnd()
		}
		return nil
	case "down", "ctrl+n":
		if l.hpos < len(l.history) {
			l.hpos++
			if l.hpos == len(l.history) {
				l.Input.SetValue(l.draft)
			} else {
				l.Input.SetValue(l.history[l.hpos])
			}
			l.Input.CursorEnd()
		}
		return nil
	case "tab", "shift+tab":
		l.complete(msg.String() == "tab")
		return nil
	}
	l.matches = nil
	var cmd tea.Cmd
	l.Input, cmd = l.Input.Update(msg)
	return cmd
}

// complete replaces the word before the cursor with the next candidate.
func (l *Line) complete(forward bool) {
	if l.Words == nil {
		return
	}
	seps := l.Separators
	if seps == "" {
		seps = " "
	}
	v := l.Input.Value()
	start := strings.LastIndexAny(v, seps) + 1
	if l.matches == nil {
		l.matches = l.Words(v[start:])
		l.match = -1
	}
	if len(l.matches) == 0 {
		return
	}
	if forward {
		l.match = (l.match + 1) % len(l.matches)
	} else {
		l.match = (l.match - 1 + len(l.matches)) % len(l.matches)
	}
	l.Input.SetValue(v[:start] + l.matches[l.match])
	l.Input.CursorEnd()
}

// History keeps past entries per prompt group ("search", "tag"), saved as
// JSON between runs.
type History map[string][]string

// HistoryPath is where an app keeps its history:
// $XDG_STATE_HOME/<app>/history.json or ~/.local/state/<app>/history.json.
func HistoryPath(app string) string {
	dir := os.Getenv("XDG_STATE_HOME")
	if dir == "" {
		home, _ := os.UserHomeDir()
		dir = filepath.Join(home, ".local", "state")
	}
	return filepath.Join(dir, app, "history.json")
}

// LoadHistory reads the history at path; a missing or broken file is empty.
func LoadHistory(path string) History {
	h := History{}
	if data, err := os.ReadFile(path); err == nil {
		_ = json.Unmarshal(data, &h)
	}
	return h
}

// Add records an entry, dropping an older copy and keeping the last 200.
func (h History) Add(key, entry string) {
	entry = strings.TrimSpace(entry)
	if key == "" || entry == "" {
		return
	}
	list := h[key]
	out := list[:0:0]
	for _, e := range list {
		if e != entry {
			out = append(out, e)
		}
	}
	out = append(out, entry)
	if len(out) > 200 {
		out = out[len(out)-200:]
	}
	h[key] = out
}

// Save writes the history to path; an empty path keeps it in memory only.
func (h History) Save(path string) {
	if path == "" {
		return
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return
	}
	data, _ := json.Marshal(h)
	_ = os.WriteFile(path, data, 0o644)
}
