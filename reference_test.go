package fui

import (
	"os"
	"strings"
	"testing"
)

// TestReferenceTableCoversEveryType guards the component table: every
// type listed in docs/reference-types.txt has exactly one row.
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
			t.Errorf("%s is not listed in docs/reference-types.txt", row.Reference)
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

// TestComponentTableMatchesDoc keeps docs/REFERENCE.md equal to what the
// package renders, so the file never drifts from the code. Regenerate it
// with:
//
//	go run ./cmd/reference-doc > docs/REFERENCE.md
func TestComponentTableMatchesDoc(t *testing.T) {
	data, err := os.ReadFile("docs/REFERENCE.md")
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != ComponentTable() {
		t.Fatal("docs/REFERENCE.md is stale: run go run ./cmd/reference-doc > docs/REFERENCE.md")
	}
}

// TestReferenceSymbolsExist checks every row marked implemented names a
// symbol the registry holds, so the component table cannot drift from the
// code.
func TestReferenceSymbolsExist(t *testing.T) {
	for _, row := range ReferenceComponents {
		if row.Status != ReferenceImplemented {
			continue
		}
		v, ok := ComponentRegistry[row.Go]
		if !ok || v == nil {
			t.Errorf("%s maps to %s, which is not registered", row.Reference, row.Go)
		}
	}
}

// TestReferencePortIsComplete is the acceptance predicate: the component
// table has no planned row left.
func TestReferencePortIsComplete(t *testing.T) {
	for _, row := range ReferenceComponents {
		if row.Status == ReferencePlanned {
			t.Errorf("%s (%s) is still planned", row.Reference, row.Go)
		}
		if row.Status == ReferenceEquivalent && row.Note == "" {
			t.Errorf("%s is equivalent to %s with no note", row.Reference, row.Go)
		}
	}
}
