package specials

import (
	"errors"
	"fmt"
	"strings"

	"github.com/peter/litegocli/internal/db"
	"github.com/peter/litegocli/internal/session"
)

func (r *Registry) registerAll() {
	registerTursoSync(r)
	r.register(&Command{
		Name:        `\T`,
		Aliases:     []string{".format"},
		Usage:       `\T FORMAT`,
		Description: "Change the table output format (ascii, psql, grid, fancy_grid, github, markdown, vertical, csv, tsv, json).",
		Handler:     handleSetFormat,
	})
	r.register(&Command{
		Name:        `\G`,
		Usage:       `\G [SQL]`,
		Description: "Run a query and display the result vertically (one row per page).",
		Handler:     handleVertical,
	})
	r.register(&Command{
		Name:        `\f`,
		Usage:       `\f [NAME [ARG...]]`,
		Description: "List favourites or invoke one with optional positional arguments.",
		Handler:     handleFavoriteRun,
	})
	r.register(&Command{
		Name:        `\fs`,
		Usage:       `\fs NAME SQL`,
		Description: "Save a favourite query named NAME.",
		Handler:     handleFavoriteSave,
	})
	r.register(&Command{
		Name:        `\fd`,
		Usage:       `\fd NAME`,
		Description: "Delete the favourite named NAME.",
		Handler:     handleFavoriteDelete,
	})
	r.register(&Command{
		Name:        `\dt`,
		Aliases:     []string{".tables"},
		Usage:       `\dt`,
		Description: "List the tables in the current database.",
		Handler:     handleListTables,
	})
	r.register(&Command{
		Name:        `\?`,
		Aliases:     []string{".help", "help"},
		Usage:       `\?`,
		Description: "Show this help message.",
		Handler:     handleHelp,
	})
	r.register(&Command{
		Name:        `\q`,
		Aliases:     []string{".quit", ".exit", "exit", "quit"},
		Usage:       `\q`,
		Description: "Quit litegocli.",
		Handler:     handleQuit,
	})
	r.register(&Command{
		Name:        "pager",
		Usage:       "pager [CMD]",
		Description: "Show or change the current pager command.",
		Handler:     handlePager,
	})
	r.register(&Command{
		Name:        "nopager",
		Usage:       "nopager",
		Description: "Disable the pager for query output.",
		Handler:     handleNoPager,
	})

	// Dot-commands shared with the SQLite shell.
	r.register(&Command{
		Name:        ".schema",
		Usage:       ".schema [NAME]",
		Description: "Show the CREATE statements for one or all tables/views.",
		Handler:     handleSchema,
	})
	r.register(&Command{
		Name:        ".indexes",
		Usage:       ".indexes [TABLE]",
		Description: "List indexes, optionally restricted to a single table.",
		Handler:     handleIndexes,
	})
	r.register(&Command{
		Name:        ".databases",
		Usage:       ".databases",
		Description: "List attached databases.",
		Handler:     handleDatabases,
	})
	r.register(&Command{
		Name:        ".read",
		Usage:       ".read FILE",
		Description: "Execute the SQL contained in FILE.",
		Handler:     handleRead,
	})
	r.register(&Command{
		Name:        ".export",
		Usage:       ".export {csv|tsv|json} FILE SQL",
		Description: "Run SQL and write the result to FILE in the chosen format.",
		Handler:     handleExport,
	})
	r.register(&Command{
		Name:        ".timer",
		Usage:       ".timer on|off",
		Description: "Toggle the query timing footer.",
		Handler:     handleTimer,
	})
	r.register(&Command{
		Name:        ".browse",
		Usage:       ".browse",
		Description: "Open the interactive schema browser (bubbletea TUI).",
		Handler:     handleBrowse,
	})
	r.register(&Command{
		Name:        ".styles",
		Usage:       ".styles",
		Description: "List the available syntax highlighting styles.",
		Handler:     handleStyles,
	})
}

func handleSetFormat(s *session.State, args []string) error {
	if len(args) == 0 {
		fmt.Fprintln(s.Out, "current format:", s.Renderer.Format())
		return nil
	}
	s.Renderer.SetFormat(args[0])
	fmt.Fprintln(s.Out, "table format set to", args[0])
	return nil
}

func handleVertical(s *session.State, args []string) error {
	if len(args) == 0 {
		return errors.New(`usage: \G SQL`)
	}
	stmt := strings.Join(args, " ")
	res, err := s.DB.Run(stmt)
	if err != nil {
		return err
	}
	prev := s.Renderer.Format()
	s.Renderer.SetFormat("vertical")
	defer s.Renderer.SetFormat(prev)
	return s.Renderer.Render(res)
}

func handleListTables(s *session.State, _ []string) error {
	sc, err := s.DB.Schema()
	if err != nil {
		return err
	}
	if len(sc.Tables) == 0 {
		fmt.Fprintln(s.Out, "(no tables)")
		return nil
	}
	for _, t := range sc.Tables {
		fmt.Fprintln(s.Out, t.Name)
	}
	return nil
}

func handleHelp(s *session.State, _ []string) error {
	fmt.Fprintln(s.Out, "Special commands:")
	for _, c := range s.Specials.(*Registry).AllCommands() {
		fmt.Fprintf(s.Out, "  %-22s %s\n", c.Usage, c.Description)
	}
	fmt.Fprintln(s.Out)
	fmt.Fprintln(s.Out, "Use Up/Down for history, Tab for completion, Ctrl-D to exit.")
	return nil
}

func handleQuit(s *session.State, _ []string) error {
	s.Exit = true
	return nil
}

func handlePager(s *session.State, args []string) error {
	if len(args) == 0 {
		fmt.Fprintln(s.Out, "pager:", currentPager(s))
		s.Renderer.SetPagerEnabled(true)
		return nil
	}
	s.Config.Main.Pager = strings.Join(args, " ")
	s.Renderer.SetPagerEnabled(true)
	fmt.Fprintln(s.Out, "pager set to", s.Config.Main.Pager)
	return nil
}

func handleNoPager(s *session.State, _ []string) error {
	s.Renderer.SetPagerEnabled(false)
	fmt.Fprintln(s.Out, "pager disabled")
	return nil
}

func currentPager(s *session.State) string {
	if s.Config.Main.Pager != "" {
		return s.Config.Main.Pager
	}
	return "$PAGER (or less -SRXF)"
}

// --- favourites ---

func handleFavoriteRun(s *session.State, args []string) error {
	reg := s.Specials.(*Registry)
	if len(args) == 0 {
		names := reg.favorites.Names()
		if len(names) == 0 {
			fmt.Fprintln(s.Out, "(no favourites yet — save one with \\fs NAME SQL)")
			return nil
		}
		for _, n := range names {
			q, _ := reg.favorites.Get(n)
			fmt.Fprintf(s.Out, "%s: %s\n", n, q)
		}
		return nil
	}
	name, params := args[0], args[1:]
	q, ok := reg.favorites.Get(name)
	if !ok {
		return fmt.Errorf("no favourite named %q", name)
	}
	q, err := Substitute(q, params)
	if err != nil {
		return err
	}
	res, err := s.DB.Run(q)
	if err != nil {
		return err
	}
	return s.Renderer.Render(res)
}

func handleFavoriteSave(s *session.State, args []string) error {
	if len(args) < 2 {
		return errors.New(`usage: \fs NAME SQL`)
	}
	reg := s.Specials.(*Registry)
	name := args[0]
	query := strings.Join(args[1:], " ")
	if err := reg.favorites.Save(name, query); err != nil {
		return err
	}
	fmt.Fprintf(s.Out, "saved %s\n", name)
	return nil
}

func handleFavoriteDelete(s *session.State, args []string) error {
	if len(args) < 1 {
		return errors.New(`usage: \fd NAME`)
	}
	reg := s.Specials.(*Registry)
	if err := reg.favorites.Delete(args[0]); err != nil {
		return err
	}
	fmt.Fprintf(s.Out, "deleted %s\n", args[0])
	return nil
}

// --- dot-commands ---

func handleSchema(s *session.State, args []string) error {
	q := "SELECT type, name, sql FROM sqlite_master WHERE sql IS NOT NULL"
	var params []any
	if len(args) > 0 {
		q += " AND name = ?"
		params = append(params, args[0])
	}
	q += " ORDER BY type, name"
	_, rows, err := s.DB.QueryRowsAsStrings(q, params...)
	if err != nil {
		return err
	}
	if len(rows) == 0 {
		fmt.Fprintln(s.Out, "(no matching objects)")
		return nil
	}
	for _, r := range rows {
		fmt.Fprintf(s.Out, "-- %s %s\n%s;\n\n", r[0], r[1], r[2])
	}
	return nil
}

func handleIndexes(s *session.State, args []string) error {
	q := "SELECT name, tbl_name FROM sqlite_master WHERE type='index'"
	var params []any
	if len(args) > 0 {
		q += " AND tbl_name = ?"
		params = append(params, args[0])
	}
	q += " ORDER BY tbl_name, name"
	_, rows, err := s.DB.QueryRowsAsStrings(q, params...)
	if err != nil {
		return err
	}
	for _, r := range rows {
		fmt.Fprintf(s.Out, "%-30s ON %s\n", r[0], r[1])
	}
	return nil
}

func handleDatabases(s *session.State, _ []string) error {
	res, err := s.DB.Run("PRAGMA database_list")
	if err != nil {
		return err
	}
	return s.Renderer.Render(res)
}

// handleRead, handleExport, handleBrowse, handleStyles, handleTimer live in
// dot.go so this file stays manageable.

// Used by dot.go to access the wrapped DB error sentinel.
var errEmptyStmt = db.ErrEmpty
