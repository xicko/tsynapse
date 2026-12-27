package notifications

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	largestReceipt = 1 << 20
	refusedOutcome = "refused"
)

func (e *Executor) RunBeside(ctx context.Context, hub node.Caller) {
	state := &sourceState{capability: e.Capability(), logger: e.logger}
	if err := e.Available(ctx); err != nil {
		state.failed(err)
		<-ctx.Done()
		return
	}
	defer e.Close()
	var reading sync.WaitGroup
	reading.Go(func() { e.Watch(ctx) })
	if err := e.Run(ctx, hub); err != nil {
		state.failed(err)
	}
	reading.Wait()
}

type overREST struct {
	hub      string
	requests *node.HubRequests
	ownID    string
}

type sentItem struct {
	Sequence int64 `json:"sequence"`
	nodelink.MirroredNotification
}

type sentBatch struct {
	QueueID   string     `json:"queueId"`
	SentAt    time.Time  `json:"sentAt"`
	Remaining int        `json:"remaining"`
	Items     []sentItem `json:"items"`
	nodelink.MirrorReport
}

type batchAnswer struct {
	LastSequence int64 `json:"lastSequence"`
	Results      []struct {
		Outcome string `json:"outcome"`
	} `json:"results"`
}

func OverREST(settings config.Node) (node.Caller, error) {
	requests, err := node.NewHubRequests(settings)
	if err != nil {
		return nil, err
	}
	return &overREST{hub: settings.HubDevice, requests: requests}, nil
}

func (o *overREST) Hub() string {
	return o.hub
}

func (o *overREST) Call(ctx context.Context, method string, parameters, result any) error {
	batch, isBatch := parameters.(nodelink.MirrorBatch)
	receipt, wantsReceipt := result.(*nodelink.MirrorReceipt)
	if method != nodelink.MethodNotificationsMirrorBatch || !isBatch || !wantsReceipt {
		return nodelink.Errorf(nodelink.CodeUnavailable, "only tsynapse on this computer itself can send %s", method)
	}
	if o.ownID == "" {
		var me struct {
			DeviceID string `json:"deviceId"`
		}
		if err := o.ask(ctx, http.MethodGet, "/me", nil, &me); err != nil {
			return err
		}
		if me.DeviceID == "" {
			return errors.New("the hub does not say who this computer is")
		}
		o.ownID = me.DeviceID
	}
	var answer batchAnswer
	if err := o.ask(ctx, http.MethodPost, "/devices/"+url.PathEscape(o.ownID)+"/notifications/batch", flat(batch), &answer); err != nil {
		return err
	}
	receipt.LastSequence = answer.LastSequence
	for _, one := range answer.Results {
		if one.Outcome == refusedOutcome {
			receipt.Refused++
		}
	}
	return nil
}

func flat(batch nodelink.MirrorBatch) sentBatch {
	sent := sentBatch{QueueID: batch.QueueID, SentAt: batch.SentAt, Remaining: batch.Remaining, Items: []sentItem{}, MirrorReport: batch.MirrorReport}
	for _, item := range batch.Items {
		sent.Items = append(sent.Items, sentItem{Sequence: item.Sequence, MirroredNotification: item.Content})
	}
	return sent
}

func (o *overREST) ask(ctx context.Context, method, path string, body, result any) (err error) {
	call := node.Call{Method: method, Path: path}
	if body != nil {
		content, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("write the notifications: %w", err)
		}
		call.Header = http.Header{"Content-Type": {"application/json"}}
		call.Body, call.Length = bytes.NewReader(content), int64(len(content))
	}
	response, err := o.requests.Do(ctx, call)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, response.Body.Close()) }()
	switch response.StatusCode {
	case http.StatusOK:
	case http.StatusBadRequest, http.StatusRequestEntityTooLarge, http.StatusUnprocessableEntity:
		return nodelink.Errorf(nodelink.CodeInvalid, "the hub cannot read the notifications: %s", response.Status)
	default:
		return nodelink.Errorf(nodelink.CodeUnavailable, "the hub takes no notifications now: %s", response.Status)
	}
	content, err := io.ReadAll(io.LimitReader(response.Body, largestReceipt))
	if err != nil {
		return fmt.Errorf("read the answer of the hub: %w", err)
	}
	if json.Unmarshal(content, result) != nil {
		return errors.New("the answer of the hub cannot be read")
	}
	return nil
}
