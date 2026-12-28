package agent

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/agent/crew"
	"github.com/xicko/tsynapse/server/internal/node/send"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const sendPatience = 2 * time.Minute

var (
	errOutside     = errors.New("there is no such file in the folder that you work in. Only what lies there can be sent, so copy it there first")
	errNoRecipient = errors.New("the hub did not say to whom the file goes, so nothing was sent")
)

type carrier func(ctx context.Context, bundle send.Bundle) (way send.Way, whyNotTaken string, err error)

func (e *Executor) sendBundle(ctx context.Context, bundle send.Bundle) (way send.Way, whyNotTaken string, err error) {
	sender, err := send.New(send.Options{Settings: e.settings, Patience: sendPatience, Report: func(send.Progress) {}, Wait: func(error) {}, Logger: e.logger})
	if err != nil {
		return "", "", err
	}
	way, err = sender.SendBundle(ctx, bundle, func(int) {})
	return way, sender.WhyNotTaken(bundle.Parcels[0].Recipient.ID), err
}

func (s *session) sendFile(ctx context.Context, wanted crew.FileToSend) (nodelink.AgentCrewAnswer, error) {
	packed, err := send.PackWithin(s.directory, wanted.Path, send.Parcel{Again: wanted.Again})
	if errors.Is(err, send.ErrOutside) {
		return nodelink.AgentCrewAnswer{}, errOutside
	}
	if err != nil {
		return nodelink.AgentCrewAnswer{}, err
	}
	asked := nodelink.DeviceSendAsk{Device: wanted.Device, Path: packed.Place, SizeBytes: packed.SizeBytes}
	if packed.Bundle.IsGroup() {
		asked.Files = len(packed.Bundle.Parcels)
	}
	answer, err := s.askHub(ctx, nodelink.DeviceSend, asked)
	if err != nil || answer.Failed {
		return answer, err
	}
	if answer.Recipient == nil {
		return nodelink.AgentCrewAnswer{}, errNoRecipient
	}
	recipient := send.Recipient{ID: answer.Recipient.ID, Name: answer.Recipient.Name, Connected: answer.Recipient.Connected}
	turn, _ := s.currentTurn()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	defer context.AfterFunc(turn, cancel)()
	way, whyNotTaken, err := s.carry(ctx, packed.Bundle.To(recipient))
	if err != nil {
		return nodelink.AgentCrewAnswer{}, fmt.Errorf("%s did not reach %s: %w", packed.Place, recipient.Name, err)
	}
	return nodelink.AgentCrewAnswer{Text: arrivalOf(packed.Place, way, recipient, whyNotTaken)}, nil
}

func arrivalOf(place string, way send.Way, recipient send.Recipient, whyNotTaken string) string {
	switch {
	case way == send.Earlier:
		return place + " was sent to " + recipient.Name + " before and did not change. Set again to true when the owner wants it once more."
	case way == send.Direct:
		return place + " is on " + recipient.Name + " now."
	case whyNotTaken != "":
		return place + " is on the hub, but " + recipient.Name + " cannot take it now: " + whyNotTaken + ". It is fetched when that is over."
	case recipient.Connected:
		return place + " is on the hub, and " + recipient.Name + " fetches it now."
	default:
		return place + " is on the hub, and " + recipient.Name + " fetches it when it is on."
	}
}
