# tuikit

Pieces for vim-like terminal apps in Go: keys with counts, sequences and
which-key, themes, popups, a prompt line with history, and a test harness
that checks every frame. Built on Bubble Tea and lipgloss, and pulled out of
two apps that share them: twig, a Taskwarrior UI, and shelf, a reading list.

```sh
go get github.com/samuelstranges/tuikit@latest
```

It is the layer under an app, not a framework: an app keeps its own model,
views, columns and data, and calls these.

```
╭─ s  schedule ───────────────────────────────────────────────────────────╮
│ 1 → 1pm today     5 → 5pm today     f → friday        m → monday        │
│ t → end of day    x → clear         ␣ → pick a date…                    │
╰─────────────────────────────────────────────────────────────────────────╯
```

## Packages

| Package | What it does |
|---|---|
| `keys` | turns keys into actions: a count, then a key or sequence (`5j`, `gg`, `r4`). Bindings can belong to some views only (`"want,read"`). Half-typed sequences list what can follow, for which-key; space opens a leader menu, and backspace from it shows the base layer. `Remap` applies a config's `[keys]` |
| `theme` | ten themes (Tokyo Night, Catppuccin, Rosé Pine, Gruvbox, Kanagawa, Nord, Everforest…) as semantic tokens, with a WCAG contrast test |
| `paint` | a theme as lipgloss colors, and drawing that always fills its cells: `Fit`, `Cut`, `Spaces`, rounded `Box` / `FootedBox`, `Place` and `Center` for popups, tag `Chips`, `Pill`s and `Gauge`s, transparency |
| `widget` | `WhichKey`, `Help` (grouped and filterable), `Confirm` (yes/no, or a choice) and the `Themes` picker with live preview. Each handles its keys, and clicks or the wheel, and says what happened |
| `mouse` | clicks, double clicks and wheel steps from Bubble Tea's mouse messages, and `Zones`: rectangles an app records while drawing, to find what the pointer is on |
| `prompt` | a line input with emacs keys, history (↑ ↓) saved per group, and tab completion |
| `tuitest` | runs a model synchronously in tests, presses keys, types, clicks and scrolls, and checks screens: `CheckFrame` (exactly w×h cells) and `Golden` files |

## Using it

`example/` is the smallest app built this way: a list with counts, `gg`/`G`,
`3x` with a confirm, the leader menu, help and live themes. `make example`
runs it; copy it to start a new TUI. In short:

```go
var keymap = []keys.Binding{
	keys.B("j", "down", "down", "Move", ""),
	keys.B("g g", "top", "first row", "Move", ""),
	keys.B("space t", "themes", "themes", "App", ""),
}
var prefixes = map[string]string{"g": "go", "space": "leader"}

parser := keys.New(keymap, prefixes)
r := parser.Feed(msg.String()) // r.Action, r.Count once a command is complete

// In View, while a sequence is half typed:
if wk := widget.WhichKey(pal, parser, width, height, nil); wk != "" {
	screen = paint.Place(screen, wk, x, y)
}
```

Apps embed `prompt.Line` in their own prompt type, keep their glyphs next to
a `paint.Palette`, and alias the helpers they use on every line
(`on = paint.On`, `fit = paint.Fit`).

### The mouse

Turn it on with `tea.WithMouseCellMotion()`. A frame is text, so record
what answers to clicks as you draw it, and look the pointer up later:

```go
// In View:
m.zones.Reset()
m.zones.Add("row", i, 0, y, width, 1)

// In Update, on a tea.MouseMsg:
switch ev := m.clicks.Read(msg); ev { // a mouse.Reader
case mouse.WheelDown:
	m.move(1)
case mouse.Click, mouse.DoubleClick:
	if z, ok := m.zones.At(msg.X, msg.Y); ok && z.ID == "row" {
		m.cursor = z.N
	}
}
```

Popups take positions from their own corner. Draw them through one function
that returns the popup and where it goes (`paint.Centered`), so a click can
be turned into a cell of it, and checked with `paint.Inside`. Then
`Confirm.Click`, `Themes.Mouse` and `Help.Mouse` handle it, and
`widget.WhichKeyAt` gives the key of a clicked hint to feed to the parser.
`example/` does all of this.

Remove a popup before running what it returns: `Confirm.Key` gives back
`run`, which may open the next popup.

## Testing an app

```go
h := tuitest.New(t, model, 120, 30, dropTimers) // dropTimers skips animation ticks
h.Keys("g", "d", "r", "4")
h.Type("some text")
h.ClickOn("Item 4")             // or h.Click(x, y), h.Scroll(x, y, 3)
tuitest.CheckFrame(t, "read view", h.Model.View(), 120, 30)
tuitest.Golden(t, "read", h.Screen(), "make golden")
```

`Golden` rewrites `testdata/<name>.golden` under `-update`. The test package
defines that flag (`flag.Bool("update", …)`) unless something it imports
does, as teatest does.

## Versions

It is v0: the API may still change between minor versions while the apps
using it settle it.

To work on tuikit and an app together, list both in a `go.work` above them,
so the app builds against the local checkout without touching its `go.mod`:

```sh
go work init ./tuikit ./myapp
```

## Development

```sh
make test      # go vet, then every test with -race
```

## License

MIT. The theme palettes are their projects' own: Tokyo Night, Catppuccin,
Rosé Pine, Gruvbox, Kanagawa, Nord and Everforest.
