// Package webkit holds what the fork's settings pages share: the JSON POST decoder and the page handler.
package webkit

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"mime"
	"net/http"
)

// Decode reads an application/json POST body of at most max bytes into v and runs valid on it; on failure it has
// written the error. The JSON-only body makes a cross-site form post fail its CORS preflight.
func Decode(w http.ResponseWriter, r *http.Request, v any, max int64, valid func() error) bool {
	if mt, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); mt != "application/json" {
		http.Error(w, "Content-Type must be application/json", http.StatusUnsupportedMediaType)
		return false
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, max))
	dec.DisallowUnknownFields()
	err := dec.Decode(v)
	if err == nil {
		err = valid()
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return false
	}
	return true
}

// Page serves html uncached.
func Page(html []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(html)
	}
}

//go:embed base.css
var baseCSS []byte

// basePlaceholder is the line a page's <style> opens with; Styled swaps it for base.css.
const basePlaceholder = "    /*webkit:base*/\n"

// Styled is html with the shared base.css in place of its placeholder (no extra route for webauth to exempt).
func Styled(html []byte) []byte {
	return bytes.Replace(html, []byte(basePlaceholder), baseCSS, 1)
}
