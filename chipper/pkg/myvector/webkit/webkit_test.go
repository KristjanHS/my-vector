package webkit

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestDecode(t *testing.T) {
	type body struct {
		A string `json:"a"`
	}
	ok := func() error { return nil }
	for _, c := range []struct {
		name, ctype, body string
		valid             func() error
		want              int
	}{
		{"good", "application/json; charset=utf-8", `{"a":"x"}`, ok, http.StatusOK},
		{"wrong content type", "text/plain", `{"a":"x"}`, ok, http.StatusUnsupportedMediaType},
		{"oversized", "application/json", `{"a":"` + strings.Repeat("x", 64) + `"}`, ok, http.StatusBadRequest},
		{"bad JSON", "application/json", `{"a":`, ok, http.StatusBadRequest},
		{"unknown field", "application/json", `{"b":1}`, ok, http.StatusBadRequest},
		{"failing valid", "application/json", `{"a":"x"}`, func() error { return errors.New("no") }, http.StatusBadRequest},
	} {
		r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(c.body))
		r.Header.Set("Content-Type", c.ctype)
		w := httptest.NewRecorder()
		var v body
		got := Decode(w, r, &v, 32, c.valid)
		if w.Code != c.want || got != (c.want == http.StatusOK) {
			t.Errorf("%s: Decode = %v, status %d, want status %d", c.name, got, w.Code, c.want)
		}
		if c.name == "good" && v.A != "x" {
			t.Errorf("good: decoded %+v", v)
		}
	}
}

func TestPage(t *testing.T) {
	w := httptest.NewRecorder()
	Page([]byte("<p>hi"))(w, httptest.NewRequest(http.MethodGet, "/", nil))
	if w.Body.String() != "<p>hi" || w.Header().Get("Cache-Control") != "no-store" ||
		w.Header().Get("Content-Type") != "text/html; charset=utf-8" {
		t.Errorf("Page: %q %v", w.Body.String(), w.Header())
	}
}

// TestHelperFamiliesLiveHere fails when a fork package declares its own decode or PageHandler func.
func TestHelperFamiliesLiveHere(t *testing.T) {
	family := []string{"decode", "PageHandler"}
	files, err := filepath.Glob("../*/*.go")
	if err != nil || len(files) < 50 {
		t.Fatalf("fork Go files: %d found, err %v", len(files), err)
	}
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		parsed, err := parser.ParseFile(token.NewFileSet(), f, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range parsed.Decls {
			if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv == nil && slices.Contains(family, fn.Name.Name) {
				t.Errorf("%s declares %s: use webkit", f, fn.Name.Name)
			}
		}
	}
}
