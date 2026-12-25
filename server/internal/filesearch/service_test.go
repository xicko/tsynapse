package filesearch

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	desk  = "n7"
	words = "gift for Ada"
)

func bench(t *testing.T, answer coretest.NodeHandler) (fixture *coretest.Fixture, ask func(caller identity.Caller, query string) (int, []byte), logged *bytes.Buffer) {
	t.Helper()
	logged = &bytes.Buffer{}
	fixture = coretest.New(nil)
	fixture.Dependencies.Logger = slog.New(slog.NewTextHandler(logged, &slog.HandlerOptions{Level: slog.LevelDebug}))
	fixture.Nodes.Handlers = map[string]coretest.NodeHandler{nodelink.MethodFileSearch: answer}
	service := New(fixture.Dependencies)
	return fixture, func(caller identity.Caller, query string) (int, []byte) {
		response := coretest.Serve(t, service, caller).Get("/file-search?nodeId=" + desk + "&query=" + url.QueryEscape(query))
		return response.Code, response.Body.Bytes()
	}, logged
}

func TestAComputerAnswersASearch(t *testing.T) {
	t.Parallel()
	changed := time.Date(2026, 12, 24, 18, 0, 0, 0, time.UTC)
	fixture, ask, logged := bench(t, func(nodeID string, parameters any) (any, error) {
		if nodeID != desk || parameters != (nodelink.FileSearch{Query: words}) {
			t.Errorf("%s was asked for %+v", nodeID, parameters)
		}
		return nodelink.FoundFiles{Source: nodelink.SourceLocate, Complete: true, Files: []nodelink.FoundFile{
			{Path: "/home/me/Gift for Ada", Name: "Gift for Ada", Folder: "/home/me", IsFolder: true, ChangedAt: changed},
			{Path: "/home/me/gift for Ada.txt", Name: "gift for Ada.txt", Folder: "/home/me", ChangedAt: changed},
			{Path: "/root/gift for Ada", Name: "gift for Ada", Folder: "/root"},
		}}, nil
	})
	status, body := ask(coretest.Caller, words)
	coretest.WantStatus(t, status, http.StatusOK)
	answer := coretest.Decode[FileSearch](t, body)
	if len(answer.Items) != 3 || answer.Source != "locate" || !answer.Complete || answer.Outdated {
		t.Fatalf("the answer is %s", body)
	}
	folder, empty, secret := answer.Items[0], answer.Items[1], answer.Items[2]
	if !folder.IsFolder || folder.SizeBytes != nil || !folder.ChangedAt.Equal(changed) {
		t.Errorf("the folder is %+v", folder)
	}
	if empty.SizeBytes == nil || *empty.SizeBytes != 0 || empty.Folder != "/home/me" {
		t.Errorf("the empty file is %+v", empty)
	}
	if secret.SizeBytes != nil || secret.ChangedAt != nil {
		t.Errorf("the file that may not be looked at is %+v", secret)
	}
	if entries, published := fixture.Audit.Entries(), fixture.Events.Published(); len(entries)+len(published)+logged.Len() > 0 {
		t.Errorf("a search left %+v, %v and %s", entries, published, logged)
	}
}

func TestAComputerThatCannotAnswerSaysWhy(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		refusal error
		status  int
	}{
		"away":     {nodelink.ErrDisconnected, http.StatusServiceUnavailable},
		"slow":     {context.DeadlineExceeded, http.StatusGatewayTimeout},
		"slowDisk": {nodelink.Errorf(nodelink.CodeUnavailable, "the disk answers too slowly"), http.StatusServiceUnavailable},
		"invalid":  {nodelink.Errorf(nodelink.CodeInvalid, "a search needs characters"), http.StatusUnprocessableEntity},
		"broken":   {errors.New("boom"), http.StatusInternalServerError},
	} {
		_, ask, _ := bench(t, func(string, any) (any, error) { return nil, test.refusal })
		if status, body := ask(coretest.Caller, words); status != test.status {
			t.Errorf("%s = %d %s, want %d", name, status, body, test.status)
		}
	}
	_, ask, _ := bench(t, func(string, any) (any, error) { return nil, nodelink.Errorf(nodelink.CodeUnknownMethod, "unknown") })
	status, body := ask(coretest.Caller, words)
	if answer := coretest.Decode[FileSearch](t, body); status != http.StatusOK || !answer.Outdated || answer.Complete || answer.Items == nil {
		t.Errorf("an older computer = %d %s", status, body)
	}
}

func TestOnlyAPersonSearchesAndOnlyWithEnoughLetters(t *testing.T) {
	t.Parallel()
	_, ask, _ := bench(t, func(string, any) (any, error) {
		t.Error("the computer was asked")
		return nodelink.FoundFiles{}, nil
	})
	status, _ := ask(identity.Caller{DeviceID: "n1"}, words)
	coretest.WantStatus(t, status, http.StatusForbidden)
	status, _ = ask(coretest.Caller, "a")
	coretest.WantStatus(t, status, http.StatusUnprocessableEntity)
}
