// Package repl runs litegocli's interactive prompt on top of go-prompt.
//
// Each accepted input line is classified by the specials registry first; if
// the line wasn't a special and multi-line mode is on, it is buffered until a
// terminating `;` arrives. When the buffer is ready the SQL is sent to the db
// package and the result is handed off to the renderer.
package repl

import (
	"context"
	"errors"
	"fmt"
	"strings"

	prompt "github.com/elk-language/go-prompt"

	"github.com/peter/litegocli/internal/config"
	"github.com/peter/litegocli/internal/db"
	"github.com/peter/litegocli/internal/highlight"
	"github.com/peter/litegocli/internal/session"
	"github.com/peter/litegocli/internal/specials"
)

// historyMax is the number of past commands kept in memory and on disk.
const historyMax = 5000

// Run starts the interactive REPL. It returns when the user exits (`\q`,
// `Ctrl-D`, etc.) or when an unrecoverable error occurs.
func Run(ctx context.Context, s *session.State) error {
	if s.Renderer == nil {
		return errors.New("repl: state.Renderer must be set")
	}
	reg, ok := s.Specials.(*specials.Registry)
	if !ok {
		return errors.New("repl: state.Specials must be a *specials.Registry")
	}

	histPath, err := config.HistoryPath()
	if err != nil {
		return err
	}
	history := loadHistory(histPath, historyMax)

	buf := &sqlBuffer{multiLine: s.Config.Main.MultiLine}

	prefix := func() *prompt.Prefix {
		text := formatPrompt(s.Config.Main.Prompt, s.DB.DisplayName())
		if buf.Len() > 0 {
			text = s.Config.Main.PromptContinuation
		}
		return &prompt.Prefix{
			Content:   text,
			TextColor: prompt.Cyan,
		}
	}

	executor := func(line string) {
		_ = ctx
		handle(s, reg, buf, histPath, line)
	}

	completer := newCompleter(s, reg)

	opts := []prompt.Option{
		prompt.WithExtendedPrefixCallback(prefix),
		prompt.WithCompleter(completer),
		prompt.WithLexer(highlight.PromptLexer(s.Config.Main.SyntaxStyle)),
		prompt.WithHistory(history),
		prompt.WithHistorySize(historyMax),
		prompt.WithExitChecker(func(_ string, _ bool) bool { return s.Exit }),
		prompt.WithExecuteOnEnterCallback(executeOnEnter(s, buf)),
		prompt.WithTitle("litegocli — " + s.DB.DisplayName()),
		prompt.WithSuggestionTextColor(prompt.White),
		prompt.WithSuggestionBGColor(prompt.DarkBlue),
		prompt.WithSelectedSuggestionTextColor(prompt.Black),
		prompt.WithSelectedSuggestionBGColor(prompt.Cyan),
		prompt.WithDescriptionTextColor(prompt.LightGray),
		prompt.WithDescriptionBGColor(prompt.DarkBlue),
		prompt.WithSelectedDescriptionTextColor(prompt.Black),
		prompt.WithSelectedDescriptionBGColor(prompt.Turquoise),
	}

	if s.Config.Main.WiderCompletionMenu {
		opts = append(opts, prompt.WithMaxSuggestion(12))
	}

	p := prompt.New(executor, opts...)
	p.Run()
	return nil
}

// executeOnEnter mirrors litecli's multi-line behaviour: in multi-line mode the
// user keeps typing until the buffer ends with `;` or `\G` (or the line is a
// special command). Single-line mode always executes on Enter.
func executeOnEnter(s *session.State, buf *sqlBuffer) prompt.ExecuteOnEnterCallback {
	return func(p *prompt.Prompt, indentSize int) (int, bool) {
		input := p.Buffer().Text()
		trimmed := strings.TrimSpace(input)
		if trimmed == "" {
			return 0, true
		}
		if !s.Config.Main.MultiLine {
			return 0, true
		}
		// Specials and dot-commands always execute on Enter regardless of `;`.
		if strings.HasPrefix(trimmed, `\`) || strings.HasPrefix(trimmed, ".") {
			return 0, true
		}
		if endsStatement(trimmed) || buf.endsStatement(trimmed) {
			return 0, true
		}
		return 1, false
	}
}

// handle is the per-line callback. It accumulates lines into `buf` until
// `endsStatement` is true, then dispatches to specials or the SQL executor.
func handle(s *session.State, reg *specials.Registry, buf *sqlBuffer, histPath string, line string) {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" {
		return
	}

	if s.Config.Main.MultiLine && !strings.HasPrefix(trimmed, `\`) && !strings.HasPrefix(trimmed, ".") {
		buf.Append(line)
		if !endsStatement(buf.String()) {
			return
		}
		trimmed = strings.TrimSpace(buf.String())
		buf.Reset()
	}

	appendHistory(histPath, trimmed)

	if handled, err := reg.Handle(trimmed); handled {
		if err != nil {
			fmt.Fprintln(s.Err, "error:", err)
		}
		// Drain a queued prefill (set by `.browse`).
		if s.PrefillBuffer != "" {
			defer func() { s.PrefillBuffer = "" }()
		}
		return
	}

	if isDestructive(trimmed) && s.Config.Main.DestructiveWarning {
		fmt.Fprintf(s.Err, "warning: destructive statement detected; re-run with `--no-warn` semantics if you're sure (continuing for now)\n")
	}

	s.Logger.Audit(trimmed)
	res, err := s.DB.Run(trimmed)
	if err != nil {
		if errors.Is(err, db.ErrEmpty) {
			return
		}
		fmt.Fprintln(s.Err, "error:", err)
		return
	}
	if err := s.Renderer.Render(res); err != nil {
		fmt.Fprintln(s.Err, "render error:", err)
	}
}

// sqlBuffer accumulates a multi-line SQL statement.
type sqlBuffer struct {
	parts     []string
	multiLine bool
}

func (b *sqlBuffer) Append(line string) { b.parts = append(b.parts, line) }
func (b *sqlBuffer) Reset()             { b.parts = nil }
func (b *sqlBuffer) Len() int           { return len(b.parts) }
func (b *sqlBuffer) String() string     { return strings.Join(b.parts, "\n") }

func (b *sqlBuffer) endsStatement(line string) bool {
	if len(b.parts) == 0 {
		return endsStatement(line)
	}
	return endsStatement(b.String() + "\n" + line)
}

// endsStatement returns true when `s` looks like a complete SQL statement.
func endsStatement(s string) bool {
	s = strings.TrimRight(s, " \t\r\n")
	if s == "" {
		return false
	}
	return strings.HasSuffix(s, ";") || strings.HasSuffix(s, `\G`)
}

func isDestructive(stmt string) bool {
	low := strings.ToLower(strings.TrimSpace(stmt))
	for _, w := range []string{"drop ", "truncate ", "alter ", "delete from "} {
		if strings.HasPrefix(low, w) {
			return true
		}
	}
	return false
}
