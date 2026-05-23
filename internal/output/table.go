package output

import (
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/jedib0t/go-pretty/v6/table"

	"github.com/peter/litegocli/internal/db"
)

// renderPretty draws the result using go-pretty, mapping our friendly format
// names to the upstream Style constants.
func renderPretty(w io.Writer, res *db.Result, format string) error {
	t := table.NewWriter()
	t.SetOutputMirror(w)

	header := make(table.Row, len(res.Columns))
	for i, c := range res.Columns {
		header[i] = c
	}
	t.AppendHeader(header)

	for _, row := range res.Rows {
		r := make(table.Row, len(row))
		for i, v := range row {
			r[i] = formatCell(v)
		}
		t.AppendRow(r)
	}

	switch strings.ToLower(format) {
	case "github", "markdown":
		_, err := io.WriteString(w, t.RenderMarkdown()+"\n")
		return err
	case "html":
		_, err := io.WriteString(w, t.RenderHTML()+"\n")
		return err
	case "psql":
		t.SetStyle(table.StyleLight)
	case "grid":
		t.SetStyle(table.StyleRounded)
	case "fancy_grid", "fancy":
		t.SetStyle(table.StyleBold)
	case "double":
		t.SetStyle(table.StyleDouble)
	case "ascii", "":
		t.SetStyle(table.StyleDefault)
	default:
		t.SetStyle(table.StyleDefault)
	}
	t.Render()
	return nil
}

// formatCell turns a raw database value into the string we want to display.
// It mirrors what the SQLite shell does for NULLs (empty cell) and pretty-prints
// time.Time values.
func formatCell(v any) string {
	if v == nil {
		return "NULL"
	}
	switch x := v.(type) {
	case []byte:
		return string(x)
	case string:
		return x
	case time.Time:
		return x.Format(time.RFC3339Nano)
	default:
		return fmt.Sprintf("%v", v)
	}
}
