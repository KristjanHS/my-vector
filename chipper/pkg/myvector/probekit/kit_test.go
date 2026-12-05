package probekit

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestMedianCopies(t *testing.T) {
	xs := []time.Duration{3, 1, 2, 4}
	if got := Median(xs); got != 3 {
		t.Errorf("Median = %d, want 3", got)
	}
	if !slices.Equal(xs, []time.Duration{3, 1, 2, 4}) {
		t.Errorf("Median reordered its argument: %v", xs)
	}
	if got := Median([]int64(nil)); got != 0 {
		t.Errorf("Median(nil) = %d, want 0", got)
	}
}

// TestHelperFamiliesLiveHere fails when a probe's main.go declares its own copy of a probekit helper.
func TestHelperFamiliesLiveHere(t *testing.T) {
	family := []string{"die", "median", "copyFile"}
	files, err := filepath.Glob("../*/main.go")
	if err != nil || len(files) < 5 {
		t.Fatalf("probe mains: %d found, err %v", len(files), err)
	}
	for _, f := range files {
		parsed, err := parser.ParseFile(token.NewFileSet(), f, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range parsed.Decls {
			if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv == nil && slices.Contains(family, fn.Name.Name) {
				t.Errorf("%s declares %s: use probekit", f, fn.Name.Name)
			}
		}
	}
}
