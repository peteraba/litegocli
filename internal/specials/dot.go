package specials

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/peter/litegocli/internal/browser"
	"github.com/peter/litegocli/internal/db"
	"github.com/peter/litegocli/internal/highlight"
	"github.com/peter/litegocli/internal/output"
	"github.com/peter/litegocli/internal/session"
)

func handleRead(s *session.State, args []string) error {
	if len(args) == 0 {
		return errors.New("usage: .read FILE")
	}
	data, err := os.ReadFile(args[0])
	if err != nil {
		return err
	}
	for _, stmt := range splitSQL(string(data)) {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" {
			continue
		}
		s.Logger.Audit(stmt)
		res, runErr := s.DB.Run(stmt)
		if runErr != nil {
			if errors.Is(runErr, db.ErrEmpty) {
				continue
			}
			fmt.Fprintln(s.Err, "error:", runErr)
			continue
		}
		if err := s.Renderer.Render(res); err != nil {
			fmt.Fprintln(s.Err, "render error:", err)
		}
	}
	return nil
}

func handleExport(s *session.State, args []string) error {
	if len(args) < 3 {
		return errors.New("usage: .export {csv|tsv|json} FILE SQL")
	}
	format := strings.ToLower(args[0])
	path := args[1]
	stmt := strings.Join(args[2:], " ")

	switch format {
	case "csv", "tsv", "json":
	default:
		return fmt.Errorf("unsupported export format %q (expected csv, tsv or json)", format)
	}

	res, err := s.DB.Run(stmt)
	if err != nil {
		return err
	}
	if !res.IsQuery {
		return errors.New(".export expects a SELECT-like statement")
	}

	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	tmp := output.New(s.Config, f)
	tmp.SetFormat(format)
	tmp.SetPagerEnabled(false)
	if err := tmp.Render(res); err != nil {
		return err
	}
	fmt.Fprintf(s.Out, "exported %d row(s) to %s as %s\n", len(res.Rows), path, format)
	return nil
}

func handleTimer(s *session.State, args []string) error {
	if len(args) == 0 {
		return errors.New("usage: .timer on|off")
	}
	switch strings.ToLower(args[0]) {
	case "on", "true", "1":
		s.Renderer.SetTimer(true)
		fmt.Fprintln(s.Out, "timer enabled")
	case "off", "false", "0":
		s.Renderer.SetTimer(false)
		fmt.Fprintln(s.Out, "timer disabled")
	default:
		return fmt.Errorf("unknown argument %q", args[0])
	}
	return nil
}

func handleBrowse(s *session.State, _ []string) error {
	sc, err := s.DB.Schema()
	if err != nil {
		return err
	}
	chosen, err := browser.Run(sc)
	if err != nil {
		return err
	}
	if chosen == "" {
		return nil
	}
	s.PrefillBuffer = chosen
	fmt.Fprintln(s.Out, "queued for next prompt:", chosen)
	return nil
}

func handleStyles(s *session.State, _ []string) error {
	for _, name := range highlight.StyleNames() {
		fmt.Fprintln(s.Out, name)
	}
	return nil
}

// splitSQL is the .read companion to app.splitStatements — duplicated here to
// avoid an import cycle with the app package.
func splitSQL(input string) []string {
	var out []string
	var b strings.Builder
	flush := func() {
		out = append(out, b.String())
		b.Reset()
	}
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
		case ';':
			flush()
			i++
		default:
			b.WriteByte(c)
			i++
		}
	}
	if strings.TrimSpace(b.String()) != "" {
		flush()
	}
	return out
}

// silence unused-import warning when interfaces grow.
var _ io.Writer = (*os.File)(nil)
