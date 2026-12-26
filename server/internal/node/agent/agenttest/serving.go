//go:build darwin || linux

package agenttest

import (
	"context"
	"io"
	"net"
	"net/http"
	"time"
)

func serve(actor actor, title string) {
	listener, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", "127.0.0.1:0")
	must(err)
	server := &http.Server{ReadHeaderTimeout: time.Minute, Handler: http.HandlerFunc(func(response http.ResponseWriter, _ *http.Request) {
		response.Header().Set("Content-Type", "text/html")
		_, _ = io.WriteString(response, "<title>"+title+"</title>")
	})}
	go func() { must(server.Serve(listener)) }()
	actor.say("It runs on http://" + listener.Addr().String() + "/")
	actor.say("serves " + title)
}
