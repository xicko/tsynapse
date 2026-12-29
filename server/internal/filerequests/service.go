package filerequests

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/node/private"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	tag           = "files"
	requestAction = "file.request"
	patience      = 10 * time.Second
	keptFor       = 7 * 24 * time.Hour
	largestFile   = 64 << 30
	forEveryone   = "hub"
)

var (
	errOlderNode = core.Problem(http.StatusConflict, "files:older-node", core.TooOld(core.ThisComputer, "send a file that somebody asks for"))
	errLargest   = huma.NewError(http.StatusRequestEntityTooLarge, "the file has more than 64 GB, which is the most that tsynapse moves")
)

type RequestFileInput struct {
	IdempotencyKey string `header:"Idempotency-Key" required:"true" pattern:"^[0-9A-Za-z_-]{8,64}$" doc:"Made up by the client for one request. The same request sent again with it does not send the file twice"`
	Body           struct {
		NodeID       string `json:"nodeId" minLength:"1" maxLength:"64" doc:"The computer that has the file"`
		Path         string `json:"path" minLength:"1" maxLength:"4096" doc:"The whole path of the file there"`
		To           string `json:"to,omitempty" maxLength:"255" doc:"The device that shall get it. Without it the calling device does"`
		LargestBytes int64  `json:"largestBytes,omitempty" minimum:"1" maximum:"68719476736" doc:"A larger file is not sent, and the answer tells its size, so that the owner can be asked first"`
	}
}

type FileRequest struct {
	Name        string `json:"name"`
	SizeBytes   int64  `json:"sizeBytes"`
	Sent        bool   `json:"sent" doc:"True when the computer sends the file now. False when it is larger than largestBytes, then nothing happens"`
	RecipientID string `json:"recipientId,omitempty" doc:"The device that receives the file by itself. Absent when the calling device does not receive files, then the file comes to the list of files for every device and stays for a week"`
}

type Service struct {
	dependencies core.Dependencies
}

func New(dependencies core.Dependencies) *Service {
	return &Service{dependencies: dependencies}
}

func (s *Service) Run(context.Context) error { return nil }

func (s *Service) Register(api huma.API, _ chi.Router) {
	huma.Register(api, core.Operation("request-file", http.MethodPost, "/file-requests", tag, "Ask a computer to send a file that lies there", http.StatusOK), s.request)
}

func (s *Service) request(ctx context.Context, input *RequestFileInput) (*core.Output[FileRequest], error) {
	caller, found := identity.FromContext(ctx)
	if !found {
		return nil, huma.Error401Unauthorized("the caller is unknown")
	}
	if caller.Login == "" {
		return nil, huma.Error403Forbidden("the files of a computer belong to a person, and this device has no owner")
	}
	body := input.Body
	recipientID, err := s.recipientOf(ctx, caller, body.To)
	if err != nil {
		return nil, err
	}
	if body.NodeID == recipientID || body.To == "" && body.NodeID == caller.DeviceID {
		return nil, huma.Error422UnprocessableEntity("the file is on this device already")
	}
	wanted := nodelink.FileRequest{
		Key:          input.IdempotencyKey,
		Path:         body.Path,
		RecipientID:  recipientID,
		KeepSeconds:  int64(keptFor / time.Second),
		LargestBytes: limitOf(body.LargestBytes),
	}
	promised, err := s.ask(ctx, caller, body.NodeID, wanted)
	if _, isRefused := errors.AsType[huma.StatusError](err); isRefused {
		return nil, err
	}
	if err == nil && promised.SizeBytes > largestFile {
		err = errLargest
	}
	if err != nil || !promised.TooLarge {
		s.record(ctx, body.NodeID, recipientID, err)
	}
	if nodelink.HasCode(err, nodelink.CodeUnknownMethod) {
		return nil, errOlderNode
	}
	if err != nil {
		return nil, core.NodeError(err)
	}
	return &core.Output[FileRequest]{Body: FileRequest{
		Name:        promised.Name,
		SizeBytes:   promised.SizeBytes,
		Sent:        !promised.TooLarge,
		RecipientID: recipientID,
	}}, nil
}

func (s *Service) ask(ctx context.Context, caller identity.Caller, nodeID string, wanted nodelink.FileRequest) (promised nodelink.FilePromised, err error) {
	isOther := nodeID != caller.DeviceID
	if isOther && private.IsPrivate(wanted.Path) {
		if err := s.needPhone(ctx, nodeID, wanted); err != nil {
			return promised, err
		}
		isOther = false
	}
	wanted.OnlyHarmless = isOther
	if promised, err = s.call(ctx, nodeID, wanted); err != nil || !promised.IsPrivate {
		return promised, err
	}
	if err := s.needPhone(ctx, nodeID, wanted); err != nil {
		return promised, err
	}
	wanted.OnlyHarmless = false
	return s.call(ctx, nodeID, wanted)
}

func (s *Service) call(ctx context.Context, nodeID string, wanted nodelink.FileRequest) (promised nodelink.FilePromised, err error) {
	ctx, cancel := context.WithTimeout(ctx, patience)
	defer cancel()
	err = s.dependencies.Nodes.Call(ctx, nodeID, nodelink.MethodFileRequest, wanted, &promised)
	return promised, err
}

func (s *Service) needPhone(ctx context.Context, nodeID string, wanted nodelink.FileRequest) error {
	return s.dependencies.Consents.Need(ctx, core.Consent{
		Kind: requestAction, Subject: []any{nodeID, wanted.Path, wanted.RecipientID}, Detail: wanted.Path,
		Says: wording.Say("Send a file that can hold a key or a login from %s", core.NameOf(ctx, s.dependencies.Devices, nodeID)),
	})
}

func limitOf(largestBytes int64) int64 {
	if largestBytes == 0 {
		return largestFile
	}
	return largestBytes
}

func (s *Service) recipientOf(ctx context.Context, caller identity.Caller, to string) (string, error) {
	if to != "" && to != caller.DeviceID {
		_, err := s.dependencies.Devices.Find(ctx, to)
		if errors.Is(err, core.ErrNotFound) {
			return "", huma.Error422UnprocessableEntity("validation failed", &huma.ErrorDetail{Location: "body.to", Message: "must be a device of the tailnet", Value: to})
		}
		return to, err
	}
	if slices.Contains(s.dependencies.Nodes.WithCapability(nodelink.CapabilityFiles), caller.DeviceID) {
		return caller.DeviceID, nil
	}
	device, err := s.dependencies.Devices.Find(ctx, caller.DeviceID)
	if err != nil && !errors.Is(err, core.ErrNotFound) {
		return "", err
	}
	if device.ReceivesFiles {
		return caller.DeviceID, nil
	}
	return "", nil
}

func (s *Service) record(ctx context.Context, nodeID, recipientID string, problem error) {
	outcome := core.Succeeded
	if problem != nil {
		outcome = core.Failed
	}
	if recipientID == "" {
		recipientID = forEveryone
	}
	target := nodeID + ":" + recipientID
	if err := s.dependencies.Audit.Record(ctx, requestAction, target, outcome); err != nil {
		s.dependencies.Logger.Error("record a request for a file", "target", target, "error", err)
	}
}
