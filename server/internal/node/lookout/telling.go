package lookout

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/poke"
)

const (
	googleMessages = "https://fcm.googleapis.com"
	tellWithin     = 15 * time.Second
	answerLimit    = 64 << 10

	hubAwayField = "hubAway"
	hubAwayLasts = "3600s"
)

var (
	errAccessRefused = errors.New("google no longer takes what the hub handed over")
	errPhoneUnknown  = errors.New("google does not know this phone")
)

type sent struct {
	Message sentMessage `json:"message"`
}

type sentMessage struct {
	Token   string            `json:"token"`
	Data    map[string]string `json:"data"`
	Android sentToAndroid     `json:"android"`
}

type sentToAndroid struct {
	Priority    string `json:"priority"`
	TimeToLive  string `json:"ttl"`
	CollapseKey string `json:"collapse_key"`
}

func newClient() *http.Client {
	return &http.Client{
		Timeout:       tellWithin,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

func (k *Keeper) tellPhones(ctx context.Context) {
	k.mutex.Lock()
	held := k.held
	k.mutex.Unlock()
	if held == nil {
		return
	}
	for _, phone := range held.phones {
		if !k.isNeeded() {
			return
		}
		err := k.send(ctx, held, phone)
		switch {
		case err == nil:
			k.wasTold(held, phone)
			k.logger.Info("told a phone that the hub does not answer", "device", phone.DeviceID)
		case errors.Is(err, errAccessRefused):
			k.logger.Warn("tell a phone that the hub does not answer", "device", phone.DeviceID, "error", err)
			k.finish(held)
			return
		case errors.Is(err, errPhoneUnknown):
			k.logger.Warn("tell a phone that the hub does not answer", "device", phone.DeviceID, "error", err)
			k.leaveOut(held, phone)
		default:
			k.logger.Warn("tell a phone that the hub does not answer", "device", phone.DeviceID, "retry", k.pace.Look, "error", err)
		}
	}
}

func (k *Keeper) wasTold(held *lease, phone nodelink.LookoutPhone) {
	k.mutex.Lock()
	defer k.mutex.Unlock()
	if !slices.Contains(k.told, phone.DeviceID) {
		k.told = append(k.told, phone.DeviceID)
	}
	poke.Send(k.newly)
	k.without(held, phone)
}

func (k *Keeper) leaveOut(held *lease, phone nodelink.LookoutPhone) {
	k.mutex.Lock()
	defer k.mutex.Unlock()
	k.without(held, phone)
}

func (k *Keeper) without(held *lease, phone nodelink.LookoutPhone) {
	if k.held != held {
		return
	}
	held.phones = slices.DeleteFunc(slices.Clone(held.phones), func(known nodelink.LookoutPhone) bool { return known == phone })
	if len(held.phones) == 0 {
		k.held = nil
	}
}

func (k *Keeper) finish(held *lease) {
	k.mutex.Lock()
	defer k.mutex.Unlock()
	if k.held == held {
		k.held = nil
	}
}

func (k *Keeper) send(ctx context.Context, held *lease, phone nodelink.LookoutPhone) error {
	body, err := json.Marshal(sent{Message: sentMessage{
		Token:   string(phone.Address),
		Data:    map[string]string{hubAwayField: "true"},
		Android: sentToAndroid{Priority: "HIGH", TimeToLive: hubAwayLasts, CollapseKey: hubAwayField},
	}})
	if err != nil {
		return fmt.Errorf("write a message for a phone: %w", err)
	}
	address := k.google + "/v1/projects/" + url.PathEscape(held.project) + "/messages:send"
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, address, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("write a message for a phone: %w", err)
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Authorization", "Bearer "+string(held.access))
	response, err := k.client.Do(request)
	if err != nil {
		return fmt.Errorf("reach google: %w", err)
	}
	defer func() { _ = response.Body.Close() }()
	if _, err := io.Copy(io.Discard, io.LimitReader(response.Body, answerLimit)); err != nil {
		return fmt.Errorf("read the answer of google: %w", err)
	}
	return meaning(response.StatusCode)
}

func meaning(status int) error {
	switch {
	case status >= http.StatusOK && status < http.StatusMultipleChoices:
		return nil
	case status == http.StatusUnauthorized:
		return errAccessRefused
	case status == http.StatusBadRequest, status == http.StatusForbidden, status == http.StatusNotFound:
		return fmt.Errorf("%w: it answered %d", errPhoneUnknown, status)
	}
	return fmt.Errorf("google answered %d", status)
}
