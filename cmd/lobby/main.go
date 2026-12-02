// Command lobby serves a web page of links to the services of a server,
// grouped in sections, from a JSON file it reads on every load of the page.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
	_ "time/tzdata" // Honors TZ in images without a time zone database.

	"github.com/rrvieira/lobby/internal/links"
	"github.com/rrvieira/lobby/internal/server"
	"github.com/rrvieira/lobby/web"
)

const (
	listenAddress   = ":7882"
	defaultLinks    = "links.json"
	shutdownTimeout = 10 * time.Second
)

func main() {
	healthcheck := flag.Bool("healthcheck", false, "check that the running lobby is healthy and exit")
	flag.Parse()
	if *healthcheck {
		os.Exit(probe())
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := listenAndRun(ctx)
	stop()
	if err != nil {
		fmt.Fprintf(os.Stderr, "lobby: %v\n", err)
		os.Exit(1)
	}
}

func listenAndRun(ctx context.Context) error {
	ln, err := net.Listen("tcp", listenAddress)
	if err != nil {
		return err
	}
	return run(ctx, os.Getenv, os.Stdout, ln, web.Assets())
}

// probe asks the lobby running on this host for its health and returns the
// process exit code, so that the binary does the container's health check:
// the image has no curl.
func probe() int {
	c := http.Client{Timeout: 3 * time.Second}
	resp, err := c.Get("http://127.0.0.1" + listenAddress + "/api/health")
	if err != nil {
		return 1
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 1
	}
	return 0
}

// run runs lobby until ctx is done. It reads where the links file is with
// getenv, logs to stdout, and serves on ln, which it closes, the web UI in
// assets.
func run(ctx context.Context, getenv func(string) string, stdout io.Writer, ln net.Listener, assets fs.FS) error {
	defer ln.Close()

	path := strings.TrimSpace(getenv("LINKS_PATH"))
	if path == "" {
		path = defaultLinks
	}
	logger := slog.New(slog.NewTextHandler(stdout, nil))
	logger.Info("lobby is booting", "links", path)
	// A missing or invalid file doesn't stop it: the page shows the error
	// until the file is fixed, which needs no restart.
	if _, err := links.Load(path); err != nil {
		logger.Warn("the page can't show the links until the file is fixed", "error", err)
	}

	handler, err := server.New(func() (links.Page, error) { return links.Load(path) }, assets, logger)
	if err != nil {
		return err
	}
	srv := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
	}

	served := make(chan error, 1)
	go func() {
		logger.Info("listening", "address", ln.Addr())
		served <- srv.Serve(ln)
	}()
	select {
	case err := <-served:
		return err
	case <-ctx.Done():
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return err
	}
	if err := <-served; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	logger.Info("lobby stopped")
	return nil
}
