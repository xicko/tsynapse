package events

import (
	"context"
	"net/http"
	"time"

	"github.com/coder/websocket"
)

const (
	writeTimeout   = 10 * time.Second
	usualHeartbeat = 30 * time.Second
)

func (h *Hub) ServeHTTP(response http.ResponseWriter, request *http.Request) {
	connection, err := websocket.Accept(response, request, &websocket.AcceptOptions{InsecureSkipVerify: true})
	if err != nil {
		h.logger.Debug("accept an events socket", "error", err)
		return
	}
	defer func() { _ = connection.CloseNow() }()

	subscription := h.Subscribe()
	defer h.Unsubscribe(subscription)

	ctx := connection.CloseRead(request.Context())
	ready, err := encode(Ready, ReadyData{Release: h.release})
	if err != nil {
		h.logger.Error("encode the ready event", "error", err)
		return
	}
	if err := write(ctx, connection, ready); err != nil {
		return
	}

	heartbeat := time.NewTicker(h.heartbeatEvery)
	defer heartbeat.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case message, open := <-subscription.Messages():
			if !open {
				_ = connection.Close(websocket.StatusTryAgainLater, "too slow")
				return
			}
			if err := write(ctx, connection, message); err != nil {
				return
			}
		case <-heartbeat.C:
			if err := h.beat(ctx, connection); err != nil {
				return
			}
		}
	}
}

func (h *Hub) beat(ctx context.Context, connection *websocket.Conn) error {
	message, err := encode(Heartbeat, nil)
	if err != nil {
		return err
	}
	if err := write(ctx, connection, message); err != nil {
		return err
	}
	return pingOnce(ctx, connection)
}

func write(ctx context.Context, connection *websocket.Conn, message []byte) error {
	ctx, cancel := context.WithTimeout(ctx, writeTimeout)
	defer cancel()
	return connection.Write(ctx, websocket.MessageText, message)
}

func pingOnce(ctx context.Context, connection *websocket.Conn) error {
	ctx, cancel := context.WithTimeout(ctx, writeTimeout)
	defer cancel()
	return connection.Ping(ctx)
}
