package probekit

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/kercre123/wire-pod/chipper/pkg/myvector/lang"
	"github.com/kercre123/wire-pod/chipper/pkg/myvector/memory"
	"github.com/kercre123/wire-pod/chipper/pkg/myvector/prompt"
	"github.com/kercre123/wire-pod/chipper/pkg/vars"
)

// AtExit, when set, runs before Die exits: a probe's temp-dir cleanup.
var AtExit func()

// Die prints the message to stderr, runs AtExit and exits with code.
func Die(code int, format string, a ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", a...)
	if AtExit != nil {
		AtExit()
	}
	os.Exit(code)
}

// Median is the upper median of xs (0 when empty); xs is not reordered.
func Median[T cmp.Ordered](xs []T) T {
	if len(xs) == 0 {
		var zero T
		return zero
	}
	s := slices.Clone(xs)
	slices.Sort(s)
	return s[len(s)/2]
}

// Sandbox points vars.ApiConfigPath, lang.Path, prompt.Path, memory.Path, vars.JdocsPath and the quiet lock at
// copies in a new temp dir (its return; the caller removes it), with no nap. Run from chipper/.
func Sandbox(name string) (string, error) {
	src := vars.ApiConfigPath
	b, err := os.ReadFile(src)
	if err != nil {
		return "", fmt.Errorf("%v (run from chipper/)", err)
	}
	var c struct {
		STT struct {
			Service string `json:"provider"`
		} `json:"STT"`
	}
	if err := json.Unmarshal(b, &c); err != nil {
		return "", fmt.Errorf("%s: %v", src, err)
	}
	if os.Getenv("STT_SERVICE") == "" { // as start.sh exports it from source.sh: the file's own provider
		os.Setenv("STT_SERVICE", c.STT.Service)
	}
	tmp, err := os.MkdirTemp("", name)
	if err != nil {
		return "", err
	}
	os.Setenv("MYVECTOR_QUIET_FILE", filepath.Join(tmp, "quiet-until")) // a probed "shut up" never locks the real robot
	os.Setenv("MYVECTOR_NAP", "off")
	promptSrc, memSrc := prompt.Path(), memory.Path()
	langSrc := lang.Path() // beside apiConfig.json (vars/fork_lang.go); follows ApiConfigPath to the copy below
	jdocsSrc := vars.JdocsPath
	vars.ApiConfigPath = filepath.Join(tmp, "apiConfig.json")
	vars.JdocsPath = filepath.Join(tmp, "jdocs.json")
	for _, f := range []struct {
		src, dst string
		must     bool
	}{
		{src, vars.ApiConfigPath, true},
		{langSrc, lang.Path(), false},
		{promptSrc, prompt.Path(), false},
		{memSrc, memory.Path(), false}, // probed turns capture into tmp, never the real episode log
		{jdocsSrc, vars.JdocsPath, false},
	} {
		if err := copyFile(f.src, f.dst, f.must); err != nil {
			os.RemoveAll(tmp)
			return "", err
		}
	}
	return tmp, nil
}

// copyFile copies src to dst (0600: the copies hold keys); a missing src is an error only when must.
func copyFile(src, dst string, must bool) error {
	b, err := os.ReadFile(src)
	if errors.Is(err, os.ErrNotExist) && !must {
		return nil
	}
	if err != nil {
		return err
	}
	return os.WriteFile(dst, b, 0o600)
}
