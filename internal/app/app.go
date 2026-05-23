// Package app wires up the litegocli command-line entrypoint using urfave/cli v3.
package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/mattn/go-isatty"
	"github.com/urfave/cli/v3"

	"github.com/peter/litegocli/internal/config"
	"github.com/peter/litegocli/internal/db"
	"github.com/peter/litegocli/internal/logging"
	"github.com/peter/litegocli/internal/output"
	"github.com/peter/litegocli/internal/repl"
	"github.com/peter/litegocli/internal/session"
	"github.com/peter/litegocli/internal/specials"
)

// Version is the program version printed by `--version`. It is intended to be
// overridden at build time via `-ldflags "-X github.com/peter/litegocli/internal/app.Version=..."`.
var Version = "0.1.0-dev"

// New returns a fully wired `*cli.Command` ready to be `Run`.
func New() *cli.Command {
	return &cli.Command{
		Name:    "litegocli",
		Usage:   "snappy SQLite explorer inspired by litecli",
		Version: Version,
		Description: strings.TrimSpace(`
A pure-Go SQLite REPL with autocompletion, syntax highlighting, multiple
output formats and a bubbletea schema browser. Pass a local database path,
a libsql:// URL, or use --url / --sync for Turso.`),
		ArgsUsage: "[database]",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:  "url",
				Usage: "remote Turso/libSQL database `URL` (or set TURSO_DATABASE_URL when no positional arg)",
			},
			&cli.StringFlag{
				Name:  "auth-token",
				Usage: "auth token for remote or sync connections (or TURSO_AUTH_TOKEN)",
			},
			&cli.BoolFlag{
				Name:  "sync",
				Usage: "open a local database file with Turso sync (requires --remote-url or TURSO_DATABASE_URL)",
			},
			&cli.StringFlag{
				Name:  "remote-url",
				Usage: "remote Turso URL for --sync mode (or TURSO_DATABASE_URL)",
			},
			&cli.StringFlag{
				Name:    "execute",
				Aliases: []string{"e"},
				Usage:   "run `SQL` and exit (multiple statements may be separated by ';')",
			},
			&cli.StringFlag{
				Name:    "table-format",
				Aliases: []string{"t"},
				Usage:   "output `FORMAT` (ascii, psql, grid, fancy_grid, markdown, github, vertical, csv, tsv, json)",
			},
			&cli.StringFlag{
				Name:    "syntax-style",
				Aliases: []string{"s"},
				Usage:   "syntax highlighting `STYLE` (e.g. monokai, vim, native, friendly)",
			},
			&cli.BoolFlag{
				Name:  "no-pager",
				Usage: "disable the pager for query output",
			},
			&cli.BoolFlag{
				Name:  "vi",
				Usage: "enable vi-style key bindings (default: emacs)",
			},
			&cli.StringFlag{
				Name:  "config",
				Usage: "path to an alternate config `FILE`",
			},
			&cli.StringFlag{
				Name:  "audit-log",
				Usage: "append every executed statement to `FILE`",
			},
		},
		Action: run,
	}
}

func run(ctx context.Context, cmd *cli.Command) error {
	cfg, cfgPath, err := config.Load(cmd.String("config"))
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}
	applyFlagOverrides(cfg, cmd)

	logger, closeLog, err := logging.New(cfg)
	if err != nil {
		return fmt.Errorf("initialising logging: %w", err)
	}
	defer closeLog()
	logger.Debugf("loaded config from %s", cfgPath)

	connectCfg := db.ConnectConfig{
		Target:    cmd.Args().First(),
		URL:       cmd.String("url"),
		AuthToken: cmd.String("auth-token"),
		RemoteURL: cmd.String("remote-url"),
		Sync:      cmd.Bool("sync"),
	}

	conn, err := db.Open(ctx, connectCfg)
	if err != nil {
		return fmt.Errorf("opening database: %w", err)
	}
	defer conn.Close()

	state := &session.State{
		DB:     conn,
		Config: cfg,
		Logger: logger,
		Out:    os.Stdout,
		Err:    os.Stderr,
	}
	state.Renderer = output.New(cfg, state.Out)
	state.Specials = specials.NewRegistry(state)

	switch {
	case cmd.String("execute") != "":
		return runScript(state, strings.NewReader(cmd.String("execute")))
	case !isTerminal(os.Stdin):
		return runScript(state, os.Stdin)
	default:
		if !cfg.Main.LessChatty {
			fmt.Fprintln(state.Out, banner(Version, conn.DisplayName()))
		}
		return repl.Run(ctx, state)
	}
}

func applyFlagOverrides(cfg *config.Config, cmd *cli.Command) {
	if v := cmd.String("table-format"); v != "" {
		cfg.Main.TableFormat = v
	}
	if v := cmd.String("syntax-style"); v != "" {
		cfg.Main.SyntaxStyle = v
	}
	if cmd.Bool("no-pager") {
		cfg.Main.EnablePager = false
	}
	if cmd.Bool("vi") {
		cfg.Main.KeyBindings = "vi"
	}
	if v := cmd.String("audit-log"); v != "" {
		cfg.Main.AuditLog = v
	}
}

func banner(version, db string) string {
	return fmt.Sprintf("litegocli %s — connected to %s\nType .quit or Ctrl-D to exit, \\? for help.\n", version, db)
}

func isTerminal(f *os.File) bool {
	return isatty.IsTerminal(f.Fd()) || isatty.IsCygwinTerminal(f.Fd())
}

// runScript executes statements from `r` non-interactively, reusing the renderer
// and specials registry but skipping the prompt UI.
func runScript(s *session.State, r io.Reader) error {
	data, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	statements := splitStatements(string(data))
	for _, stmt := range statements {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" {
			continue
		}
		if handled, herr := s.Specials.Handle(stmt); handled {
			if herr != nil {
				fmt.Fprintln(s.Err, "error:", herr)
			}
			continue
		}
		s.Logger.Audit(stmt)
		result, err := s.DB.Run(stmt)
		if err != nil {
			if errors.Is(err, db.ErrEmpty) {
				continue
			}
			fmt.Fprintln(s.Err, "error:", err)
			continue
		}
		if err := s.Renderer.Render(result); err != nil {
			fmt.Fprintln(s.Err, "render error:", err)
		}
	}
	return nil
}

// splitStatements does a SQL-aware split on `;` boundaries while honoring
// '...' / "..." strings and -- / /* */ comments. Good enough for the typical
// interactive use case.
func splitStatements(input string) []string {
	var out []string
	var b strings.Builder
	i := 0
	for i < len(input) {
		c := input[i]
		switch c {
		case '\'', '"':
			b.WriteByte(c)
			i++
			for i < len(input) {
				b.WriteByte(input[i])
				if input[i] == c {
					i++
					break
				}
				i++
			}
		case '-':
			if i+1 < len(input) && input[i+1] == '-' {
				for i < len(input) && input[i] != '\n' {
					b.WriteByte(input[i])
					i++
				}
			} else {
				b.WriteByte(c)
				i++
			}
		case '/':
			if i+1 < len(input) && input[i+1] == '*' {
				for i+1 < len(input) && !(input[i] == '*' && input[i+1] == '/') {
					b.WriteByte(input[i])
					i++
				}
				if i+1 < len(input) {
					b.WriteString("*/")
					i += 2
				}
			} else {
				b.WriteByte(c)
				i++
			}
		case ';':
			out = append(out, b.String())
			b.Reset()
			i++
		default:
			b.WriteByte(c)
			i++
		}
	}
	if strings.TrimSpace(b.String()) != "" {
		out = append(out, b.String())
	}
	return out
}
