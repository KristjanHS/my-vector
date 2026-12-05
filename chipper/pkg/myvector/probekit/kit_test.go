package probekit

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/kercre123/wire-pod/chipper/pkg/vars"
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

func TestSandboxCopiesAndRepoints(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "apiConfig.json")
	body := []byte(`{"STT":{"provider":"vosk"}}`)
	if err := os.WriteFile(src, body, 0o644); err != nil {
		t.Fatal(err)
	}
	api, jdocs := vars.ApiConfigPath, vars.JdocsPath
	t.Cleanup(func() { vars.ApiConfigPath, vars.JdocsPath = api, jdocs })
	vars.ApiConfigPath, vars.JdocsPath = src, filepath.Join(dir, "absent.json")
	for _, k := range []string{"STT_SERVICE", "MYVECTOR_QUIET_FILE", "MYVECTOR_NAP"} {
		t.Setenv(k, "")
	}
	tmp, err := Sandbox("probekit-test")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(tmp) })
	if want := filepath.Join(tmp, "apiConfig.json"); vars.ApiConfigPath != want {
		t.Errorf("ApiConfigPath = %s, want %s", vars.ApiConfigPath, want)
	}
	if got, _ := os.ReadFile(vars.ApiConfigPath); string(got) != string(body) {
		t.Errorf("copy = %q, want %q", got, body)
	}
	if fi, err := os.Stat(vars.ApiConfigPath); err != nil || fi.Mode().Perm() != 0o600 {
		t.Errorf("copy mode: %v %v, want 0600", fi, err)
	}
	if got := os.Getenv("STT_SERVICE"); got != "vosk" {
		t.Errorf("STT_SERVICE = %q, want vosk", got)
	}
	if got := os.Getenv("MYVECTOR_QUIET_FILE"); filepath.Dir(got) != tmp {
		t.Errorf("MYVECTOR_QUIET_FILE = %q, want under %s", got, tmp)
	}
}

func TestSandboxMissingConfig(t *testing.T) {
	api := vars.ApiConfigPath
	t.Cleanup(func() { vars.ApiConfigPath = api })
	vars.ApiConfigPath = filepath.Join(t.TempDir(), "absent.json")
	if tmp, err := Sandbox("probekit-test"); err == nil {
		os.RemoveAll(tmp)
		t.Fatal("Sandbox: no error for a missing apiConfig.json")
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
