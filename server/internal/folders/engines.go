package folders

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/netip"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/folders/store"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	lookTimeout    = 10 * time.Second
	longestProblem = 300
)

func (s *Service) Run(ctx context.Context) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-s.news:
			s.follow(ctx)
		}
	}
}

func (s *Service) NodeChanged(context.Context, string, []nodelink.Capability) {
	s.mutex.Lock()
	s.judge = true
	s.mutex.Unlock()
	s.ring()
}

func (s *Service) askToLook(nodeIDs ...string) {
	s.mutex.Lock()
	for _, nodeID := range nodeIDs {
		s.waiting[nodeID] = true
	}
	s.mutex.Unlock()
	s.ring()
}

func (s *Service) ring() {
	select {
	case s.news <- struct{}{}:
	default:
	}
}

func (s *Service) follow(ctx context.Context) {
	s.mutex.Lock()
	waiting, judge := s.waiting, s.judge
	s.waiting, s.judge = map[string]bool{}, false
	s.mutex.Unlock()
	if judge {
		if err := s.judgeAgain(ctx, waiting); err != nil && ctx.Err() == nil {
			s.dependencies.Logger.Error("look who may keep folders equal", "error", err)
		}
	}
	var group sync.WaitGroup
	for _, nodeID := range s.dependencies.Nodes.WithCapability(nodelink.CapabilityFolders) {
		if !waiting[nodeID] {
			continue
		}
		group.Go(func() {
			ctx, cancel := context.WithTimeout(ctx, lookTimeout)
			defer cancel()
			if err := s.dependencies.Nodes.Call(ctx, nodeID, nodelink.MethodFoldersLook, struct{}{}, nil); err != nil {
				s.dependencies.Logger.Info("a computer looks after its folders later", "node", nodeID, "reason", err)
			}
		})
	}
	group.Wait()
}

func (s *Service) judgeAgain(ctx context.Context, waiting map[string]bool) error {
	names, err := s.whoIsTrusted(ctx)
	if err != nil {
		return err
	}
	now := map[string]bool{}
	for nodeID := range names {
		now[nodeID] = true
	}
	before := s.trusted
	s.trusted = now
	if before == nil {
		return nil
	}
	for _, change := range [][2]map[string]bool{{before, now}, {now, before}} {
		for nodeID := range change[0] {
			if change[1][nodeID] {
				continue
			}
			beside, err := s.queries.ListNodesBesideNode(ctx, nodeID)
			if err != nil {
				return fmt.Errorf("find who shares folders with a computer: %w", err)
			}
			for _, other := range beside {
				waiting[other] = true
			}
		}
	}
	return nil
}

func (s *Service) wanted(ctx context.Context, nodeID string) (nodelink.FoldersWanted, error) {
	told := nodelink.FoldersWanted{Folders: []nodelink.WantedFolder{}}
	folders, err := s.queries.ListFoldersOfNode(ctx, nodeID)
	if err != nil {
		return told, fmt.Errorf("list the folders of a computer: %w", err)
	}
	if len(folders) == 0 {
		return told, nil
	}
	peers, err := s.peersOf(ctx, nodeID)
	if err != nil {
		return told, err
	}
	for _, folder := range folders {
		told.Folders = append(told.Folders, nodelink.WantedFolder{
			ID: folder.FolderID.String(), Joining: folder.Joining.String(), Name: folder.Name, Path: folder.Path,
			MayHoldFiles: folder.MayHoldFiles, Peers: slices.Concat([]nodelink.FolderPeer{}, peers[folder.FolderID]),
		})
	}
	return told, nil
}

func (s *Service) peersOf(ctx context.Context, nodeID string) (map[uuid.UUID][]nodelink.FolderPeer, error) {
	rows, err := s.queries.ListFolderPeers(ctx, nodeID)
	if err != nil {
		return nil, fmt.Errorf("list the computers beside a computer: %w", err)
	}
	trusted, err := s.whoIsTrusted(ctx)
	if err != nil {
		return nil, err
	}
	peers := map[uuid.UUID][]nodelink.FolderPeer{}
	for _, row := range rows {
		if _, isTrusted := trusted[row.NodeID]; !isTrusted {
			continue
		}
		peer := nodelink.FolderPeer{Name: row.NodeID, EngineID: row.EngineID}
		if device, err := s.dependencies.Devices.Find(ctx, row.NodeID); err == nil {
			peer.Name = device.DisplayName()
			if row.Port != nil && device.Address.IsValid() {
				peer.Address = netip.AddrPortFrom(device.Address, uint16(min(max(0, *row.Port), math.MaxUint16))).String()
			}
		}
		peers[row.FolderID] = append(peers[row.FolderID], peer)
	}
	return peers, nil
}

func (s *Service) report(ctx context.Context, nodeID string, body json.RawMessage) error {
	var told nodelink.FoldersReport
	if err := json.Unmarshal(body, &told); err != nil || told.EngineID != "" && !nodelink.IsFolderEngineID(told.EngineID) ||
		told.Port < 0 || told.Port > math.MaxUint16 || len(told.Folders) > mostFolders {
		return nodelink.Errorf(nodelink.CodeInvalid, "the report is not valid")
	}
	isNew := false
	if told.EngineID != "" {
		var port *int32
		if told.Port > 0 {
			listens := int32(told.Port)
			port = &listens
		}
		var err error
		if isNew, err = s.queries.NoteFolderEngine(ctx, store.NoteFolderEngineParams{NodeID: nodeID, EngineID: &told.EngineID, Port: port}); err != nil {
			return fmt.Errorf("note where the folders of a computer are kept equal: %w", err)
		}
	}
	changes, err := s.queries.NoteFolderEngineProblem(ctx, store.NoteFolderEngineProblemParams{NodeID: nodeID, Problem: problemFrom(told.Problem)})
	if err != nil {
		return fmt.Errorf("note why a computer keeps no folders equal: %w", err)
	}
	for _, folder := range told.Folders {
		changed, err := s.noteFolder(ctx, nodeID, folder)
		if err != nil {
			return err
		}
		changes += changed
	}
	if isNew {
		beside, err := s.queries.ListNodesBesideNode(ctx, nodeID)
		if err != nil {
			return fmt.Errorf("find who shares folders with a computer: %w", err)
		}
		s.askToLook(beside...)
	}
	if changes > 0 {
		s.dependencies.Events.Publish(events.FoldersUpdated, nil)
	}
	return nil
}

func (s *Service) noteFolder(ctx context.Context, nodeID string, told nodelink.FolderReport) (int64, error) {
	folderID, folderErr := uuid.Parse(told.ID)
	joining, joiningErr := uuid.Parse(told.Joining)
	if folderErr != nil || joiningErr != nil {
		return 0, nodelink.Errorf(nodelink.CodeInvalid, "the report is not valid")
	}
	problem := problemFrom(told.Problem)
	changed, err := s.queries.NoteFolderComputer(ctx, store.NoteFolderComputerParams{FolderID: folderID, NodeID: nodeID, Joining: joining, IsKept: problem == nil, Problem: problem})
	if err != nil {
		return 0, fmt.Errorf("note how a folder is on a computer: %w", err)
	}
	return changed, nil
}

func problemFrom(text string) *string {
	text = strings.Map(func(letter rune) rune {
		if unicode.IsControl(letter) {
			return ' '
		}
		return letter
	}, strings.ToValidUTF8(text, ""))
	if len(text) > longestProblem {
		text = strings.ToValidUTF8(text[:longestProblem], "")
	}
	if text = strings.TrimSpace(text); text == "" {
		return nil
	}
	return &text
}
