package files

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/files/store"
	"github.com/xicko/tsynapse/server/internal/nodelink"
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
	}
}

func (s *Service) nudge(ctx context.Context, recipientID string) {
	if !slices.Contains(s.dependencies.Nodes.WithCapability(nodelink.CapabilityFiles), recipientID) {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, nudgeTimeout)
	defer cancel()
	if err := s.dependencies.Nodes.Call(ctx, recipientID, nodelink.MethodFilesLook, struct{}{}, nil); err != nil {
		s.dependencies.Logger.Warn("tell a computer about a file", "device", recipientID, "error", err)
	}
}

func (s *Service) waitingFor(ctx context.Context, recipientID string, body json.RawMessage) (nodelink.WaitingFiles, error) {
	after, err := readFilesAfter(body)
	if err != nil {
		return nodelink.WaitingFiles{}, nodelink.Errorf(nodelink.CodeInvalid, "the request is not valid")
	}
	rows, err := s.queries.ListWaitingFiles(ctx, store.ListWaitingFilesParams{
		RecipientID: recipientID,
		After:       after,
		Now:         s.dependencies.Now(),
		RowLimit:    waitingLimit,
	})
	if err != nil {
		return nodelink.WaitingFiles{}, fmt.Errorf("list the files for a computer: %w", err)
	}
	waiting := nodelink.WaitingFiles{Items: make([]nodelink.WaitingFile, 0, len(rows)), More: len(rows) == waitingLimit}
	for _, row := range rows {
		file := nodelink.WaitingFile{
			FileID:    row.ID.String(),
			SenderID:  row.DeviceID,
			Name:      row.Name,
			SizeBytes: row.SizeBytes,
			SHA256:    hex.EncodeToString(row.Sha256),
		}
		if row.IdempotencyKey != nil {
			file.Key = *row.IdempotencyKey
		}
		waiting.Items = append(waiting.Items, file)
	}
	return waiting, nil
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
	parameters := store.ReportDeliveryParams{ID: id, RecipientID: recipientID, Now: s.dependencies.Now()}
	if report.Problem != "" {
		characters := []rune(report.Problem)
		problem := string(characters[:min(len(characters), longestProblem)])
		parameters.Problem = &problem
	}
	changed, err := s.queries.ReportDelivery(ctx, parameters)
	if err != nil {
		return fmt.Errorf("store a delivery: %w", err)
	}
	if changed > 0 {
		s.dependencies.Events.Publish(events.FileUpdated, events.FileData{FileID: report.FileID})
	}
	return nil
}
