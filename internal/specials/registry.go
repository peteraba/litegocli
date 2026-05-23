// Package specials implements litegocli's backslash- and dot-commands.
//
// A small registry maps the leading token of an input line to a Handler. Handlers
// receive the parsed argv plus the shared session state, so they can mutate
// things like the renderer's format or the connection's schema cache.
package specials

import (
	"fmt"
	"sort"
	"strings"

	"github.com/peter/litegocli/internal/session"
)

// Handler is the callback signature for every special command.
type Handler func(s *session.State, argv []string) error

// Command bundles a Handler with the metadata used by `\?`.
type Command struct {
	Name        string
	Aliases     []string
	Usage       string
	Description string
	Handler     Handler
}

// Registry dispatches input lines to their matching special handler.
type Registry struct {
	state    *session.State
	byName   map[string]*Command
	commands []*Command

	favorites *FavoriteStore
}

// NewRegistry constructs a fully populated registry. The state is captured so
// individual handlers don't need to be re-bound at runtime.
func NewRegistry(s *session.State) *Registry {
	r := &Registry{
		state:     s,
		byName:    make(map[string]*Command),
		favorites: NewFavoriteStore(s.Config),
	}
	r.registerAll()
	return r
}

// Handle inspects `line` and, if it is a special command, dispatches it.
// Returns (true, err) when the line was handled and (false, nil) when the
// caller should fall through to the SQL executor.
func (r *Registry) Handle(line string) (bool, error) {
	line = strings.TrimSpace(line)
	line = strings.TrimSuffix(line, ";")
	if line == "" {
		return false, nil
	}

	// Recognise three styles:
	//   \X  ...   backslash specials (litecli style)
	//   .X  ...   SQLite dot-commands
	//   word ...  bare keywords like `pager`, `nopager`, `exit`
	first := line[0]
	if first != '\\' && first != '.' && !looksLikeBareSpecial(line) {
		return false, nil
	}

	argv := tokenize(line)
	if len(argv) == 0 {
		return false, nil
	}
	name := argv[0]
	cmd, ok := r.byName[strings.ToLower(name)]
	if !ok {
		return true, fmt.Errorf("unknown special command: %s", name)
	}
	return true, cmd.Handler(r.state, argv[1:])
}

// Suggest returns completion suggestions for the given prefix. Used by the
// completer.
func (r *Registry) Suggest(prefix string) []Command {
	var out []Command
	for _, c := range r.commands {
		if strings.HasPrefix(c.Name, prefix) {
			out = append(out, *c)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// AllCommands returns the registered commands sorted by name; for `\?`.
func (r *Registry) AllCommands() []Command {
	out := make([]Command, 0, len(r.commands))
	for _, c := range r.commands {
		out = append(out, *c)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// FavoriteNames returns the saved query names — used by the completer.
func (r *Registry) FavoriteNames() []string { return r.favorites.Names() }

// register adds `cmd` to the registry under its primary name and all aliases.
func (r *Registry) register(cmd *Command) {
	r.commands = append(r.commands, cmd)
	r.byName[strings.ToLower(cmd.Name)] = cmd
	for _, a := range cmd.Aliases {
		r.byName[strings.ToLower(a)] = cmd
	}
}

// looksLikeBareSpecial matches `pager`, `nopager`, `exit`, `quit` and `help` —
// the bare-word specials litecli historically recognised without a leading
// backslash.
func looksLikeBareSpecial(line string) bool {
	low := strings.ToLower(line)
	for _, w := range []string{"pager", "nopager", "exit", "quit", "help"} {
		if low == w || strings.HasPrefix(low, w+" ") {
			return true
		}
	}
	return false
}

// tokenize is a tiny shell-like splitter that understands single and double
// quoted arguments. Good enough for favorites and pager strings.
func tokenize(line string) []string {
	var (
		out   []string
		buf   strings.Builder
		quote rune
	)
	flush := func() {
		if buf.Len() > 0 {
			out = append(out, buf.String())
			buf.Reset()
		}
	}
	for _, r := range line {
		switch {
		case quote == 0 && (r == '\'' || r == '"'):
			quote = r
		case quote != 0 && r == quote:
			quote = 0
			flush()
		case quote == 0 && (r == ' ' || r == '\t'):
			flush()
		default:
			buf.WriteRune(r)
		}
	}
	flush()
	return out
}
