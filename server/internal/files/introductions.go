package files

import (
	"context"
	"errors"
	"net/netip"
	"net/url"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/filename"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	introduceAction  = "file.introduce"
	introduceTimeout = 10 * time.Second
	shelfFolder      = "body.shelf.folder"
)

func (s *Service) introduceUpload(ctx context.Context, input *IntroduceInput) (*core.Output[Introduction], error) {
	caller, found := identity.FromContext(ctx)
	if !found {
		return nil, errUnknown
	}
	if !storable(input.Body.Name) {
		return nil, invalid("body.name", "must be plain text", nil)
	}
	if err := input.Body.Group.check(); err != nil {
		return nil, err
	}
	if input.Body.Shelf != nil && input.Body.Group != nil {
		return nil, invalid("body.shelf", "must not be in a group", nil)
	}
	if err := input.Body.Shelf.check(); err != nil {
		return nil, err
	}
	recipient, err := s.findRecipient(ctx, caller, input.Body.RecipientID)
	if err != nil {
		return nil, err
	}
	introduced, err := s.introduce(ctx, caller, recipient, input)
	outcome := core.Succeeded
	if err != nil {
		outcome = core.Failed
	}
	if auditErr := s.dependencies.Audit.Record(ctx, introduceAction, recipient.ID, outcome); auditErr != nil {
		s.dependencies.Logger.Error("record an introduction", "device", recipient.ID, "error", auditErr)
	}
	if err != nil {
		return nil, err
	}
	return &core.Output[Introduction]{Body: introduced}, nil
}

func (s *Service) findRecipient(ctx context.Context, sender identity.Caller, recipientID string) (core.Device, error) {
	if recipientID == sender.DeviceID {
		return core.Device{}, invalid("body.recipientId", "must be another device", recipientID)
	}
	recipient, err := s.dependencies.Devices.Find(ctx, recipientID)
	if errors.Is(err, core.ErrNotFound) {
		return core.Device{}, invalid("body.recipientId", "must be a device of the tailnet", recipientID)
	}
	return recipient, err
}

func (s *Service) introduce(ctx context.Context, sender identity.Caller, recipient core.Device, input *IntroduceInput) (Introduction, error) {
	if !recipient.Address.IsValid() {
		return Introduction{}, errNoAddress
	}
	ctx, cancel := context.WithTimeout(ctx, introduceTimeout)
	defer cancel()
	group, folder := input.Body.Group.forNode()
	var expected nodelink.FileExpected
	err := s.dependencies.Nodes.Call(ctx, recipient.ID, nodelink.MethodFilesExpect, nodelink.FileExpect{
		SenderID:   sender.DeviceID,
		SenderName: core.CallerName(ctx, s.dependencies.Devices, sender),
		Key:        input.IdempotencyKey,
		Name:       input.Body.Name,
		SizeBytes:  input.Body.SizeBytes,
		SHA256:     input.Body.SHA256,
		Address:    recipient.Address,
		Group:      group,
		Folder:     folder,
		Shelf:      input.Body.Shelf.forNode(),
	}, &expected)
	if err != nil {
		return Introduction{}, core.NodeError(err)
	}
	address := url.URL{Scheme: "http", Host: netip.AddrPortFrom(recipient.Address, expected.Port).String()}
	return Introduction{
		ComputerURL: address.String(),
		UploadID:    expected.UploadID,
		SenderKey:   expected.SenderKey,
		ReceiverKey: expected.ReceiverKey,
		ExpiresAt:   expected.ExpiresAt,
		Shelved:     expected.Shelved,
	}, nil
}

func (p *ShelfPlace) check() error {
	if p == nil || p.Folder == "" {
		return nil
	}
	switch {
	case p.Kind != nodelink.ShelfCamera:
		return invalid(shelfFolder, "is only for the camera", nil)
	case !storable(p.Folder):
		return invalid(shelfFolder, "must be plain text", nil)
	case !filename.IsFolder(p.Folder):
		return invalid(shelfFolder, "must be names split by single slashes, without . and ..", nil)
	}
	return nil
}

func (p *ShelfPlace) forNode() *nodelink.FileShelf {
	if p == nil {
		return nil
	}
	return &nodelink.FileShelf{Kind: p.Kind, Folder: p.Folder, TakenAt: p.TakenAt}
}
