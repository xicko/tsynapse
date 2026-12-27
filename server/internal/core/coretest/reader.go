package coretest

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/httpx"
	"github.com/xicko/tsynapse/server/internal/identity"
)

func AnswerIn[T any](t *testing.T, spoken string, module core.Module, method, path string, body any) T {
	t.Helper()
	const host = "127.0.0.1"
	handler, _ := httpx.NewRouter(httpx.Options{
		Version:      "1",
		Logger:       slog.New(slog.DiscardHandler),
		Resolver:     identity.Fixed{Caller: Caller},
		Policy:       identity.Policy{Logins: []string{Caller.Login}},
		AllowedHosts: []string{host},
		Modules:      []core.Module{module},
	})
	sent, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequestWithContext(t.Context(), method, "http://"+host+httpx.BasePath+path, bytes.NewReader(sent))
	request.Header.Set("Accept-Language", spoken)
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code >= http.StatusMultipleChoices {
		t.Fatalf("%s %s answered %d: %s", method, path, response.Code, response.Body)
	}
	return Decode[T](t, response.Body.Bytes())
}
