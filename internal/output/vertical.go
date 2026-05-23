package output

import (
	"fmt"
	"io"
	"strings"

	"github.com/peter/litegocli/internal/db"
)

// renderVertical emulates litecli's `\G` mode by emitting one column per line,
// per row.
func renderVertical(w io.Writer, res *db.Result) error {
	maxW := 0
	for _, c := range res.Columns {
		if len(c) > maxW {
			maxW = len(c)
		}
	}
	for i, row := range res.Rows {
		fmt.Fprintf(w, "*************************** %d. row ***************************\n", i+1)
		for c, val := range row {
			name := res.Columns[c]
			pad := strings.Repeat(" ", maxW-len(name))
			fmt.Fprintf(w, "%s%s: %s\n", pad, name, formatCell(val))
		}
	}
	return nil
}
