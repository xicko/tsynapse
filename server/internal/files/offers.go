package files

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"net/url"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/files/store"
	"github.com/xicko/tsynapse/server/internal/identity"
)

const (
	offerAction   = "file.offer"
	offerLifetime = 5 * time.Minute
	offerOpen     = "open"
	offerClosed   = "closed"
	offerTaken    = "taken"
)

func (s *Service) offerFile(ctx context.Context, input *OfferInput) (*core.Output[FileOffer], error) {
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
	mediaType, err := knownMediaType(input.Body.MediaType)
	if err != nil {
		return nil, err
	}
	sum, err := hex.DecodeString(input.Body.SHA256)
	if err != nil {
		return nil, invalid("body.sha256", "must be lowercase hex", input.Body.SHA256)
	}
	recipient, err := s.findRecipient(ctx, caller, input.Body.RecipientID)
	if err != nil {
		return nil, err
	}
	if !recipient.ReceivesFiles || !recipient.FetchesStraight {
		return nil, errNotStraight
	}
	if address, err := s.addressOf(ctx, caller.DeviceID); err != nil || !address.IsValid() {
		return nil, errors.Join(err, errNoAddressHere)
	}
	offer, err := s.openOffer(ctx, wantedOffer(caller, input, mediaType, sum))
	if err != nil {
		return nil, err
	}
	if offer.TakenAt == nil {
		s.dependencies.Push.Nudge(recipient.ID, core.NudgeOffers)
		if err := s.dependencies.Audit.Record(ctx, offerAction, recipient.ID, core.Succeeded); err != nil {
			s.dependencies.Logger.Error("record an offer", "device", recipient.ID, "error", err)
		}
	}
	return s.tellSender(ctx, offer)
}

func wantedOffer(caller identity.Caller, input *OfferInput, mediaType string, sum []byte) store.CreateOfferParams {
	wanted := store.CreateOfferParams{
		SenderID:    caller.DeviceID,
		RecipientID: input.Body.RecipientID,
		TransferKey: input.IdempotencyKey,
		Name:        input.Body.Name,
		MediaType:   mediaType,
		SizeBytes:   input.Body.SizeBytes,
		Sha256:      sum,
		Port:        input.Body.Port,
		FetchKey:    rand.Text(),
		ProofKey:    rand.Text(),
	}
	if group := input.Body.Group; group != nil {
		wanted.GroupKey, wanted.GroupName, wanted.GroupCount, wanted.Folder = &group.Key, &group.Name, &group.Count, group.Folder
	}
	return wanted
}

func (s *Service) openOffer(ctx context.Context, wanted store.CreateOfferParams) (offer store.FileOffer, err error) {
	wanted.Now = s.dependencies.Now()
	wanted.OpenUntil = wanted.Now.Add(offerLifetime)
	err = pgx.BeginFunc(ctx, s.dependencies.Database, func(transaction pgx.Tx) error {
		queries := store.New(transaction)
		if wanted.ID, err = idForOffer(ctx, queries, wanted); err != nil {
			return err
		}
		offer, err = queries.LockOffer(ctx, store.LockOfferParams{SenderID: wanted.SenderID, TransferKey: wanted.TransferKey})
		if errors.Is(err, pgx.ErrNoRows) {
			if offer, err = queries.CreateOffer(ctx, wanted); err != nil {
				return fmt.Errorf("store the offer: %w", err)
			}
			return nil
		}
		if err != nil {
			return fmt.Errorf("look for the offer: %w", err)
		}
		if !offeredAs(offer).isRepeatedBy(wantedAs(wanted)) {
			return errReused
		}
		if offer.TakenAt != nil {
			return nil
		}
		fetchKey, proofKey := wanted.FetchKey, wanted.ProofKey
		if stateOf(offer, wanted.Now) == offerOpen && offer.Port == wanted.Port {
			fetchKey, proofKey = *offer.FetchKey, *offer.ProofKey
		}
		offer, err = queries.ReopenOffer(ctx, store.ReopenOfferParams{
			ID: offer.ID, Port: wanted.Port, FetchKey: fetchKey, ProofKey: proofKey, OpenUntil: wanted.OpenUntil, Now: wanted.Now,
		})
		if err != nil {
			return fmt.Errorf("open the offer again: %w", err)
		}
		return nil
	})
	return offer, err
}

func wantedAs(wanted store.CreateOfferParams) sending {
	return sending{recipientID: &wanted.RecipientID, size: wanted.SizeBytes, sha256: wanted.Sha256}
}

func offeredAs(offer store.FileOffer) sending {
	return sending{recipientID: &offer.RecipientID, size: offer.SizeBytes, sha256: offer.Sha256}
}

func idForOffer(ctx context.Context, queries *store.Queries, wanted store.CreateOfferParams) (uuid.UUID, error) {
	begun, err := queries.GetRepeatedUpload(ctx, store.GetRepeatedUploadParams{
		DeviceID:       wanted.SenderID,
		IdempotencyKey: wanted.TransferKey,
		MovedAfter:     wanted.Now.Add(-uploadLifetime),
		Now:            wanted.Now,
	})
	switch {
	case err == nil && !uploadedAs(begun).isRepeatedBy(wantedAs(wanted)):
		return uuid.Nil, errReused
	case err == nil && begun.CompletedAt != nil:
		return uuid.Nil, errOnHub
	case err == nil:
		return begun.ID, nil
	case !errors.Is(err, pgx.ErrNoRows):
		return uuid.Nil, fmt.Errorf("look for an upload of the same file: %w", err)
	}
	id, err := uuid.NewV7()
	if err != nil {
		return uuid.Nil, fmt.Errorf("name the offer: %w", err)
	}
	return id, nil
}

func (s *Service) renewOffer(ctx context.Context, input *OfferPathInput) (*core.Output[FileOffer], error) {
	caller, id, err := s.offerPath(ctx, input)
	if err != nil {
		return nil, err
	}
	now := s.dependencies.Now()
	offer, err := s.findOffer(ctx, id, caller.DeviceID)
	if err != nil {
		return nil, err
	}
	if offer.SenderID != caller.DeviceID {
		return nil, errNoOffer
	}
	if stateOf(offer, now) == offerOpen && offer.OpenUntil.Before(now.Add(offerLifetime/2)) {
		until := now.Add(offerLifetime)
		if err := s.queries.RenewOffer(ctx, store.RenewOfferParams{ID: id, OpenUntil: until, Now: now}); err != nil {
			return nil, fmt.Errorf("keep the offer open: %w", err)
		}
		offer.OpenUntil = &until
	}
	return s.tellSender(ctx, offer)
}

func (s *Service) getOffer(ctx context.Context, input *OfferPathInput) (*core.Output[OfferedFile], error) {
	caller, id, err := s.offerPath(ctx, input)
	if err != nil {
		return nil, err
	}
	offer, err := s.findOffer(ctx, id, caller.DeviceID)
	if err != nil {
		return nil, err
	}
	if offer.RecipientID != caller.DeviceID {
		return nil, errNoOffer
	}
	source, err := s.sourceOf(ctx, offer)
	if err != nil {
		return nil, err
	}
	return &core.Output[OfferedFile]{Body: OfferedFile{ID: offer.ID.String(), State: stateOf(offer, s.dependencies.Now()), Source: source}}, nil
}

func (s *Service) withdrawOffer(ctx context.Context, input *OfferPathInput) (*core.Empty, error) {
	caller, id, err := s.offerPath(ctx, input)
	if err != nil {
		return nil, err
	}
	err = s.queries.CloseOffer(ctx, store.CloseOfferParams{ID: id, SenderID: caller.DeviceID, Now: s.dependencies.Now()})
	if err != nil {
		return nil, fmt.Errorf("close the offer: %w", err)
	}
	return nil, nil
}

func (s *Service) offerPath(ctx context.Context, input *OfferPathInput) (identity.Caller, uuid.UUID, error) {
	caller, found := identity.FromContext(ctx)
	if !found {
		return caller, uuid.Nil, errUnknown
	}
	id, err := uuid.Parse(input.OfferID)
	if err != nil {
		return caller, uuid.Nil, errNoOffer
	}
	return caller, id, nil
}

func (s *Service) findOffer(ctx context.Context, id uuid.UUID, deviceID string) (store.FileOffer, error) {
	offer, err := s.queries.GetOffer(ctx, store.GetOfferParams{ID: id, DeviceID: deviceID})
	if errors.Is(err, pgx.ErrNoRows) {
		return offer, errNoOffer
	}
	if err != nil {
		return offer, fmt.Errorf("read the offer: %w", err)
	}
	return offer, nil
}

func stateOf(offer store.FileOffer, now time.Time) string {
	switch {
	case offer.TakenAt != nil:
		return offerTaken
	case offer.OpenUntil != nil && offer.OpenUntil.After(now):
		return offerOpen
	default:
		return offerClosed
	}
}

func (s *Service) tellSender(ctx context.Context, offer store.FileOffer) (*core.Output[FileOffer], error) {
	told := FileOffer{ID: offer.ID.String(), State: stateOf(offer, s.dependencies.Now()), Problem: offer.Problem}
	if told.State != offerOpen {
		return &core.Output[FileOffer]{Body: told}, nil
	}
	told.FetchKey, told.ProofKey = *offer.FetchKey, *offer.ProofKey
	address, err := s.addressOf(ctx, offer.RecipientID)
	if err != nil {
		return nil, err
	}
	if address.IsValid() {
		told.RecipientAddress = address.String()
	}
	return &core.Output[FileOffer]{Body: told}, nil
}

func (s *Service) sourceOf(ctx context.Context, offer store.FileOffer) (*OfferSource, error) {
	if stateOf(offer, s.dependencies.Now()) != offerOpen {
		return nil, nil
	}
	address, err := s.addressOf(ctx, offer.SenderID)
	if err != nil || !address.IsValid() {
		return nil, err
	}
	place := url.URL{Scheme: "http", Host: net.JoinHostPort(address.String(), strconv.Itoa(int(offer.Port)))}
	return &OfferSource{URL: place.String(), FetchKey: *offer.FetchKey, ProofKey: *offer.ProofKey}, nil
}

func (s *Service) addressOf(ctx context.Context, deviceID string) (netip.Addr, error) {
	device, err := s.dependencies.Devices.Find(ctx, deviceID)
	if errors.Is(err, core.ErrNotFound) {
		return netip.Addr{}, nil
	}
	return device.Address, err
}

func (s *Service) listOffers(ctx context.Context, recipientID string, after uuid.UUID, limit int64) ([]waitingRow, error) {
	rows, err := s.queries.ListOpenOffers(ctx, store.ListOpenOffersParams{RecipientID: recipientID, After: after, Now: s.dependencies.Now(), RowLimit: limit})
	if err != nil {
		return nil, fmt.Errorf("list the files that are offered to a device: %w", err)
	}
	offered := make([]waitingRow, 0, len(rows))
	for _, row := range rows {
		source, err := s.sourceOf(ctx, row)
		if err != nil {
			return nil, err
		}
		if source != nil {
			offered = append(offered, waitingRow{id: row.ID, file: waitingFromOffer(row, source)})
		}
	}
	return offered, nil
}

func waitingFromOffer(offer store.FileOffer, source *OfferSource) WaitingFile {
	waiting := WaitingFile{
		File: File{
			ID:          offer.ID.String(),
			DeviceID:    offer.SenderID,
			Name:        offer.Name,
			MediaType:   offer.MediaType,
			SizeBytes:   offer.SizeBytes,
			SHA256:      hex.EncodeToString(offer.Sha256),
			CreatedAt:   offer.CreatedAt,
			RecipientID: &offer.RecipientID,
			Folder:      offer.Folder,
		},
		Offer: source,
	}
	if offer.GroupKey != nil && offer.GroupName != nil && offer.GroupCount != nil {
		waiting.GroupKey, waiting.GroupName, waiting.GroupCount = *offer.GroupKey, *offer.GroupName, *offer.GroupCount
	}
	return waiting
}

func (s *Service) answerOffer(ctx context.Context, report store.ReportDeliveryParams) (known bool, err error) {
	taken, arrived := false, false
	err = pgx.BeginFunc(ctx, s.dependencies.Database, func(transaction pgx.Tx) error {
		queries := store.New(transaction)
		answered, err := queries.AnswerOffer(ctx, store.AnswerOfferParams(report))
		if err != nil {
			return err
		}
		for _, offer := range answered {
			known = true
			if offer.TakenAt == nil {
				continue
			}
			taken = true
			arrived, err = recordArrival(ctx, queries, store.RecordArrivalParams{
				RecipientID: offer.RecipientID,
				SenderID:    offer.SenderID,
				TransferKey: offer.TransferKey,
				Name:        offer.Name,
				SizeBytes:   offer.SizeBytes,
				Way:         wayDirect,
				ArrivedAt:   report.Now,
				GroupKey:    offer.GroupKey,
				GroupName:   offer.GroupName,
				GroupCount:  offer.GroupCount,
			})
			if err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return false, fmt.Errorf("store the answer to an offer: %w", err)
	}
	if arrived {
		s.publishArrived(report.RecipientID)
	}
	if taken {
		_, err = s.discard(ctx, report.ID)
		return true, err
	}
	if known {
		return true, nil
	}
	return s.wasAnswered(ctx, report)
}

func (s *Service) wasAnswered(ctx context.Context, report store.ReportDeliveryParams) (bool, error) {
	offer, err := s.findOffer(ctx, report.ID, report.RecipientID)
	if errors.Is(err, errNoOffer) {
		return false, nil
	}
	return err == nil && offer.RecipientID == report.RecipientID, err
}

func (s *Service) uploadID(ctx context.Context, senderID string, described description) (uuid.UUID, error) {
	if key := described.idempotencyKey; key != nil {
		offered, err := s.queries.FindOffer(ctx, store.FindOfferParams{SenderID: senderID, TransferKey: *key})
		if err == nil && !offeredAs(offered).isRepeatedBy(sending{recipientID: described.recipientID, size: described.size, sha256: described.sha256}) {
			return uuid.Nil, errReused
		}
		if err == nil {
			return offered.ID, nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return uuid.Nil, fmt.Errorf("look for an offer of the same file: %w", err)
		}
	}
	id, err := uuid.NewV7()
	if err != nil {
		return uuid.Nil, fmt.Errorf("name the upload: %w", err)
	}
	return id, nil
}

func (s *Service) forgetOffers(ctx context.Context, now time.Time) error {
	if err := s.queries.CloseSilentOffers(ctx, now); err != nil {
		return fmt.Errorf("close the offers of senders that went away: %w", err)
	}
	if err := s.queries.ForgetOffers(ctx, now.Add(-uploadLifetime)); err != nil {
		return fmt.Errorf("forget old offers: %w", err)
	}
	return nil
}
