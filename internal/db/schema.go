package db

import (
	"context"
	"database/sql"
	"sort"
)

// Schema is the cached, completer-friendly view of the connected database.
type Schema struct {
	Tables  []Table
	Views   []string
	Indexes []string
}

// Table holds the column metadata for a single table or view.
type Table struct {
	Name    string
	Type    string // "table" or "view"
	Columns []string
}

// Schema returns the cached schema, populating the cache on first access.
func (c *Conn) Schema() (*Schema, error) {
	c.schemaMu.RLock()
	if c.schema != nil {
		s := c.schema
		c.schemaMu.RUnlock()
		return s, nil
	}
	c.schemaMu.RUnlock()

	c.schemaMu.Lock()
	defer c.schemaMu.Unlock()
	if c.schema != nil {
		return c.schema, nil
	}
	s, err := c.loadSchema()
	if err != nil {
		return nil, err
	}
	c.schema = s
	return s, nil
}

// InvalidateSchema drops the cached schema so the next lookup repopulates it.
// Called by Run() after DDL statements.
func (c *Conn) InvalidateSchema() {
	c.schemaMu.Lock()
	c.schema = nil
	c.schemaMu.Unlock()
}

func (c *Conn) loadSchema() (*Schema, error) {
	ctx := context.Background()
	rows, err := c.DB.QueryContext(ctx,
		`SELECT name, type FROM sqlite_master WHERE type IN ('table','view','index') AND name NOT LIKE 'sqlite_%' ORDER BY type, name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tableNames []string
	s := &Schema{}
	for rows.Next() {
		var name, typ string
		if err := rows.Scan(&name, &typ); err != nil {
			return nil, err
		}
		switch typ {
		case "table":
			tableNames = append(tableNames, name)
		case "view":
			s.Views = append(s.Views, name)
		case "index":
			s.Indexes = append(s.Indexes, name)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	for _, name := range tableNames {
		cols, err := c.tableColumns(ctx, name)
		if err != nil {
			return nil, err
		}
		s.Tables = append(s.Tables, Table{Name: name, Type: "table", Columns: cols})
	}
	for _, name := range s.Views {
		cols, err := c.tableColumns(ctx, name)
		if err != nil {
			continue
		}
		s.Tables = append(s.Tables, Table{Name: name, Type: "view", Columns: cols})
	}

	sort.Slice(s.Tables, func(i, j int) bool { return s.Tables[i].Name < s.Tables[j].Name })
	sort.Strings(s.Views)
	sort.Strings(s.Indexes)
	return s, nil
}

func (c *Conn) tableColumns(ctx context.Context, table string) ([]string, error) {
	rows, err := c.DB.QueryContext(ctx, "PRAGMA table_info("+quoteIdent(table)+")")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var cols []string
	for rows.Next() {
		var (
			cid     int
			name    string
			typ     sql.NullString
			notnull int
			dflt    sql.NullString
			pk      int
		)
		if err := rows.Scan(&cid, &name, &typ, &notnull, &dflt, &pk); err != nil {
			return nil, err
		}
		cols = append(cols, name)
	}
	return cols, rows.Err()
}

// TableNames returns just the names of all tables (handy for completer).
func (s *Schema) TableNames() []string {
	if s == nil {
		return nil
	}
	out := make([]string, 0, len(s.Tables))
	for _, t := range s.Tables {
		out = append(out, t.Name)
	}
	return out
}

// ColumnsFor returns the columns of `table`, case-insensitive.
func (s *Schema) ColumnsFor(table string) []string {
	if s == nil {
		return nil
	}
	for _, t := range s.Tables {
		if equalFold(t.Name, table) {
			return t.Columns
		}
	}
	return nil
}

// AllColumns returns the de-duplicated union of every table's columns.
func (s *Schema) AllColumns() []string {
	if s == nil {
		return nil
	}
	seen := make(map[string]struct{})
	for _, t := range s.Tables {
		for _, c := range t.Columns {
			seen[c] = struct{}{}
		}
	}
	out := make([]string, 0, len(seen))
	for c := range seen {
		out = append(out, c)
	}
	sort.Strings(out)
	return out
}

func quoteIdent(name string) string {
	// PRAGMA table_info doesn't accept parameter binding so we have to quote
	// manually. SQLite uses doubled "" as an escape inside identifiers.
	q := make([]byte, 0, len(name)+2)
	q = append(q, '"')
	for i := 0; i < len(name); i++ {
		if name[i] == '"' {
			q = append(q, '"', '"')
		} else {
			q = append(q, name[i])
		}
	}
	q = append(q, '"')
	return string(q)
}

func equalFold(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		ca, cb := a[i], b[i]
		if ca >= 'A' && ca <= 'Z' {
			ca += 'a' - 'A'
		}
		if cb >= 'A' && cb <= 'Z' {
			cb += 'a' - 'A'
		}
		if ca != cb {
			return false
		}
	}
	return true
}
