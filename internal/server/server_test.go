package server

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/rrvieira/lobby/internal/links"
)

var assets = fstest.MapFS{
	"index.html":         {Data: []byte("<!doctype html><title>Lobby</title>")},
	"assets/index-1.js":  {Data: []byte("console.log(1)")},
	"favicon.svg":        {Data: []byte("<svg/>")},
	"assets/nested/x.js": {Data: []byte("x")},
}

func newServer(t *testing.T, load func() (links.Page, error)) http.Handler {
	t.Helper()
	h, err := New(load, assets, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func get(t *testing.T, h http.Handler, method, path string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, path, nil))
	return rec
}

func TestLinks(t *testing.T) {
	page := links.Page{Title: "Home", Hosts: []links.Host{
		{Name: "NAS", Sections: []links.Section{{Name: "Media", Links: []links.Link{{Name: "Plex", Port: 32400, Path: "/web"}}}}},
		{Name: "Pi", Address: "pi.lan", Sections: []links.Section{{Links: []links.Link{{Name: "Pi-hole", Port: 80, Path: "/admin/"}}}}},
	}}
	calls := 0
	h := newServer(t, func() (links.Page, error) {
		calls++
		return page, nil
	})

	rec := get(t, h, http.MethodGet, "/api/links")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	if got := rec.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", got)
	}
	want := `{"title":"Home","hosts":[` +
		`{"name":"NAS","sections":[{"name":"Media","links":[{"name":"Plex","port":32400,"path":"/web"}]}]},` +
		`{"name":"Pi","address":"pi.lan","sections":[{"links":[{"name":"Pi-hole","port":80,"path":"/admin/"}]}]}]}`
	if got := strings.TrimSpace(rec.Body.String()); got != want {
		t.Errorf("body\n got %s\nwant %s", got, want)
	}

	get(t, h, http.MethodGet, "/api/links")
	if calls != 2 {
		t.Errorf("the links were read %d times for 2 requests, want every time", calls)
	}
}

func TestLinksError(t *testing.T) {
	h := newServer(t, func() (links.Page, error) {
		return links.Page{}, errors.New("links.json: invalid links:\n- section 1: no name")
	})
	rec := get(t, h, http.MethodGet, "/api/links")
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status %d, want 500", rec.Code)
	}
	var body struct{ Error string }
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Error != "links.json: invalid links:\n- section 1: no name" {
		t.Errorf("error = %q", body.Error)
	}
}

func TestRoutes(t *testing.T) {
	h := newServer(t, func() (links.Page, error) { return links.Page{}, nil })
	tests := []struct {
		method, path string
		status       int
		body         string
		cache        string
	}{
		{"GET", "/api/health", 200, "ok", ""},
		{"GET", "/api/nope", 404, `{"error":"not found"}`, "no-store"},
		{"POST", "/api/links", 405, "", ""},
		{"GET", "/", 200, "<!doctype html><title>Lobby</title>", "no-cache"},
		{"GET", "/anything/else", 200, "<!doctype html><title>Lobby</title>", "no-cache"},
		{"GET", "/index.html", 200, "<!doctype html><title>Lobby</title>", "no-cache"},
		{"GET", "/favicon.svg", 200, "<svg/>", ""},
		{"GET", "/assets/index-1.js", 200, "console.log(1)", "public, max-age=31536000, immutable"},
		{"GET", "/assets/nested", 200, "<!doctype html><title>Lobby</title>", "no-cache"},
	}
	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			rec := get(t, h, tt.method, tt.path)
			if rec.Code != tt.status {
				t.Errorf("status %d, want %d", rec.Code, tt.status)
			}
			if tt.body != "" && strings.TrimSpace(rec.Body.String()) != tt.body {
				t.Errorf("body %q, want %q", rec.Body, tt.body)
			}
			if got := rec.Header().Get("Cache-Control"); got != tt.cache {
				t.Errorf("Cache-Control = %q, want %q", got, tt.cache)
			}
			if got := rec.Header().Get("X-Content-Type-Options"); got != "nosniff" {
				t.Errorf("X-Content-Type-Options = %q", got)
			}
		})
	}
}

func TestNoIndex(t *testing.T) {
	_, err := New(func() (links.Page, error) { return links.Page{}, nil }, fstest.MapFS{}, slog.Default())
	if err == nil {
		t.Error("no error without index.html")
	}
}
