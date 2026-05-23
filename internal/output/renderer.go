// Package output is the format/pager layer used to display query results.
//
// All renderers consume a *db.Result and write to an io.Writer; the pager is
// transparent so individual renderers don't have to know about it.
package output

import (
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/peter/litegocli/internal/config"
	"github.com/peter/litegocli/internal/db"
)

// Renderer pretty-prints results based on the user's current configuration.
type Renderer struct {
	cfg          *config.Config
	out          io.Writer
	overrideFmt  string // \T override; empty means use cfg.Main.TableFormat
	pagerEnabled bool
	showTimer    bool
}

// New creates a Renderer that writes to `out`. The renderer reads (and follows)
// the live values on `cfg` so changes from specials like `\T fancy_grid` or
// `pager`/`nopager` take effect immediately.
func New(cfg *config.Config, out io.Writer) *Renderer {
	return &Renderer{cfg: cfg, out: out, pagerEnabled: cfg.Main.EnablePager}
}

// SetFormat overrides the configured format for subsequent calls.
func (r *Renderer) SetFormat(name string) { r.overrideFmt = name }

// Format returns the format that will be used for the next Render call.
func (r *Renderer) Format() string {
	if r.overrideFmt != "" {
		return r.overrideFmt
	}
	return r.cfg.Main.TableFormat
}

// SetPagerEnabled toggles the pager at runtime (used by `pager`/`nopager`).
func (r *Renderer) SetPagerEnabled(b bool) { r.pagerEnabled = b }

// PagerEnabled returns the current pager state.
func (r *Renderer) PagerEnabled() bool { return r.pagerEnabled }

// SetTimer toggles the "Time: ..." footer (used by `.timer`).
func (r *Renderer) SetTimer(on bool) { r.showTimer = on }

// Render dispatches to the chosen format and writes the output (optionally
// through a pager).
func (r *Renderer) Render(res *db.Result) error {
	if res == nil {
		return nil
	}
	if !res.IsQuery {
		return r.renderExec(res)
	}
	w, finish, err := r.maybePager()
	if err != nil {
		return err
	}
	defer finish()

	format := r.Format()
	if r.cfg.Main.AutoVerticalOutput && shouldFlipVertical(res) {
		format = "vertical"
	}

	if err := renderTable(w, res, format); err != nil {
		return err
	}
	fmt.Fprintf(w, "%d row%s in set\n", len(res.Rows), plural(len(res.Rows)))
	if r.showTimer {
		fmt.Fprintf(w, "Time: %s\n", res.Duration.Round(time.Microsecond))
	}
	return nil
}

func (r *Renderer) renderExec(res *db.Result) error {
	w := r.out
	if res.RowsAffected > 0 || res.LastInsertID > 0 {
		fmt.Fprintf(w, "Query OK, %d row%s affected\n", res.RowsAffected, plural(int(res.RowsAffected)))
	} else {
		fmt.Fprintln(w, "Query OK")
	}
	if r.showTimer {
		fmt.Fprintf(w, "Time: %s\n", res.Duration.Round(time.Microsecond))
	}
	return nil
}

func renderTable(w io.Writer, res *db.Result, format string) error {
	switch strings.ToLower(format) {
	case "vertical":
		return renderVertical(w, res)
	case "csv":
		return renderCSV(w, res)
	case "tsv":
		return renderTSV(w, res)
	case "json":
		return renderJSON(w, res)
	default:
		return renderPretty(w, res, format)
	}
}

func plural(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}

// shouldFlipVertical flips to vertical mode if rendering the result as a wide
// ASCII table would clearly overflow the terminal. We use a conservative
// heuristic so we don't ask for the terminal size on every render.
func shouldFlipVertical(res *db.Result) bool {
	const maxCols = 6
	if len(res.Columns) > maxCols {
		return true
	}
	return false
}
