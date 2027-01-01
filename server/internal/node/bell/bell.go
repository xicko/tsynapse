package bell

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/node/agent/loopback"
)

const (
	fileName = "node.bell"
	path     = "/work"
	cameras  = "/cameras"
	fileMode = 0o600
	longest  = 1 << 20
	patience = 5 * time.Second
)

var ErrNobody = errors.New("no node of this computer can be asked")

type House interface {
	Work(by node.Asker) []node.Work
	RestWhile(connected context.Context, by node.Asker) []node.Work
}

type App interface {
	http.Handler
	Key() string
}

type Bell struct {
	Address string `json:"address"`
	Token   string `json:"token"`
	Cameras string `json:"cameras,omitempty"`

	CamerasKey string `json:"camerasKey,omitempty"`
}

type answer struct {
	Work []node.Work `json:"work"`
}

func Hang(folder string, house House, app App) (remove func(), err error) {
	beside := map[string]http.Handler{}
	if app != nil {
		beside[cameras] = app
	}
	page, err := loopback.OpenBeside(path, "", handlerFor(house), beside)
	if err != nil {
		return nil, err
	}
	hung := Bell{Address: page.Address(), Token: page.Token()}
	if app != nil {
		hung.Cameras, hung.CamerasKey = page.Socket(cameras), app.Key()
	}
	content, err := json.Marshal(hung)
	if err != nil {
		page.Close()
		return nil, err
	}
	if err := leaveIn(folder, content); err != nil {
		page.Close()
		return nil, fmt.Errorf("say how the node can be asked: %w", err)
	}
	return func() {
		_ = os.Remove(filepath.Join(folder, fileName))
		page.Close()
	}, nil
}

func leaveIn(folder string, content []byte) error {
	root, err := os.OpenRoot(folder)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	if err := root.Remove(fileName); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return root.WriteFile(fileName, content, fileMode)
}

func readFrom(folder string) ([]byte, error) {
	root, err := os.OpenRoot(folder)
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()
	return root.ReadFile(fileName)
}

func handlerFor(house House) http.Handler {
	return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		var by node.Asker
		if err := json.NewDecoder(io.LimitReader(request.Body, longest)).Decode(&by); err != nil {
			http.Error(response, "the question is not valid", http.StatusBadRequest)
			return
		}
		switch request.Method {
		case http.MethodPost:
			write(response, http.StatusOK, house.Work(by))
		case http.MethodPut:
			if work := house.RestWhile(request.Context(), by); len(work) > 0 {
				write(response, http.StatusConflict, work)
				return
			}
			write(response, http.StatusOK, nil)
			_ = http.NewResponseController(response).Flush()
			<-request.Context().Done()
		default:
			http.Error(response, "not known", http.StatusMethodNotAllowed)
		}
	})
}

func write(response http.ResponseWriter, status int, work []node.Work) {
	response.Header().Set("Content-Type", "application/json")
	response.WriteHeader(status)
	_ = json.NewEncoder(response).Encode(answer{Work: work})
}

func Find(folder string) (*Bell, error) {
	content, err := readFrom(folder)
	if errors.Is(err, os.ErrNotExist) {
		return nil, ErrNobody
	}
	if err != nil {
		return nil, fmt.Errorf("read how the node can be asked: %w", err)
	}
	var found Bell
	if err := json.Unmarshal(content, &found); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrNobody, err)
	}
	return &found, nil
}

func (b *Bell) Work(ctx context.Context, by node.Asker) ([]node.Work, error) {
	work, _, leave, err := b.ring(ctx, http.MethodPost, by)
	if err == nil {
		leave()
	}
	return work, err
}

func (b *Bell) Rest(ctx context.Context, by node.Asker) (work []node.Work, wake func(), err error) {
	work, rests, leave, err := b.ring(ctx, http.MethodPut, by)
	if err != nil {
		return nil, nil, err
	}
	if !rests {
		leave()
		return work, nil, nil
	}
	return nil, leave, nil
}

func (b *Bell) ring(ctx context.Context, method string, by node.Asker) (work []node.Work, isGranted bool, leave func(), err error) {
	question, err := json.Marshal(by)
	if err != nil {
		return nil, false, nil, err
	}
	ctx, cancel := context.WithCancel(ctx)
	request, err := http.NewRequestWithContext(ctx, method, b.Address, bytes.NewReader(question))
	if err != nil {
		cancel()
		return nil, false, nil, err
	}
	request.Header.Set("Authorization", "Bearer "+b.Token)
	tooLate := time.AfterFunc(patience, cancel)
	response, err := (&http.Client{Transport: &http.Transport{DisableKeepAlives: true}}).Do(request)
	if err != nil {
		cancel()
		return nil, false, nil, fmt.Errorf("%w: %w", ErrNobody, err)
	}
	leave = func() {
		cancel()
		_ = response.Body.Close()
	}
	var said answer
	err = json.NewDecoder(io.LimitReader(response.Body, longest)).Decode(&said)
	if !tooLate.Stop() || err != nil || response.StatusCode != http.StatusOK && response.StatusCode != http.StatusConflict {
		leave()
		return nil, false, nil, errors.Join(ErrNobody, err)
	}
	return said.Work, response.StatusCode == http.StatusOK, leave, nil
}
