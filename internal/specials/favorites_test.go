package specials

import (
	"strings"
	"testing"
)

func TestSubstitute(t *testing.T) {
	cases := []struct {
		name    string
		query   string
		args    []string
		want    string
		wantErr string
	}{
		{
			name:  "no placeholders",
			query: "select * from users",
			args:  nil,
			want:  "select * from users",
		},
		{
			name:  "single argument",
			query: "select * from users where name = '$1'",
			args:  []string{"Alice"},
			want:  "select * from users where name = 'Alice'",
		},
		{
			name:  "multiple arguments",
			query: "select * from $1 where $2 = $3",
			args:  []string{"users", "id", "1"},
			want:  "select * from users where id = 1",
		},
		{
			name:    "missing argument",
			query:   "select * from users where id = $1 and name = '$2'",
			args:    []string{"42"},
			want:    "select * from users where id = 42 and name = ''",
			wantErr: "missing argument(s): $2",
		},
		{
			name:  "repeated placeholder",
			query: "select $1 from $1",
			args:  []string{"foo"},
			want:  "select foo from foo",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Substitute(tc.query, tc.args)
			if got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
			if (err != nil) != (tc.wantErr != "") {
				t.Fatalf("err = %v, want %q", err, tc.wantErr)
			}
			if tc.wantErr != "" && !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("err = %v, want substring %q", err, tc.wantErr)
			}
		})
	}
}

func TestTokenize(t *testing.T) {
	cases := []struct {
		in   string
		want []string
	}{
		{`\fs greet select 1`, []string{`\fs`, "greet", "select", "1"}},
		{`\fs greet "hello world"`, []string{`\fs`, "greet", "hello world"}},
		{`\f user_by_name 'Skelly McDermott'`, []string{`\f`, "user_by_name", "Skelly McDermott"}},
		{`  pager   less -SRXF  `, []string{"pager", "less", "-SRXF"}},
	}
	for _, tc := range cases {
		got := tokenize(tc.in)
		if len(got) != len(tc.want) {
			t.Fatalf("tokenize(%q) = %v, want %v", tc.in, got, tc.want)
		}
		for i := range got {
			if got[i] != tc.want[i] {
				t.Errorf("tokenize(%q)[%d] = %q, want %q", tc.in, i, got[i], tc.want[i])
			}
		}
	}
}

func TestLooksLikeBareSpecial(t *testing.T) {
	if !looksLikeBareSpecial("pager") {
		t.Error("expected 'pager' to be a bare special")
	}
	if !looksLikeBareSpecial("nopager") {
		t.Error("expected 'nopager' to be a bare special")
	}
	if !looksLikeBareSpecial("exit") {
		t.Error("expected 'exit' to be a bare special")
	}
	if looksLikeBareSpecial("select * from users") {
		t.Error("'select * from users' should not be a bare special")
	}
	if !looksLikeBareSpecial("pager less -SRXF") {
		t.Error("'pager less -SRXF' should be a bare special")
	}
}
