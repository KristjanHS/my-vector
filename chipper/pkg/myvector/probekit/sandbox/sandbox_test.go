package sandbox

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/kercre123/wire-pod/chipper/pkg/myvector/lang"
	"github.com/kercre123/wire-pod/chipper/pkg/myvector/memory"
	"github.com/kercre123/wire-pod/chipper/pkg/myvector/prompt"
	"github.com/kercre123/wire-pod/chipper/pkg/vars"
)

func TestSandboxCopiesAndRepoints(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "apiConfig.json")
	body := []byte(`{"STT":{"provider":"vosk"}}`)
	if err := os.WriteFile(src, body, 0o644); err != nil {
		t.Fatal(err)
	}
	api, jdocs := vars.ApiConfigPath, vars.JdocsPath
	t.Cleanup(func() { vars.ApiConfigPath, vars.JdocsPath = api, jdocs })
	vars.ApiConfigPath, vars.JdocsPath = src, filepath.Join(dir, "jdocs-src.json")
	for _, k := range []string{"STT_SERVICE", "MYVECTOR_QUIET_FILE", "MYVECTOR_NAP"} {
		t.Setenv(k, "")
	}
	// vars' inits make lang/prompt/memory.Path follow ApiConfigPath, so these land in dir; distinct bodies
	// catch a source read after the repoint (it finds no file in tmp, so nothing is copied).
	srcs := map[string]func() string{
		"lang":   lang.Path,
		"prompt": prompt.Path,
		"memory": memory.Path,
		"jdocs":  func() string { return vars.JdocsPath },
	}
	for k, p := range srcs {
		if filepath.Dir(p()) != dir {
			t.Fatalf("%s source %s not under %s", k, p(), dir)
		}
		if err := os.WriteFile(p(), []byte(k+" body"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	tmp, err := Sandbox("probekit-test")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(tmp) })
	if want := filepath.Join(tmp, "apiConfig.json"); vars.ApiConfigPath != want {
		t.Errorf("ApiConfigPath = %s, want %s", vars.ApiConfigPath, want)
	}
	if want := filepath.Join(tmp, "jdocs.json"); vars.JdocsPath != want {
		t.Errorf("JdocsPath = %s, want %s", vars.JdocsPath, want)
	}
	if got, _ := os.ReadFile(vars.ApiConfigPath); string(got) != string(body) {
		t.Errorf("copy = %q, want %q", got, body)
	}
	for k, p := range srcs {
		if filepath.Dir(p()) != tmp {
			t.Errorf("%s path %s, want under %s", k, p(), tmp)
		}
		if got, err := os.ReadFile(p()); string(got) != k+" body" {
			t.Errorf("%s copy = %q (%v), want %q", k, got, err, k+" body")
		}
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
