# tuikit

The pieces [twig](../twig) and [shelf](../bookshelf) share: vim-style keys
with counts, sequences and which-key, the themes, the popups, a prompt line
with history, and a test harness that checks every frame. Built on Bubble
Tea and lipgloss.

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
| `widget` | `WhichKey`, `Help` (grouped and filterable), `Confirm` (yes/no, or a choice) and the `Themes` picker with live preview. Each handles its keys and says what happened |
| `prompt` | a line input with emacs keys, history (↑ ↓) saved per group, and tab completion |
| `tuitest` | runs a model synchronously in tests, presses keys and types, and checks screens: `CheckFrame` (exactly w×h cells) and `Golden` files |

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

Remove a popup before running what it returns: `Confirm.Key` gives back
`run`, which may open the next popup.

## Testing an app

```go
h := tuitest.New(t, model, 120, 30, dropTimers) // dropTimers skips animation ticks
h.Keys("g", "d", "r", "4")
h.Type("some text")
tuitest.CheckFrame(t, "read view", h.Model.View(), 120, 30)
tuitest.Golden(t, "read", h.Screen(), "make golden")
```

`Golden` rewrites `testdata/<name>.golden` under `-update`. The test package
defines that flag (`flag.Bool("update", …)`) unless something it imports
does, as teatest does.

## Linking

The apps point at a local checkout in their `go.mod`:

```
require github.com/samuelstranges/tuikit v0.0.0
replace github.com/samuelstranges/tuikit => ../tuikit
```

Once it is pushed, tag versions and drop the `replace`, so a change made for
one app can't break another before it updates.

## Development

```sh
make test      # go vet, then every test with -race
```
