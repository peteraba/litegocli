package app

import (
	"reflect"
	"strings"
	"testing"
)

func TestSplitStatements(t *testing.T) {
	in := "SELECT 1; SELECT '; not a delimiter'; -- trailing comment\nSELECT 3"
	got := splitStatements(in)
	want := []string{
		"SELECT 1",
		" SELECT '; not a delimiter'",
		" -- trailing comment\nSELECT 3",
	}
	if !reflect.DeepEqual(got, want) {
		for i := range got {
			t.Logf("got[%d] = %q", i, got[i])
		}
		t.Fatalf("splitStatements mismatch:\n got:  %#v\n want: %#v", got, want)
	}
}

func TestSplitStatementsHandlesBlockComments(t *testing.T) {
	in := "/* hi ; not a delim */ SELECT 1; SELECT 2"
	got := splitStatements(in)
	if len(got) != 2 {
		t.Fatalf("got %d statements, want 2: %#v", len(got), got)
	}
	if !strings.Contains(got[0], "SELECT 1") {
		t.Errorf("first statement = %q, want it to contain SELECT 1", got[0])
	}
}
