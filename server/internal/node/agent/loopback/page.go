package loopback

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"
)

const headerPatience = 10 * time.Second

type Page struct {
	server   *http.Server
	host     string
	path     string
	variable string
	token    string
}

func Open(path, variable string, handler http.Handler) (*Page, error) {
	return OpenPaths(path, variable, map[string]http.Handler{path: handler})
}

func OpenPaths(path, variable string, handlers map[string]http.Handler) (*Page, error) {
	listener, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		return nil, fmt.Errorf("listen on this computer: %w", err)
	}
	opened := &Page{host: listener.Addr().String(), path: path, variable: variable, token: rand.Text()}
	opened.server = &http.Server{
		Handler:           opened.guard(handlers),
		ReadHeaderTimeout: headerPatience,
		ErrorLog:          slog.NewLogLogger(slog.DiscardHandler, slog.LevelError),
	}
	go func() { _ = opened.server.Serve(listener) }()
	return opened, nil
}

func (p *Page) guard(handlers map[string]http.Handler) http.Handler {
	return http.HandlerFunc(func(response http.ResponseWriter, received *http.Request) {
		isKnown := subtle.ConstantTimeCompare([]byte(received.Header.Get("Authorization")), []byte("Bearer "+p.token)) == 1
		if !isKnown || received.Host != p.host || received.Header.Get("Origin") != "" {
			http.Error(response, "forbidden", http.StatusForbidden)
			return
		}
		handler := handlers[received.URL.Path]
		if handler == nil {
			http.NotFound(response, received)
			return
		}
		handler.ServeHTTP(response, received)
	})
}

func (p *Page) Address() string {
	return "http://" + p.host + p.path
}

func (p *Page) Socket(path string) string {
	return "ws://" + p.host + path
}

func (p *Page) Variable() string {
	return p.variable
}

func (p *Page) Token() string {
	return p.token
}

func (p *Page) Environment() string {
	return p.variable + "=" + p.token
}

func (p *Page) Close() {
	_ = p.server.Close()
}
