package repl

import (
	"reflect"
	"testing"
)

func TestClassify(t *testing.T) {
	cases := []struct {
		text string
		want completionKind
	}{
		{"SELECT * FROM ", kindTable},
		{"select * from users where ", kindColumn},
		{"INSERT INTO ", kindTable},
		{"update ", kindTable},
		{`\f `, kindFavorite},
		{`\fd `, kindFavorite},
		{"", kindKeyword},
		{"select id, name from users", kindColumn},
	}
	for _, tc := range cases {
		got := classify(tc.text).kind
		if got != tc.want {
			t.Errorf("classify(%q).kind = %d, want %d", tc.text, got, tc.want)
		}
	}
}

func TestExtractTables(t *testing.T) {
	cases := []struct {
		text string
		want []string
	}{
		{"select * from users", []string{"users"}},
		{"select * from users u join orders o on o.uid = u.id", []string{"users", "orders"}},
		{"update accounts set balance = 0", []string{"accounts"}},
		{"insert into events values (1)", []string{"events"}},
		{"with cte as (select 1) select * from cte", []string{"cte"}},
	}
	for _, tc := range cases {
		got := extractTables(tc.text)
		if !reflect.DeepEqual(got, tc.want) {
			t.Errorf("extractTables(%q) = %v, want %v", tc.text, got, tc.want)
		}
	}
}

func TestEndsStatement(t *testing.T) {
	if !endsStatement("select 1;") {
		t.Error("expected semicolon to terminate statement")
	}
	if !endsStatement(`select 1\G`) {
		t.Error("expected \\G to terminate statement")
	}
	if endsStatement("select 1") {
		t.Error("expected bare select to NOT terminate statement")
	}
}
