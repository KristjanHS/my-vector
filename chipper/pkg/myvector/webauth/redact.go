package webauth

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/kercre123/wire-pod/chipper/pkg/vars"
)

// MaskedKey replaces every stored API key in a reply; a set_* body carrying it keeps the stored key (DK=B).
const MaskedKey = "********"

const maxKeyBody = 1 << 20

// redactPaths: the JSON paths of the keys each reply holds. Upstream's apiHandler matches the path exactly, any method.
var redactPaths = map[string][][]string{
	"/api/get_config":      {{"weather", "key"}, {"knowledge", "key"}},
	"/api/get_kg_api":      {{"key"}},
	"/api/get_weather_api": {{"key"}},
}

// scrubPaths: replies where upstream may have logged a key (weather's url.Error carries &appid=<key>).
var scrubPaths = map[string]bool{"/api/get_logs": true, "/api/get_debug_logs": true}

// keySlot: a set_* endpoint's stored key and the fields that decide where it is sent.
type keySlot struct {
	key   func() string
	dest  func() map[string]string
	merge bool // upstream decodes into the stored struct, so an absent "key" keeps it
}

var storedKey = map[string]keySlot{
	"/api/set_kg_api": {
		key: func() string { return vars.APIConfig.Knowledge.Key },
		dest: func() map[string]string {
			return map[string]string{"provider": vars.APIConfig.Knowledge.Provider, "endpoint": vars.APIConfig.Knowledge.Endpoint}
		},
		merge: true,
	},
	"/api/set_weather_api": {
		key:  func() string { return vars.APIConfig.Weather.Key },
		dest: func() map[string]string { return map[string]string{"provider": vars.APIConfig.Weather.Provider} },
	},
}

// keyGuard runs next with masked replies and unmasked set_* bodies.
func keyGuard(w http.ResponseWriter, r *http.Request, next http.Handler) {
	if slot, ok := storedKey[r.URL.Path]; ok && !unmaskBody(w, r, slot) {
		return
	}
	paths, masked := redactPaths[r.URL.Path]
	if !masked && !scrubPaths[r.URL.Path] {
		next.ServeHTTP(w, r)
		return
	}
	b := &bufResp{hdr: w.Header()}
	next.ServeHTTP(b, r)
	out := b.body.Bytes()
	if masked {
		var err error
		if out, err = maskJSON(out, paths); err != nil {
			logln("webauth: key redaction failed on", r.URL.Path, "—", err)
			http.Error(w, "key redaction failed", http.StatusBadGateway)
			return
		}
	}
	for _, k := range []string{vars.APIConfig.Knowledge.Key, vars.APIConfig.Weather.Key} {
		if k != "" {
			out = bytes.ReplaceAll(out, []byte(k), []byte(MaskedKey))
		}
	}
	w.Header().Del("Content-Length")
	if b.code == 0 {
		b.code = http.StatusOK
	}
	w.WriteHeader(b.code)
	w.Write(out)
}

// unmaskBody swaps "key": MaskedKey for the stored key, and refuses a body that would send a kept key to a new
// provider/endpoint or that upstream's case-insensitive, first-object decoder could read differently.
func unmaskBody(w http.ResponseWriter, r *http.Request, slot keySlot) bool {
	body, err := io.ReadAll(io.LimitReader(r.Body, maxKeyBody+1))
	if err != nil || len(body) > maxKeyBody {
		http.Error(w, "request body too large or unreadable", http.StatusRequestEntityTooLarge)
		return false
	}
	var m map[string]json.RawMessage
	if json.Unmarshal(body, &m) != nil {
		http.Error(w, "request body must be one JSON object", http.StatusBadRequest)
		return false
	}
	keys := fieldsNamed(m, "key")
	if len(keys) > 1 {
		http.Error(w, "duplicate key field", http.StatusBadRequest)
		return false
	}
	var k string
	masked := len(keys) == 1 && json.Unmarshal(m[keys[0]], &k) == nil && k == MaskedKey
	if stored := slot.key(); stored != "" && (masked || (len(keys) == 0 && slot.merge)) {
		for name, cur := range slot.dest() {
			for _, f := range fieldsNamed(m, name) {
				var v string
				if json.Unmarshal(m[f], &v) != nil || (v != "" && v != cur) {
					http.Error(w, "re-enter the API key to change "+name, http.StatusBadRequest)
					return false
				}
			}
		}
	}
	if masked {
		m[keys[0]], _ = json.Marshal(slot.key())
		body, _ = json.Marshal(m)
	}
	r.Body = io.NopCloser(bytes.NewReader(body))
	r.ContentLength = int64(len(body))
	r.Header.Del("Content-Length")
	return true
}

// fieldsNamed: the members encoding/json would decode into a field tagged name (it matches case-insensitively).
func fieldsNamed(m map[string]json.RawMessage, name string) []string {
	var out []string
	for f := range m {
		if strings.EqualFold(f, name) {
			out = append(out, f)
		}
	}
	return out
}

// maskJSON sets every non-empty string at paths to MaskedKey; a reply that is not a JSON object is an error (fail closed).
func maskJSON(body []byte, paths [][]string) ([]byte, error) {
	var m map[string]json.RawMessage
	if err := json.Unmarshal(body, &m); err != nil {
		return nil, err
	}
	for _, p := range paths {
		if err := maskAt(m, p); err != nil {
			return nil, err
		}
	}
	out, err := json.Marshal(m)
	return append(out, '\n'), err
}

func maskAt(m map[string]json.RawMessage, p []string) error {
	raw, ok := m[p[0]]
	if !ok || string(raw) == "null" {
		return nil
	}
	if len(p) == 1 {
		var s string
		if err := json.Unmarshal(raw, &s); err != nil {
			return errors.New(p[0] + " is not a string")
		}
		if s != "" {
			m[p[0]], _ = json.Marshal(MaskedKey)
		}
		return nil
	}
	var sub map[string]json.RawMessage
	if err := json.Unmarshal(raw, &sub); err != nil {
		return err
	}
	if err := maskAt(sub, p[1:]); err != nil {
		return err
	}
	b, err := json.Marshal(sub)
	m[p[0]] = b
	return err
}

// bufResp holds a reply until its keys are masked; headers go to the real writer's map.
type bufResp struct {
	hdr  http.Header
	code int
	body bytes.Buffer
}

func (b *bufResp) Header() http.Header { return b.hdr }

func (b *bufResp) WriteHeader(code int) {
	if b.code == 0 {
		b.code = code
	}
}

func (b *bufResp) Write(p []byte) (int, error) {
	b.WriteHeader(http.StatusOK)
	return b.body.Write(p)
}
