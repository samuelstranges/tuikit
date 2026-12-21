// example is the smallest app built the tuikit way: a list with vim keys,
// counts, which-key, a leader menu, help, a confirm and live themes. Copy it
// to start a new TUI.
package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/samuelstranges/tuikit/keys"
	"github.com/samuelstranges/tuikit/paint"
	"github.com/samuelstranges/tuikit/theme"
	"github.com/samuelstranges/tuikit/widget"
)

var keymap = []keys.Binding{
	keys.B("j", "down", "down", "Move", ""),
	keys.B("down", "down", "down", "Move", ""),
	keys.B("k", "up", "up", "Move", ""),
	keys.B("up", "up", "up", "Move", ""),
	keys.B("g g", "top", "first row", "Move", ""),
	keys.B("G", "bottom", "last row (12G: row 12)", "Move", ""),
	keys.B("x", "delete", "delete (3x: three)", "Items", ""),
	keys.B("T", "themes", "themes", "App", ""),
	keys.B("?", "help", "help", "App", ""),
	keys.B("q", "quit", "quit", "App", ""),
	keys.B("ctrl+c", "quit", "quit", "App", ""),
	keys.B("space t", "themes", "themes", "App", ""),
	keys.B("space ?", "help", "help", "App", ""),
}

var prefixes = map[string]string{"g": "go", "space": "leader"}

type model struct {
	pal           paint.Palette
	parser        *keys.Parser
	items         []string
	cursor        int
	width, height int

	confirm *widget.Confirm
	help    *widget.Help
	themes  *widget.Themes
	message string
}

func newModel() *model {
	m := &model{pal: paint.New(theme.All[0], false), parser: keys.New(keymap, prefixes)}
	for i := 1; i <= 12; i++ {
		m.items = append(m.items, "Item "+strconv.Itoa(i))
	}
	return m
}

func (m *model) Init() tea.Cmd { return nil }

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tea.KeyMsg:
		return m, m.key(msg)
	}
	return m, nil
}

// key routes a key to the popup on top, or to the parser.
func (m *model) key(msg tea.KeyMsg) tea.Cmd {
	switch {
	case m.confirm != nil:
		closed, run := m.confirm.Key(msg)
		if closed {
			m.confirm = nil
		}
		if run != nil {
			return run()
		}
		return nil
	case m.help != nil:
		closed, cmd := m.help.Key(msg, widget.HelpRows(m.height))
		if closed {
			m.help = nil
		}
		return cmd
	case m.themes != nil:
		switch m.themes.Key(msg) {
		case widget.ThemePreview:
			m.pal = paint.New(m.themes.Current(), false)
		case widget.ThemeChosen:
			m.themes = nil // an app saves the choice to its config here
		case widget.ThemeCancel:
			m.pal = paint.New(m.themes.Before(), false)
			m.themes = nil
		}
		return nil
	}
	r := m.parser.Feed(msg.String())
	n := max(r.Count, 1)
	switch r.Action {
	case "down":
		m.cursor = min(m.cursor+n, len(m.items)-1)
	case "up":
		m.cursor = max(m.cursor-n, 0)
	case "top":
		m.cursor = 0
	case "bottom":
		m.cursor = len(m.items) - 1
		if r.Count > 0 {
			m.cursor = min(r.Count-1, len(m.items)-1)
		}
	case "delete":
		if len(m.items) == 0 {
			return nil
		}
		end := min(m.cursor+n, len(m.items))
		m.confirm = &widget.Confirm{
			Title: fmt.Sprintf("Delete %d?", end-m.cursor),
			Body:  m.items[m.cursor:end],
			Yes: func() tea.Cmd {
				m.items = append(m.items[:m.cursor:m.cursor], m.items[end:]...)
				m.cursor = max(min(m.cursor, len(m.items)-1), 0)
				m.message = "deleted"
				return nil
			},
		}
	case "themes":
		m.themes = widget.NewThemes(m.pal.T.ID)
	case "help":
		m.help = widget.NewHelp(m.parser.Bindings(), []string{"Move", "Items", "App"})
	case "quit":
		return tea.Quit
	}
	return nil
}

func (m *model) View() string {
	if m.width == 0 {
		return ""
	}
	p := m.pal
	var lines []string
	title := p.Chip("example", p.T.Bg) + paint.Spaces(1, p.Bg) + paint.On(p.Muted, p.Bg).Render(strconv.Itoa(len(m.items))+" items")
	lines = append(lines, paint.Fit(paint.Spaces(1, p.Bg)+title, m.width, p.Bg))
	for i := 0; i < m.height-2; i++ {
		if i >= len(m.items) {
			lines = append(lines, paint.Spaces(m.width, p.Bg))
			continue
		}
		bg, bar := p.Bg, paint.Spaces(1, p.Bg)
		if i == m.cursor {
			bg, bar = p.Selection, paint.On(p.Accent, p.Selection).Render("▌")
		}
		lines = append(lines, paint.Fit(bar+paint.Spaces(1, bg)+paint.On(p.Fg, bg).Render(m.items[i]), m.width, bg))
	}
	status := paint.On(p.Bg, p.Accent).Bold(true).Render(" NORMAL ") + paint.Spaces(1, p.Surface) +
		paint.On(p.OK, p.Surface).Render(m.message) + paint.Spaces(1, p.Surface) +
		paint.On(p.Warn, p.Surface).Bold(true).Render(m.parser.Typed())
	lines = append(lines, paint.Fit(status, m.width, p.Surface))
	screen := strings.Join(lines, "\n")

	switch {
	case m.confirm != nil:
		screen = paint.Center(screen, m.confirm.View(p, m.width), m.width, m.height)
	case m.help != nil:
		screen = paint.Center(screen, m.help.View(p, m.width, widget.HelpRows(m.height), "Keys"), m.width, m.height)
	case m.themes != nil:
		screen = paint.Center(screen, m.themes.View(p), m.width, m.height)
	case m.parser.Pending() || m.parser.Base():
		if wk := widget.WhichKey(p, m.parser, m.width, m.height, nil); wk != "" {
			screen = paint.Place(screen, wk, 0, max(m.height-1-strings.Count(wk, "\n")-1, 1))
		}
	}
	return screen
}

func main() {
	if _, err := tea.NewProgram(newModel(), tea.WithAltScreen()).Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
