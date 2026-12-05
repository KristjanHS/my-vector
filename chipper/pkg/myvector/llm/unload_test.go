package llm

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestUnload(t *testing.T) {
	var path, body string
	status := http.StatusOK
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		path, body = r.URL.Path, string(b)
		w.WriteHeader(status)
	}))
	defer srv.Close()
	if err := Unload(srv.URL, "m:1b"); err != nil {
		t.Fatal(err)
	}
	if path != "/api/generate" || body != `{"keep_alive":0,"model":"m:1b"}` {
		t.Errorf("request = %s %s", path, body)
	}
	status = http.StatusNotFound
	if err := Unload(srv.URL, "m:1b"); err == nil || err.Error() != "404 Not Found" {
		t.Errorf("404: err = %v, want 404 Not Found", err)
	}
	srv.Close()
	if err := Unload(srv.URL, "m:1b"); err == nil {
		t.Error("closed server: no error")
	}
}
