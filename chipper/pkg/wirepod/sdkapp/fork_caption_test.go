package sdkapp

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCaptionArgs(t *testing.T) {
	for _, c := range []struct {
		q      string
		ms     int
		hasErr bool
	}{
		{"text=Tere", captionMsDefault, false},
		{"heard=Mis%20kell%20on%3F&text=Kell%20on%20seitse&ms=30000", 30000, false},
		{"heard=only", 0, true},
		{"text=x&ms=0", 0, true},
		{"text=x&ms=30001", 0, true},
		{"text=x&ms=abc", 0, true},
		{"text=" + strings.Repeat("õ", 600), 0, true},
	} {
		_, _, ms, err := captionArgs(httptest.NewRequest("GET", "/api-sdk/fork_caption?"+c.q, nil))
		if (err != nil) != c.hasErr || ms != c.ms {
			t.Errorf("%.40s: ms=%d err=%v, want ms=%d err=%v", c.q, ms, err, c.ms, c.hasErr)
		}
	}
}

// Empty text is refused with 400 before any robot lookup.
func TestForkCaptionEmpty400(t *testing.T) {
	w := httptest.NewRecorder()
	forkCaption(w, httptest.NewRequest("GET", "/api-sdk/fork_caption?serial=x", nil))
	if w.Code != http.StatusBadRequest || !strings.HasPrefix(w.Body.String(), "error: text") {
		t.Fatalf("code %d body %q, want 400 error: text…", w.Code, w.Body.String())
	}
}
