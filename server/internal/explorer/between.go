package explorer

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/netip"
	"net/url"
	"slices"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/deadline"
	"github.com/xicko/tsynapse/server/internal/httperror"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	piecePatience   = 3 * time.Minute
	relayLasts      = 4 * time.Minute
	goodbyePatience = 5 * time.Second
	sendAcross      = nodelink.MethodExplorerSend + "."
)

var (
	errNotBetween = core.Problem(http.StatusUnprocessableEntity, kindOf(nodelink.CodeExplorerUnsupported), "Only copying and moving work between two devices")
	errNotLinked  = nodelink.Errorf(nodelink.CodeExplorerUnreachable, "the other computer is not connected to the hub")
	errNotValid   = nodelink.Errorf(nodelink.CodeInvalid, "the request is not valid")
	errManyPieces = nodelink.Errorf(nodelink.CodeExplorerUnreachable, "too many files are on their way at once")
)

func (s *Service) startAcross(ctx context.Context, fromID, toID string, wanted nodelink.ExplorerNewJob) (*core.Output[ExplorerJob], error) {
	if wanted.Kind != "copy" && wanted.Kind != "move" {
		return nil, errNotBetween
	}
	for _, deviceID := range []string{fromID, toID} {
		if !slices.Contains(s.dependencies.Nodes.NodeIDs(), deviceID) {
			return nil, core.Problem(http.StatusServiceUnavailable, kindOf(nodelink.CodeExplorerUnreachable), fmt.Sprintf("tsynapse on %s is not connected", core.NameOf(ctx, s.dependencies.Devices, deviceID)))
		}
	}
	from, to := wanted, *wanted.To
	from.To = nil
	if err := s.needPhoneToChange(ctx, toID, to.PlaceID); err != nil {
		return nil, err
	}
	if err := s.needPhoneToChange(ctx, fromID, placesOf(from)...); err != nil {
		return nil, err
	}
	var guest nodelink.ExplorerGuest
	if err := s.change(ctx, toID, nodelink.MethodExplorerAdmit, nodelink.MethodExplorerAdmit, nodelink.ExplorerAdmit{SenderID: fromID, Key: wanted.Key, To: to}, &guest); err != nil {
		return nil, s.saidOf(ctx, toID, err)
	}
	answer, err := s.work(ctx, fromID, sendAcross+wanted.Kind, nodelink.MethodExplorerSend, nodelink.ExplorerSending{
		ExplorerNewJob: wanted, Host: nodelink.ExplorerHost{DeviceID: toID, Guest: guest},
	})
	if err != nil {
		s.sayGoodbye(ctx, toID, nodelink.ExplorerVisit{Guest: guest.ID, SenderID: fromID, Do: nodelink.VisitLeave})
		return nil, s.saidOf(ctx, fromID, err)
	}
	return answer, nil
}

func (s *Service) saidOf(ctx context.Context, deviceID string, err error) error {
	if !errors.Is(err, errOlderNode) {
		return err
	}
	return core.Problem(http.StatusConflict, kindPrefix+"older-node", core.TooOld(core.NameOf(ctx, s.dependencies.Devices, deviceID), "exchange files with another computer"))
}

func (s *Service) sayGoodbye(ctx context.Context, deviceID string, visit nodelink.ExplorerVisit) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), goodbyePatience)
	defer cancel()
	if err := s.dependencies.Nodes.Call(ctx, deviceID, nodelink.MethodExplorerVisit, visit, nil); err != nil {
		s.dependencies.Logger.Debug("a computer still waits for files that do not come", "device", deviceID, "error", err)
	}
}

func (s *Service) needPhoneWhereItGoes(ctx context.Context, deviceID, jobID string) error {
	if !isPerson(ctx) {
		return nil
	}
	var known nodelink.ExplorerJobs
	if err := s.ask(ctx, deviceID, nodelink.MethodExplorerJobs, nil, &known); err != nil {
		return err
	}
	index := slices.IndexFunc(known.Items, func(job nodelink.ExplorerJob) bool { return job.ID == jobID })
	if index < 0 || known.Items[index].ToDeviceID == "" {
		return nil
	}
	return s.needPhoneToChange(ctx, known.Items[index].ToDeviceID)
}

func answering[Asked any](answer func(ctx context.Context, asked Asked) (any, error)) nodelink.Handler {
	return func(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
		var asked Asked
		if json.Unmarshal(body, &asked) != nil {
			return nil, errNotValid
		}
		return answer(ctx, asked)
	}
}

func (s *Service) callAnother(ctx context.Context, deviceID, method string, wait time.Duration, parameters, result any) error {
	ctx, cancel := context.WithTimeout(ctx, wait)
	defer cancel()
	err := s.dependencies.Nodes.Call(ctx, deviceID, method, parameters, result)
	var said *nodelink.Error
	if err == nil || errors.As(err, &said) {
		return err
	}
	return errNotLinked
}

func (s *Service) visitFor(senderID string) nodelink.Handler {
	return answering(func(ctx context.Context, asked nodelink.ExplorerThere) (any, error) {
		asked.Visit.SenderID = senderID
		wait := patience
		if asked.Visit.Length > 0 {
			wait = piecePatience
		}
		defer s.tickets.giveUp(asked.Visit.Ticket, senderID)
		var seen nodelink.ExplorerSeen
		return seen, s.callAnother(ctx, asked.DeviceID, nodelink.MethodExplorerVisit, wait, asked.Visit, &seen)
	})
}

func (s *Service) introduce(senderID string) nodelink.Handler {
	return answering(func(ctx context.Context, asked nodelink.ExplorerMeet) (any, error) {
		device, err := s.dependencies.Devices.Find(ctx, asked.DeviceID)
		if err != nil || !device.Address.IsValid() {
			return nil, errNotLinked
		}
		var opened nodelink.ExplorerOpenDoor
		if err := s.callAnother(ctx, asked.DeviceID, nodelink.MethodExplorerDoor, patience, nodelink.ExplorerDoor{Guest: asked.Guest, SenderID: senderID, Address: device.Address}, &opened); err != nil {
			return nil, err
		}
		address := url.URL{Scheme: "http", Host: netip.AddrPortFrom(device.Address, opened.Port).String()}
		return nodelink.ExplorerMet{ComputerURL: address.String(), SenderKey: opened.SenderKey, ReceiverKey: opened.ReceiverKey}, nil
	})
}

func (s *Service) relay(senderID string) nodelink.Handler {
	return answering(func(_ context.Context, asked nodelink.ExplorerRelay) (any, error) {
		if asked.DeviceID == "" || asked.DeviceID == senderID || asked.Length < 1 || asked.Length > nodelink.LargestExplorerPiece {
			return nil, errNotValid
		}
		ticket, err := s.tickets.relay(senderID, asked.DeviceID, asked.Length)
		if err != nil {
			return nil, errManyPieces
		}
		return nodelink.ExplorerTicket{Ticket: ticket}, nil
	})
}

func (s *Service) handContent(response http.ResponseWriter, request *http.Request) {
	caller, _ := identity.FromContext(request.Context())
	wanted, isKnown := s.tickets.collect(chi.URLParam(request, "ticket"), caller.DeviceID)
	if !isKnown {
		httperror.WriteFor(response, request, http.StatusNotFound, "no file waits here for this device")
		return
	}
	defer wanted.finish()
	content, err := wanted.wait(request.Context())
	if err != nil {
		httperror.WriteFor(response, request, http.StatusGatewayTimeout, "the other computer did not send the file in time")
		return
	}
	response.Header().Set("Content-Type", binaryType)
	response.Header().Set("Cache-Control", "no-store")
	response.Header().Set("Content-Length", strconv.FormatInt(wanted.length, 10))
	if _, err := io.CopyN(deadline.NewResponse(response, quietFor), content, wanted.length); err != nil {
		s.dependencies.Logger.Debug("a piece of a file did not reach the other computer", "device", caller.DeviceID, "error", err)
	}
}
