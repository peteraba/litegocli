package output

import (
	"encoding/json"
	"io"
	"time"

	"github.com/peter/litegocli/internal/db"
)

func renderJSON(w io.Writer, res *db.Result) error {
	out := make([]map[string]any, 0, len(res.Rows))
	for _, row := range res.Rows {
		entry := make(map[string]any, len(res.Columns))
		for i, col := range res.Columns {
			entry[col] = jsonValue(row[i])
		}
		out = append(out, entry)
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(out)
}

func jsonValue(v any) any {
	switch x := v.(type) {
	case nil:
		return nil
	case []byte:
		return string(x)
	case time.Time:
		return x.Format(time.RFC3339Nano)
	default:
		return v
	}
}
