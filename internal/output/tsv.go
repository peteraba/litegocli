package output

import (
	"encoding/csv"
	"io"

	"github.com/peter/litegocli/internal/db"
)

func renderTSV(w io.Writer, res *db.Result) error {
	cw := csv.NewWriter(w)
	cw.Comma = '\t'
	defer cw.Flush()
	if err := cw.Write(res.Columns); err != nil {
		return err
	}
	for _, row := range res.Rows {
		strs := make([]string, len(row))
		for i, v := range row {
			strs[i] = formatCell(v)
		}
		if err := cw.Write(strs); err != nil {
			return err
		}
	}
	return cw.Error()
}
