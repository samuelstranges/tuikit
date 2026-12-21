// Package keys turns keypresses into commands the way vim does: an optional
// count, then a key or a sequence of keys ("5j", "gg", "r4"). It also lists
// what can follow a half-typed sequence, for a which-key popup, and opens a
// leader menu on space.
package keys

import (
	"slices"
	"sort"
	"strings"
)

// Binding maps a key sequence to an action.
type Binding struct {
	Keys   []string // e.g. ["g", "g"]; key names as Bubble Tea prints them, with "space" for " "
	Action string
	Desc   string
	Group  string // section in the help screen
	View   string // only active in these views ("reading,want"); empty: everywhere
}

// K is a key sequence: K("g", "g").
func K(keys ...string) []string { return keys }

// B is a binding, for writing keymaps: B("g g", "top", "first row", "Move", "").
// seq is the keys with spaces between them.
func B(seq, action, desc, group, view string) Binding {
	return Binding{Keys: strings.Fields(seq), Action: action, Desc: desc, Group: group, View: view}
}

// Result is what one keypress produced.
type Result struct {
	Action string // set when a command is complete
	Count  int    // 0 when none was typed
	Known  bool   // false when the sequence matched nothing
}

// Parser collects a count and keys until they form a command.
type Parser struct {
	bindings []Binding
	prefixes map[string]string
	view     string // the current view, for view-only bindings
	count    string
	keys     []string
	base     bool // the base layer's hints are open (space, then backspace)
}

// New makes a parser for the bindings. prefixes names the half-typed
// sequences for the which-key popup, keyed by their keys joined with spaces:
// {"g": "go", "space": "leader", "space g": "git"}.
func New(bindings []Binding, prefixes map[string]string) *Parser {
	return &Parser{bindings: bindings, prefixes: prefixes}
}

// SetView tells the parser which view is showing, so bindings for some views
// work and show only there.
func (p *Parser) SetView(view string) { p.view = view }

// Bindings returns the keymap active in the current view.
func (p *Parser) Bindings() []Binding {
	var out []Binding
	for _, b := range p.bindings {
		if p.active(b) {
			out = append(out, b)
		}
	}
	return out
}

func (p *Parser) active(b Binding) bool {
	return b.View == "" || slices.Contains(strings.Split(b.View, ","), p.view)
}

// Name normalises a Bubble Tea key name.
func Name(key string) string {
	if key == " " {
		return "space"
	}
	return key
}

// Feed takes one key. A complete command comes back with Action set; a
// half-typed one returns Known with no Action.
//
// Backspace climbs back out of a sequence, as in which-key: from the leader
// it opens the base layer (the keys with no prefix), whose hints stay until
// the next key. That key then runs as usual; space returns to the leader and
// backspace or esc closes it.
func (p *Parser) Feed(key string) Result {
	key = Name(key)
	if p.base {
		p.base = false
		if key == "esc" || key == "backspace" {
			return Result{Known: true}
		}
	}
	if key == "esc" {
		p.Reset()
		return Result{Known: true, Action: "esc"}
	}
	if key == "backspace" && len(p.keys) > 0 && !p.bound(append(append([]string{}, p.keys...), key)) {
		if len(p.keys) == 1 && p.Leader() {
			p.Reset()
			p.base = true
			return Result{Known: true}
		}
		p.keys = p.keys[:len(p.keys)-1]
		if len(p.keys) == 0 {
			p.Reset()
		}
		return Result{Known: true}
	}
	if len(p.keys) == 0 && len(key) == 1 && key[0] >= '0' && key[0] <= '9' && (key != "0" || p.count != "") {
		p.count += key
		return Result{Known: true}
	}
	p.keys = append(p.keys, key)
	var exact *Binding
	longer := false
	for i := range p.bindings {
		b := &p.bindings[i]
		if !p.active(*b) || !hasPrefix(b.Keys, p.keys) {
			continue
		}
		if len(b.Keys) == len(p.keys) {
			exact = b
		} else {
			longer = true
		}
	}
	switch {
	case exact != nil && !longer:
		r := Result{Action: exact.Action, Count: p.Count(), Known: true}
		p.Reset()
		return r
	case longer:
		return Result{Known: true}
	case len(p.keys) == 2 && p.keys[0] == "space":
		// Not a leader key: it runs as usual, so space then j moves down.
		count := p.count
		p.Reset()
		p.count = count
		return p.Feed(key)
	default:
		p.Reset()
		return Result{}
	}
}

// bound reports whether a sequence is, or starts, a binding.
func (p *Parser) bound(keys []string) bool {
	for _, b := range p.bindings {
		if p.active(b) && hasPrefix(b.Keys, keys) {
			return true
		}
	}
	return false
}

// Base reports whether the base layer's hints are open.
func (p *Parser) Base() bool { return p.base }

// Count is the count typed so far, or 0.
func (p *Parser) Count() int {
	n := 0
	for _, c := range p.count {
		n = n*10 + int(c-'0')
	}
	return n
}

// Pending reports whether keys of a sequence are waiting (a count alone
// does not count).
func (p *Parser) Pending() bool { return len(p.keys) > 0 }

// Typed is the count and keys so far, like vim's showcmd: "5", "r", "2g".
func (p *Parser) Typed() string {
	parts := []string{p.count}
	for _, k := range p.keys {
		parts = append(parts, Display(k))
	}
	return strings.Join(parts, "")
}

// Display is how a key name is drawn in hints and help.
func Display(key string) string {
	switch key {
	case "space":
		return "␣"
	case "backspace":
		return "⌫"
	case "tab":
		return "⇥"
	case "shift+tab":
		return "⇧⇥"
	case "down":
		return "↓"
	case "up":
		return "↑"
	case "left":
		return "←"
	case "right":
		return "→"
	}
	return key
}

// Title names what was typed for the which-key popup: "g  go",
// "␣  leader", or the base layer.
func (p *Parser) Title() string {
	switch {
	case p.base:
		return "base layer  (␣ leader)"
	case p.Leader():
		return p.Typed() + "  leader"
	}
	if name, ok := p.prefixes[strings.Join(p.keys, " ")]; ok {
		return p.Typed() + "  " + name
	}
	return p.Typed()
}

// Leader reports whether the sequence started with space.
func (p *Parser) Leader() bool { return len(p.keys) > 0 && p.keys[0] == "space" }

// Reset drops anything half-typed and closes the base layer.
func (p *Parser) Reset() {
	p.count = ""
	p.keys = nil
	p.base = false
}

// Hint is one cell of the which-key popup. Keys for the same action share a
// cell ("j ↓").
type Hint struct {
	Key    string
	Desc   string
	Folder bool   // a prefix that opens more keys
	Next   string // the key to feed for this cell, as Feed takes it ("j", "space")
}

// Hints lists the keys that can follow what was typed; in the base layer,
// every key with no prefix.
func (p *Parser) Hints() []Hint {
	type cell struct {
		keys   []string
		desc   string
		action string
		folder bool
	}
	seen := map[string]bool{}
	var cells []*cell
	for _, b := range p.bindings {
		if !p.active(b) || len(b.Keys) <= len(p.keys) || !hasPrefix(b.Keys, p.keys) {
			continue
		}
		next := b.Keys[len(p.keys)]
		if seen[next] {
			continue
		}
		seen[next] = true
		c := &cell{keys: []string{next}, desc: b.Desc, action: b.Action}
		if len(b.Keys) > len(p.keys)+1 {
			c.desc = "+" + p.prefixes[strings.Join(b.Keys[:len(p.keys)+1], " ")]
			c.action, c.folder = "", true
		}
		cells = append(cells, c)
	}
	// Merge in keymap order, so the main key leads ("j ↓"), then sort.
	var hints []Hint
	byAction := map[string]int{}
	for _, c := range cells {
		if i, ok := byAction[c.action]; ok && c.action != "" && hints[i].Desc == c.desc {
			hints[i].Key += " " + Display(c.keys[0])
			continue
		}
		if c.action != "" {
			byAction[c.action] = len(hints)
		}
		hints = append(hints, Hint{Key: Display(c.keys[0]), Desc: c.desc, Folder: c.folder, Next: c.keys[0]})
	}
	sort.SliceStable(hints, func(i, j int) bool { return order(hints[i].Key) < order(hints[j].Key) })
	return hints
}

// order sorts digits first, then letters, then the rest.
func order(k string) string {
	switch {
	case k >= "0" && k <= "9":
		return "0" + k
	case strings.ToLower(k) >= "a" && strings.ToLower(k) <= "z":
		return "1" + strings.ToLower(k) + k
	default:
		return "2" + k
	}
}

func hasPrefix(keys, prefix []string) bool {
	if len(prefix) > len(keys) {
		return false
	}
	for i := range prefix {
		if keys[i] != prefix[i] {
			return false
		}
	}
	return true
}

// Remap replaces the keys of actions: each value is a list of sequences
// written with spaces between keys ("r 4", "ctrl+d"). An action bound in
// several views keeps each of them. Unknown actions are returned.
func Remap(bindings []Binding, keys map[string][]string) ([]Binding, []string) {
	known := map[string][]Binding{}
	for _, b := range bindings {
		if !slices.ContainsFunc(known[b.Action], func(o Binding) bool { return o.View == b.View }) {
			known[b.Action] = append(known[b.Action], b)
		}
	}
	var unknown []string
	out := []Binding{}
	for _, b := range bindings {
		if _, remapped := keys[b.Action]; !remapped {
			out = append(out, b)
		}
	}
	actions := make([]string, 0, len(keys))
	for action := range keys {
		actions = append(actions, action)
	}
	sort.Strings(actions)
	for _, action := range actions {
		variants, ok := known[action]
		if !ok {
			unknown = append(unknown, action)
			continue
		}
		for _, b := range variants {
			for _, s := range keys[action] {
				nb := b
				nb.Keys = strings.Fields(s)
				out = append(out, nb)
			}
		}
	}
	return out, unknown
}
