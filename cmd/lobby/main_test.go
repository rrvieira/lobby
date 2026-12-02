package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"
)

// syncBuffer is a bytes.Buffer safe to write to from the server while the
// test reads it.
type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

// TestEndToEnd runs lobby as main does, on a links file changed while it
// runs, as a git pull on the server does.
func TestEndToEnd(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "links.json")
	write := func(s string) {
		t.Helper()
		// A new file in its place, as git writes it.
		tmp := filepath.Join(dir, "new.json")
		if err := os.WriteFile(tmp, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Rename(tmp, path); err != nil {
			t.Fatal(err)
		}
	}

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	base := "http://" + ln.Addr().String()
	getenv := func(k string) string {
		if k == "LINKS_PATH" {
			return path
		}
		return ""
	}
	var logs syncBuffer
	assets := fstest.MapFS{"index.html": {Data: []byte("<!doctype html>")}}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- run(ctx, getenv, &logs, ln, assets) }()

	get := func(path string) (int, string) {
		t.Helper()
		resp, err := http.Get(base + path)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatal(err)
		}
		return resp.StatusCode, string(body)
	}
	errorOf := func(body string) string {
		t.Helper()
		var e struct{ Error string }
		if err := json.Unmarshal([]byte(body), &e); err != nil {
			t.Fatalf("%v: %s", err, body)
		}
		return e.Error
	}

	// Started without the file: it runs, and says what is wrong.
	if status, body := get("/api/health"); status != 200 || body != "ok" {
		t.Errorf("health: %d %q", status, body)
	}
	if status, body := get("/api/links"); status != 500 || !strings.Contains(errorOf(body), "no such file") {
		t.Errorf("no file: %d %s", status, body)
	}
	if !strings.Contains(logs.String(), "the page can't show the links") {
		t.Errorf("logs don't warn about the missing file:\n%s", logs.String())
	}

	write(`{"title": "Home", "sections": [{"name": "Media", "links": [{"name": "Plex", "port": 32400}]}]}`)
	if status, body := get("/api/links"); status != 200 || !strings.Contains(body, `"name":"Plex"`) {
		t.Errorf("after writing it: %d %s", status, body)
	}

	write(`{"sections": [{"name": "Media", "links": [{"name": "Plex", "port": 99999}]}]}`)
	if status, body := get("/api/links"); status != 500 || !strings.Contains(errorOf(body), `link "Plex": port 99999`) {
		t.Errorf("after breaking it: %d %s", status, body)
	}

	write(`{"sections": [{"name": "Media", "links": [{"name": "Radarr", "port": 7878}]}]}`)
	if status, body := get("/api/links"); status != 200 || !strings.Contains(body, `"name":"Radarr"`) {
		t.Errorf("after fixing it: %d %s", status, body)
	}

	if status, body := get("/"); status != 200 || body != "<!doctype html>" {
		t.Errorf("page: %d %q", status, body)
	}

	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Errorf("run: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("run didn't stop")
	}
	if !strings.Contains(logs.String(), "lobby stopped") {
		t.Errorf("logs:\n%s", logs.String())
	}
}
