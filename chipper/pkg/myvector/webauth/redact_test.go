package webauth

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/kercre123/wire-pod/chipper/pkg/vars"
)

// keyGuardStub: upstream-shaped key replies and set_* handlers that record the body they decode.
func keyGuardStub(t *testing.T) (*guard, *string) {
	_, s := testGuard(t)
	var seen string
	mux := http.NewServeMux()
	reply := map[string]string{
		"/api/get_config":      `{"weather":{"enable":true,"key":"wkey-SECRET","provider":"x"},"knowledge":{"key":"kg-SECRET","model":"m","top_p":1},"server":{"port":"443"}}`,
		"/api/get_kg_api":      `{"key":"kg-SECRET","model":"m"}`,
		"/api/get_weather_api": `{"enable":false,"key":"","provider":""}`,
		"/api/get_kg_bad":      `not json kg-SECRET`,
	}
	for p, body := range reply {
		body := body
		mux.HandleFunc(p, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(body + "\n"))
		})
	}
	rec := func(w http.ResponseWriter, r *http.Request) { b, _ := io.ReadAll(r.Body); seen = string(b) }
	mux.HandleFunc("/api/set_kg_api", rec)
	mux.HandleFunc("/api/set_weather_api", rec)
	return newGuard(s, mux), &seen
}

func TestRedactKeys(t *testing.T) {
	g, _ := keyGuardStub(t)
	redactPaths["/api/get_kg_bad"] = [][]string{{"key"}}
	t.Cleanup(func() { delete(redactPaths, "/api/get_kg_bad") })
	auth := map[string]string{"Authorization": "Bearer " + testTok}
	for _, tc := range []struct {
		target string
		want   []string // substrings the reply must hold
	}{
		{"/api/get_config", []string{`"knowledge":{"key":"********"`, `"weather":{"enable":true,"key":"********"`, `"model":"m"`, `"port":"443"`}},
		{"/api/get_kg_api", []string{`"key":"********"`, `"model":"m"`}},
		{"/api/get_weather_api", []string{`"key":""`}},
	} {
		for _, m := range []string{http.MethodGet, http.MethodPost} {
			w := g.do(req{method: m, target: tc.target, hdr: auth})
			body := w.Body.String()
			if w.Code != 200 || strings.Contains(body, "SECRET") {
				t.Errorf("%s %s: %d leaks a key: %s", m, tc.target, w.Code, body)
			}
			for _, s := range tc.want {
				if !strings.Contains(body, s) {
					t.Errorf("%s %s: reply lacks %s: %s", m, tc.target, s, body)
				}
			}
			if w.Header().Get("Access-Control-Allow-Origin") != "" {
				t.Errorf("%s %s: masked reply keeps CORS", m, tc.target)
			}
		}
	}
	w := g.do(req{target: "/api/get_kg_bad", hdr: auth})
	if w.Code != http.StatusBadGateway || strings.Contains(w.Body.String(), "SECRET") {
		t.Errorf("unparsable key reply: %d %q, want 502 without the body", w.Code, w.Body.String())
	}
}

func TestMaskedKeyRoundTrip(t *testing.T) {
	g, seen := keyGuardStub(t)
	old := vars.APIConfig
	t.Cleanup(func() { vars.APIConfig = old })
	vars.APIConfig.Knowledge.Key, vars.APIConfig.Weather.Key = "kg-SECRET", "wkey-SECRET"
	auth := map[string]string{"Authorization": "Bearer " + testTok}
	for _, tc := range []struct{ target, body, wantKey string }{
		{"/api/set_kg_api", `{"key":"********","model":"m2"}`, "kg-SECRET"},
		{"/api/set_weather_api", `{"key":"********","provider":"p"}`, "wkey-SECRET"},
		{"/api/set_kg_api", `{"key":"new-key","model":"m2"}`, "new-key"},
	} {
		g.do(req{method: http.MethodPost, target: tc.target, body: tc.body, hdr: auth})
		var got map[string]any
		if err := json.Unmarshal([]byte(*seen), &got); err != nil || got["key"] != tc.wantKey {
			t.Errorf("%s %s: upstream saw %q, want key %q", tc.target, tc.body, *seen, tc.wantKey)
		}
	}
	g.do(req{method: http.MethodPost, target: "/api/set_kg_api", body: `{"enable":false}`, hdr: auth})
	if *seen != `{"enable":false}` {
		t.Errorf("body without a key changed: %q", *seen)
	}
	w := g.do(req{method: http.MethodPost, target: "/api/set_kg_api", body: strings.Repeat("x", maxKeyBody+1), hdr: auth})
	if w.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("oversized set body: %d, want 413", w.Code)
	}
}
