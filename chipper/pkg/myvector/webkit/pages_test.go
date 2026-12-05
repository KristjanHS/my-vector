package webkit_test

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/kercre123/wire-pod/chipper/pkg/myvector/prompt"
	"github.com/kercre123/wire-pod/chipper/pkg/myvector/voice"
	"github.com/kercre123/wire-pod/chipper/pkg/myvector/wifi"
)

// TestPagesCarryBaseOnce: each served page holds base.css exactly once; no base rule is left in a page's source.
func TestPagesCarryBaseOnce(t *testing.T) {
	b, err := os.ReadFile("base.css")
	if err != nil {
		t.Fatal(err)
	}
	base := string(b)
	var ruleLines []string
	for _, l := range strings.Split(base, "\n") {
		if strings.TrimSpace(l) != "" && strings.TrimSpace(l) != "}" {
			ruleLines = append(ruleLines, l)
		}
	}
	if len(ruleLines) < 40 {
		t.Fatalf("base.css: %d rule lines", len(ruleLines))
	}
	for _, p := range []struct {
		src string
		h   http.HandlerFunc
	}{
		{"../voice/settings.html", voice.PageHandler},
		{"../prompt/prompt.html", prompt.PageHandler},
		{"../wifi/wifi.html", wifi.PageHandler},
	} {
		w := httptest.NewRecorder()
		p.h(w, httptest.NewRequest(http.MethodGet, "/", nil))
		served := w.Body.String()
		if n := strings.Count(served, base); n != 1 {
			t.Errorf("%s: served page holds base.css %d times, want 1", p.src, n)
		}
		if strings.Contains(served, "webkit:base") {
			t.Errorf("%s: served page still has the placeholder", p.src)
		}
		src, err := os.ReadFile(p.src)
		if err != nil {
			t.Fatal(err)
		}
		for _, l := range ruleLines {
			if strings.Contains(string(src), l) {
				t.Errorf("%s still has base rule line %q", p.src, strings.TrimSpace(l))
			}
		}
	}
}
