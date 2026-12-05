package fui

import (
	"os"
	"strings"
	"testing"
)

// TestReferenceTableCoversEveryType guards the acceptance table: every
// type the reference FluentUI module registers has exactly one row.
func TestReferenceTableCoversEveryType(t *testing.T) {
	data, err := os.ReadFile("docs/reference-types.txt")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			want[line] = true
		}
	}
	seen := map[string]bool{}
	for _, row := range ReferenceComponents {
		if !want[row.Reference] {
			t.Errorf("%s is not a type of the reference module", row.Reference)
		}
		if seen[row.Reference] {
			t.Errorf("%s is mapped twice", row.Reference)
		}
		seen[row.Reference] = true
		if row.Status != ReferencePlanned && row.Go == "" {
			t.Errorf("%s has no Go symbol", row.Reference)
		}
		if row.Status == ReferenceInternal && row.Note == "" {
			t.Errorf("%s is internal without a note", row.Reference)
		}
	}
	for name := range want {
		if !seen[name] {
			t.Errorf("%s is missing from ReferenceComponents", name)
		}
	}
}
