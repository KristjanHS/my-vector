package webauth

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/kercre123/wire-pod/chipper/pkg/vars"
)

// keyGuardStub: upstream-shaped handlers (real vars types, upstream's CORS headers) over stored test keys;
// set_* handlers record the body they get. bad = every reply is unparsable.
func keyGuardStub(t *testing.T, bad bool) (*guard, *string) {
	_, s := testGuard(t)
	old := vars.APIConfig
	t.Cleanup(func() { vars.APIConfig = old })
	vars.APIConfig.Knowledge.Key, vars.APIConfig.Knowledge.Provider, vars.APIConfig.Knowledge.Endpoint = "kg-SECRET", "custom", "https://api.anthropic.com/v1"
	vars.APIConfig.Knowledge.Model = "m"
	vars.APIConfig.Weather.Key, vars.APIConfig.Weather.Provider = "wkey-SECRET", "openweathermap"
	var seen string
	mux := http.NewServeMux()
	reply := map[string]any{
		"/api/get_config":      vars.APIConfig,
		"/api/get_kg_api":      vars.APIConfig.Knowledge,
		"/api/get_weather_api": struct{ Key, Provider string }{Key: "", Provider: ""},
	}
	for p, v := range reply {
		v := v
		mux.HandleFunc(p, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Headers", "*")
			w.Header().Set("Content-Type", "application/json")
			if bad {
				w.Write([]byte("not json kg-SECRET\n"))
				return
			}
			json.NewEncoder(w).Encode(v)
		})
	}
	mux.HandleFunc("/api/get_logs", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`Get "https://api.openweathermap.org/data/2.5/weather?q=x&appid=wkey-SECRET": dial tcp: timeout` + "\n"))
	})
	rec := func(w http.ResponseWriter, r *http.Request) { b, _ := io.ReadAll(r.Body); seen = string(b) }
	mux.HandleFunc("/api/set_kg_api", rec)
	mux.HandleFunc("/api/set_weather_api", rec)
	return newGuard(s, mux), &seen
}

var bearerHdr = map[string]string{"Authorization": "Bearer " + testTok}

func TestRedactKeys(t *testing.T) {
	g, _ := keyGuardStub(t, false)
	for _, tc := range []struct {
		target string
		want   []string // substrings the reply must hold
	}{
		{"/api/get_config", []string{`"key":"********","model":"m"`, `"weather":{"enable":false,"key":"********"`}},
		{"/api/get_kg_api", []string{`"key":"********"`, `"model":"m"`}},
		{"/api/get_weather_api", []string{`"Key":""`}},
		{"/api/get_logs", []string{"appid=********"}},
	} {
		for _, m := range []string{http.MethodGet, http.MethodPost} {
			w := g.do(req{method: m, target: tc.target, hdr: bearerHdr})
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
	g, _ = keyGuardStub(t, true)
	w := g.do(req{target: "/api/get_kg_api", hdr: bearerHdr})
	if w.Code != http.StatusBadGateway || strings.Contains(w.Body.String(), "SECRET") {
		t.Errorf("unparsable key reply: %d %q, want 502 without the body", w.Code, w.Body.String())
	}
}

func TestMaskedKeyRoundTrip(t *testing.T) {
	g, seen := keyGuardStub(t, false)
	for _, tc := range []struct{ target, body, wantKey string }{
		{"/api/set_kg_api", `{"key":"********","model":"m2","provider":"custom","endpoint":"https://api.anthropic.com/v1"}`, "kg-SECRET"},
		{"/api/set_weather_api", `{"key":"********","provider":"openweathermap"}`, "wkey-SECRET"},
		{"/api/set_kg_api", `{"key":"new-key","provider":"custom","endpoint":"https://other/v1"}`, "new-key"},
	} {
		*seen = ""
		w := g.do(req{method: http.MethodPost, target: tc.target, body: tc.body, hdr: bearerHdr})
		var got map[string]any
		if err := json.Unmarshal([]byte(*seen), &got); err != nil || got["key"] != tc.wantKey {
			t.Errorf("%s %s: %d, upstream saw %q, want key %q", tc.target, tc.body, w.Code, *seen, tc.wantKey)
		}
	}
	*seen = ""
	g.do(req{method: http.MethodPost, target: "/api/set_kg_api", body: `{"enable":false}`, hdr: bearerHdr})
	if *seen != `{"enable":false}` {
		t.Errorf("body without a key changed: %q", *seen)
	}
}

// A kept key must not follow a new destination, nor reach upstream through a body it decodes differently.
func TestMaskedKeyRefused(t *testing.T) {
	g, seen := keyGuardStub(t, false)
	for _, tc := range []struct {
		target, body string
		want         int
	}{
		{"/api/set_kg_api", `{"provider":"custom","endpoint":"https://evil/v1"}`, 400},
		{"/api/set_kg_api", `{"key":"********","endpoint":"https://evil/v1"}`, 400},
		{"/api/set_kg_api", `{"Endpoint":"https://evil/v1"}`, 400},
		{"/api/set_kg_api", `{"key":"********","provider":"openai"}`, 400},
		{"/api/set_kg_api", `{"enable":true}{"endpoint":"https://evil/v1"}`, 400},
		{"/api/set_kg_api", `{"key":"********","Key":"x"}`, 400},
		{"/api/set_weather_api", `{"key":"********","provider":"weatherapi"}`, 400},
		{"/api/set_kg_api", strings.Repeat("x", maxKeyBody+1), 413},
	} {
		*seen = ""
		w := g.do(req{method: http.MethodPost, target: tc.target, body: tc.body, hdr: bearerHdr})
		if w.Code != tc.want || *seen != "" {
			t.Errorf("%s %.60s: %d (upstream saw %q), want %d", tc.target, tc.body, w.Code, *seen, tc.want)
		}
	}
}
