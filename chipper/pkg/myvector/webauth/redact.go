package webauth

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"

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

// storedKey: the key a set_* body carrying MaskedKey keeps.
var storedKey = map[string]func() string{
	"/api/set_kg_api":      func() string { return vars.APIConfig.Knowledge.Key },
	"/api/set_weather_api": func() string { return vars.APIConfig.Weather.Key },
}

// keyGuard runs next with masked replies and unmasked set_* bodies.
func keyGuard(w http.ResponseWriter, r *http.Request, next http.Handler) {
	if get, ok := storedKey[r.URL.Path]; ok {
		if !unmaskBody(w, r, get()) {
			return
		}
	}
	paths, ok := redactPaths[r.URL.Path]
	if !ok {
		next.ServeHTTP(w, r)
		return
	}
	b := &bufResp{hdr: w.Header()}
	next.ServeHTTP(b, r)
	out, err := maskJSON(b.body.Bytes(), paths)
	if err != nil {
		logln("webauth: key redaction failed on", r.URL.Path, "—", err)
		http.Error(w, "key redaction failed", http.StatusBadGateway)
		return
	}
	w.Header().Del("Content-Length")
	if b.code == 0 {
		b.code = http.StatusOK
	}
	w.WriteHeader(b.code)
	w.Write(out)
}

// unmaskBody swaps a top-level "key": MaskedKey for the stored key. A body that is not a JSON object passes as is.
func unmaskBody(w http.ResponseWriter, r *http.Request, key string) bool {
	body, err := io.ReadAll(io.LimitReader(r.Body, maxKeyBody+1))
	if err != nil || len(body) > maxKeyBody {
		http.Error(w, "request body too large or unreadable", http.StatusRequestEntityTooLarge)
		return false
	}
	var m map[string]json.RawMessage
	if json.Unmarshal(body, &m) == nil {
		var k string
		if json.Unmarshal(m["key"], &k) == nil && k == MaskedKey {
			m["key"], _ = json.Marshal(key)
			body, _ = json.Marshal(m)
		}
	}
	r.Body = io.NopCloser(bytes.NewReader(body))
	r.ContentLength = int64(len(body))
	r.Header.Del("Content-Length")
	return true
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
