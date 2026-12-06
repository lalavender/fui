package fui

import "testing"

// TestOfficialTableIsWellFormed checks the official catalog table before
// its rows are implemented: unique names, known sources, a Go symbol each.
func TestOfficialTableIsWellFormed(t *testing.T) {
	seen := map[string]bool{}
	for _, row := range OfficialComponents {
		if row.Name == "" || row.Go == "" {
			t.Errorf("a row lacks a name or Go symbol: %+v", row)
		}
		if seen[row.Name] {
			t.Errorf("%s appears twice", row.Name)
		}
		seen[row.Name] = true
		switch row.Source {
		case OfficialV9, OfficialV8, OfficialWeb, OfficialWinUI:
		default:
			t.Errorf("%s has an unknown source %q", row.Name, row.Source)
		}
	}
}

// TestOfficialSymbolsExist checks every row marked done names a symbol in
// the component registry.
func TestOfficialSymbolsExist(t *testing.T) {
	for _, row := range OfficialComponents {
		if !row.Done {
			continue
		}
		if v, ok := ComponentRegistry[row.Go]; !ok || v == nil {
			t.Errorf("%s maps to %s, which is not registered", row.Name, row.Go)
		}
	}
}

// TestOfficialCatalogIsComplete is the acceptance predicate: every row is
// implemented.
func TestOfficialCatalogIsComplete(t *testing.T) {
	for _, row := range OfficialComponents {
		if !row.Done {
			t.Errorf("%s (%s) is not implemented yet", row.Name, row.Go)
		}
	}
}
