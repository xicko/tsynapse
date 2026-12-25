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
	listener, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		return nil, fmt.Errorf("listen on this computer: %w", err)
	}
	opened := &Page{host: listener.Addr().String(), path: path, variable: variable, token: rand.Text()}
	opened.server = &http.Server{
		Handler:           opened.guard(handler),
		ReadHeaderTimeout: headerPatience,
		ErrorLog:          slog.NewLogLogger(slog.DiscardHandler, slog.LevelError),
	}
	go func() { _ = opened.server.Serve(listener) }()
	return opened, nil
}

func (p *Page) guard(handler http.Handler) http.Handler {
	return http.HandlerFunc(func(response http.ResponseWriter, received *http.Request) {
		isKnown := subtle.ConstantTimeCompare([]byte(received.Header.Get("Authorization")), []byte("Bearer "+p.token)) == 1
		if !isKnown || received.Host != p.host || received.Header.Get("Origin") != "" {
			http.Error(response, "forbidden", http.StatusForbidden)
			return
		}
		if received.URL.Path != p.path {
			http.NotFound(response, received)
			return
		}
		handler.ServeHTTP(response, received)
	})
}

func (p *Page) Address() string {
	return "http://" + p.host + p.path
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
