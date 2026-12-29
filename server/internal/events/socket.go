package events

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/coder/websocket"
)

const (
	writeTimeout   = 10 * time.Second
	usualHeartbeat = 30 * time.Second
	quickHeartbeat = 5 * time.Second
	heartbeatField = "heartbeat"
)

func (s *Stream) ServeHTTP(response http.ResponseWriter, request *http.Request) {
	connection, err := websocket.Accept(response, request, &websocket.AcceptOptions{InsecureSkipVerify: true})
	if err != nil {
		s.logger.Debug("accept an events socket", "error", err)
		return
	}
	defer func() { _ = connection.CloseNow() }()

	subscription := s.Subscribe()
	defer s.Unsubscribe(subscription)

	ctx := connection.CloseRead(request.Context())
	heartbeatEvery := s.heartbeatFor(request)
	ready, err := encode(Ready, s.greeting(ctx, heartbeatEvery))
	if err != nil {
		s.logger.Error("encode the ready event", "error", err)
		return
	}
	if err := write(ctx, connection, ready); err != nil {
		return
	}

	heartbeat := time.NewTicker(heartbeatEvery)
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
			if err := s.beat(ctx, connection); err != nil {
				return
			}
		}
	}
}

func (s *Stream) heartbeatFor(request *http.Request) time.Duration {
	seconds, err := strconv.Atoi(request.URL.Query().Get(heartbeatField))
	if err != nil {
		return s.heartbeatEvery
	}
	return min(s.heartbeatEvery, max(quickHeartbeat, time.Duration(seconds)*time.Second))
}

func (s *Stream) greeting(ctx context.Context, heartbeatEvery time.Duration) ReadyData {
	hubID, err := s.hubID(ctx)
	if err != nil {
		s.logger.Warn("the events socket does not name the hub", "error", err)
	}
	return ReadyData{Release: s.release, HubID: hubID, HeartbeatSeconds: int(heartbeatEvery / time.Second)}
}

func (s *Stream) beat(ctx context.Context, connection *websocket.Conn) error {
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
