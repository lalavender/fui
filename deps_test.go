package fui

import (
	"encoding/json"
	"os/exec"
	"regexp"
	"strings"
	"testing"
)

// TestGoModUsesReleasedModules keeps the module buildable outside this
// checkout: no replace onto a filesystem path, and the toolkit pinned to a
// tagged release rather than a commit.
func TestGoModUsesReleasedModules(t *testing.T) {
	out, err := exec.Command("go", "mod", "edit", "-json").Output()
	if err != nil {
		t.Fatalf("go mod edit -json: %v", err)
	}
	var mod struct {
		Require []struct {
			Path, Version string
			Indirect      bool
		}
		Replace []struct {
			Old, New struct{ Path, Version string }
		}
	}
	if err := json.Unmarshal(out, &mod); err != nil {
		t.Fatal(err)
	}

	for _, r := range mod.Replace {
		if strings.HasPrefix(r.New.Path, ".") || strings.HasPrefix(r.New.Path, "/") {
			t.Errorf("%s is replaced with the local path %s; commit a released version and put the sibling checkout in go.work instead", r.Old.Path, r.New.Path)
		}
	}

	release := regexp.MustCompile(`^v\d+\.\d+\.\d+$`)
	for _, r := range mod.Require {
		if r.Indirect || r.Path != "github.com/egoist/mygo" {
			continue
		}
		if !release.MatchString(r.Version) {
			t.Errorf("mygo is pinned to %s; commit a tagged release such as v0.11.1", r.Version)
		}
	}
}
