package nodelink

import (
	"bufio"
	"net"
	"net/http"
	"syscall"

	"github.com/coder/websocket"
)

func Accept(response http.ResponseWriter, request *http.Request) (*websocket.Conn, error) {
	return websocket.Accept(steadyResponse{response}, request, nil)
}

func Steady(connection net.Conn) {
	system, isSystems := connection.(syscall.Conn)
	if !isSystems {
		return
	}
	if raw, err := system.SyscallConn(); err == nil {
		_ = raw.Control(limitUnsent)
	}
}

type steadyResponse struct {
	http.ResponseWriter
}

func (r steadyResponse) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	connection, buffered, err := http.NewResponseController(r.ResponseWriter).Hijack()
	if err == nil {
		Steady(connection)
	}
	return connection, buffered, err
}
