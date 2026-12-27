package files

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/files/store"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	nudgeTimeout   = 3 * time.Second
	waitingLimit   = 100
	longestProblem = 300
)

func (s *Service) LinkHandlers(nodeID string) map[string]nodelink.Handler {
	return map[string]nodelink.Handler{
		nodelink.MethodFilesWaiting: func(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
			return s.waitingFor(ctx, nodeID, body)
		},
		nodelink.MethodFilesDelivered: func(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
			return struct{}{}, s.reportDelivery(ctx, nodeID, body)
		},
		nodelink.MethodFilesReceived: func(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
			return struct{}{}, s.recordReceived(ctx, nodeID, body)
		},
	}
}

func (s *Service) nudge(ctx context.Context, recipientID string) {
	if !slices.Contains(s.dependencies.Nodes.WithCapability(nodelink.CapabilityFiles), recipientID) {
		s.nudgeApp(ctx, recipientID)
		return
	}
	ctx, cancel := context.WithTimeout(ctx, nudgeTimeout)
	defer cancel()
	if err := s.dependencies.Nodes.Call(ctx, recipientID, nodelink.MethodFilesLook, struct{}{}, nil); err != nil {
		s.dependencies.Logger.Warn("tell a computer about a file", "device", recipientID, "error", err)
	}
}

func (s *Service) nudgeApp(ctx context.Context, recipientID string) {
	recipient, err := s.dependencies.Devices.Find(ctx, recipientID)
	if err != nil {
		s.dependencies.Logger.Warn("tell a device about a file", "device", recipientID, "error", err)
		return
	}
	if recipient.ReceivesFiles {
		s.dependencies.Push.Nudge(recipientID, core.NudgeFiles)
	}
}

func (s *Service) waitingFor(ctx context.Context, recipientID string, body json.RawMessage) (nodelink.WaitingFiles, error) {
	after, err := readFilesAfter(body)
	if err != nil {
		return nodelink.WaitingFiles{}, nodelink.Errorf(nodelink.CodeInvalid, "the request is not valid")
	}
	rows, err := s.listWaiting(ctx, recipientID, after, waitingLimit)
	if err != nil {
		return nodelink.WaitingFiles{}, err
	}
	groups, err := groupNames(ctx, s.queries, rows)
	if err != nil {
		return nodelink.WaitingFiles{}, err
	}
	names := s.senderNames(ctx, rows)
	waiting := nodelink.WaitingFiles{Items: make([]nodelink.WaitingFile, 0, len(rows)), More: len(rows) == waitingLimit}
	for _, row := range rows {
		file := nodelink.WaitingFile{
			FileID:     row.ID.String(),
			SenderID:   row.DeviceID,
			SenderName: names[row.DeviceID],
			Name:       row.Name,
			SizeBytes:  row.SizeBytes,
			SHA256:     hex.EncodeToString(row.Sha256),
		}
		if row.IdempotencyKey != nil {
			file.Key = *row.IdempotencyKey
		}
		if row.GroupID != nil {
			group := groups[*row.GroupID]
			file.Group = &nodelink.FileGroup{Key: group.Key, Name: group.Name, Count: group.ExpectedCount}
			file.Folder = row.Folder
		}
		waiting.Items = append(waiting.Items, file)
	}
	return waiting, nil
}

func (s *Service) listWaiting(ctx context.Context, recipientID string, after uuid.UUID, limit int64) ([]store.File, error) {
	rows, err := s.queries.ListWaitingFiles(ctx, store.ListWaitingFilesParams{
		RecipientID: recipientID,
		After:       after,
		Now:         s.dependencies.Now(),
		RowLimit:    limit,
	})
	if err != nil {
		return nil, fmt.Errorf("list the files that wait for a device: %w", err)
	}
	return rows, nil
}

func (s *Service) senderNames(ctx context.Context, rows []store.File) map[string]string {
	if len(rows) == 0 {
		return nil
	}
	devices, err := s.dependencies.Devices.List(ctx)
	if err != nil {
		s.dependencies.Logger.Warn("name the senders of files", "error", err)
		return nil
	}
	names := make(map[string]string, len(devices))
	for _, device := range devices {
		names[device.ID] = device.DisplayName()
	}
	return names
}

func readFilesAfter(body json.RawMessage) (uuid.UUID, error) {
	var after nodelink.FilesAfter
	if err := json.Unmarshal(body, &after); err != nil || after.FileID == "" {
		return uuid.Nil, err
	}
	return uuid.Parse(after.FileID)
}

func (s *Service) reportDelivery(ctx context.Context, recipientID string, body json.RawMessage) error {
	var report nodelink.FileDelivered
	if err := json.Unmarshal(body, &report); err != nil {
		return nodelink.Errorf(nodelink.CodeInvalid, "the report is not valid")
	}
	id, err := uuid.Parse(report.FileID)
	if err != nil || !storable(report.Problem) {
		return nodelink.Errorf(nodelink.CodeInvalid, "the report is not valid")
	}
	_, err = s.noteDelivery(ctx, recipientID, id, report.Problem)
	return err
}

func (s *Service) noteDelivery(ctx context.Context, recipientID string, id uuid.UUID, problem string) (changed bool, err error) {
	parameters := store.ReportDeliveryParams{ID: id, RecipientID: recipientID, Now: s.dependencies.Now()}
	if problem != "" {
		shortened := shorten.First(problem, longestProblem)
		parameters.Problem = &shortened
	}
	changed, arrived, err := s.storeDelivery(ctx, parameters)
	if err != nil {
		return false, fmt.Errorf("store a delivery: %w", err)
	}
	if changed {
		s.dependencies.Events.Publish(events.FileUpdated, events.FileData{FileID: id.String()})
	}
	if arrived {
		s.publishArrived(recipientID)
	}
	if !changed {
		return s.answerOffer(ctx, parameters)
	}
	return true, nil
}
