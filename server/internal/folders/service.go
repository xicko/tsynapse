package folders

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/sync/singleflight"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/folders/store"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	createAction = "folder.create"
	updateAction = "folder.update"
	removeAction = "folder.remove"

	uniqueViolation = "23505"
	mostFolders     = 50
	refusedKind     = "folder-refused"
	joinKind        = "folder-needs-join"
	notTrusted      = "this computer may not sync folders. Allow it first"
)

type Service struct {
	dependencies core.Dependencies
	queries      *store.Queries
	trust        core.Trust
	turn         chan struct{}

	news    chan struct{}
	asking  singleflight.Group
	mutex   sync.Mutex
	judged  judged
	seldom  seldom
	waiting map[string]bool
	judge   bool
	trusted map[string]bool
}

func New(dependencies core.Dependencies) *Service {
	return &Service{
		dependencies: dependencies,
		queries:      store.New(dependencies.Database),
		turn:         make(chan struct{}, 1),
		news:         make(chan struct{}, 1),
		waiting:      map[string]bool{},
	}
}

func (s *Service) UseTrust(trust core.Trust) {
	s.trust = trust
}

func (s *Service) takeTurn(ctx context.Context) (release func(), err error) {
	select {
	case s.turn <- struct{}{}:
		return func() { <-s.turn }, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (s *Service) list(ctx context.Context, _ *core.Empty) (*core.Output[FolderList], error) {
	rows, err := s.queries.ListFolders(ctx)
	if err != nil {
		return nil, fmt.Errorf("list the folders: %w", err)
	}
	items, err := s.describe(ctx, rows)
	if err != nil {
		return nil, err
	}
	return &core.Output[FolderList]{Body: FolderList{Items: items}}, nil
}

func (s *Service) describe(ctx context.Context, rows []store.Folder) ([]Folder, error) {
	ids := make([]uuid.UUID, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
	}
	computers, err := s.queries.ListFolderComputers(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("list the computers of the folders: %w", err)
	}
	trusted, err := s.whoIsTrusted(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]Folder, 0, len(rows))
	for _, row := range rows {
		item := Folder{ID: row.ID.String(), Name: row.Name, CreatedAt: row.CreatedAt.UTC(), Computers: []FolderComputer{}}
		for _, computer := range computers {
			if computer.FolderID != row.ID {
				continue
			}
			shown := FolderComputer{NodeID: computer.NodeID, Path: computer.Path, Kept: computer.IsKept, Problem: textOf(computer.Problem, computer.EngineProblem)}
			if _, isTrusted := trusted[computer.NodeID]; !isTrusted {
				shown.Problem = notTrusted
			}
			shown.Kept = shown.Kept && shown.Problem == ""
			item.Computers = append(item.Computers, shown)
		}
		items = append(items, item)
	}
	return items, nil
}

func textOf(texts ...*string) string {
	for _, text := range texts {
		if text != nil && *text != "" {
			return *text
		}
	}
	return ""
}

func (s *Service) checkPlaces(ctx context.Context, input *folderChecksInput) (*core.Output[FolderCheckList], error) {
	checks, err := s.check(ctx, "", strings.TrimSpace(input.Body.Name), input.Body.Computers)
	if err != nil {
		return nil, err
	}
	return &core.Output[FolderCheckList]{Body: FolderCheckList{Items: checks}}, nil
}

func (s *Service) create(ctx context.Context, input *createFolderInput) (*core.Created[Folder], error) {
	name, err := nameFrom(input.Body.Name)
	if err != nil {
		return nil, err
	}
	release, err := s.takeTurn(ctx)
	if err != nil {
		return nil, err
	}
	defer release()
	known, err := s.queries.ListFolders(ctx)
	if err != nil {
		return nil, fmt.Errorf("list the folders: %w", err)
	}
	if len(known) >= mostFolders {
		return nil, huma.Error409Conflict(fmt.Sprintf("there are %d folders already, and more are too many", mostFolders))
	}
	places, err := s.places(ctx, "", name, input.Body.Computers, false, input.Body.Join)
	if err != nil {
		return nil, err
	}
	if err := s.needPhoneToPlace(ctx, store.Folder{Name: name}, nil, nil, places); err != nil {
		return nil, err
	}
	var row store.Folder
	now := s.dependencies.Now()
	err = pgx.BeginFunc(ctx, s.dependencies.Database, func(transaction pgx.Tx) error {
		queries := s.queries.WithTx(transaction)
		var err error
		if row, err = queries.AddFolder(ctx, store.AddFolderParams{ID: core.IDAt(now), Name: name, CreatedAt: now}); err != nil {
			return err
		}
		return addComputers(ctx, queries, row.ID, now, places)
	})
	if err != nil {
		return nil, storeProblem(err)
	}
	s.changed(ctx, createAction, row.ID, joinedNodes(places))
	items, err := s.describe(ctx, []store.Folder{row})
	if err != nil {
		return nil, err
	}
	return &core.Created[Folder]{Location: "/api/v1/folders/" + items[0].ID, Body: items[0]}, nil
}

func (s *Service) update(ctx context.Context, input *updateFolderInput) (*core.Output[Folder], error) {
	release, err := s.takeTurn(ctx)
	if err != nil {
		return nil, err
	}
	defer release()
	row, held, err := s.find(ctx, input.FolderID)
	if err != nil {
		return nil, err
	}
	if input.Body.Name != "" {
		if row.Name, err = nameFrom(input.Body.Name); err != nil {
			return nil, err
		}
	}
	stay, joining, leaving := compare(held, input.Body.Computers)
	places, err := s.places(ctx, row.ID.String(), row.Name, joining, stay > 0, input.Body.Join)
	if err != nil {
		return nil, err
	}
	if err := s.needPhoneToPlace(ctx, row, held, leaving, places); err != nil {
		return nil, err
	}
	now := s.dependencies.Now()
	err = pgx.BeginFunc(ctx, s.dependencies.Database, func(transaction pgx.Tx) error {
		queries := s.queries.WithTx(transaction)
		if err := queries.RenameFolder(ctx, store.RenameFolderParams{ID: row.ID, Name: row.Name}); err != nil {
			return err
		}
		if err := queries.TakeOutFolderComputers(ctx, store.TakeOutFolderComputersParams{FolderID: row.ID, NodeIds: leaving}); err != nil {
			return err
		}
		return addComputers(ctx, queries, row.ID, now, places)
	})
	if err != nil {
		return nil, storeProblem(err)
	}
	s.changed(ctx, updateAction, row.ID, slices.Concat(nodesOf(held), joinedNodes(places)))
	items, err := s.describe(ctx, []store.Folder{row})
	if err != nil {
		return nil, err
	}
	return &core.Output[Folder]{Body: items[0]}, nil
}

func compare(held []store.ListFolderComputersRow, wanted []FolderPlace) (stay int, joining []FolderPlace, leaving []string) {
	if len(wanted) == 0 {
		return len(held), nil, []string{}
	}
	leaving = []string{}
	for _, computer := range held {
		stays := slices.ContainsFunc(wanted, func(place FolderPlace) bool { return isSamePlace(computer, place) })
		if stays {
			stay++
		} else {
			leaving = append(leaving, computer.NodeID)
		}
	}
	for _, place := range wanted {
		if !slices.ContainsFunc(held, func(computer store.ListFolderComputersRow) bool { return isSamePlace(computer, place) }) {
			joining = append(joining, place)
		}
	}
	return stay, joining, leaving
}

func isSamePlace(computer store.ListFolderComputersRow, place FolderPlace) bool {
	return computer.NodeID == place.NodeID && !place.Again && (place.Path == "" || place.Path == computer.Path)
}

func (s *Service) remove(ctx context.Context, input *folderInput) (*core.Empty, error) {
	release, err := s.takeTurn(ctx)
	if err != nil {
		return nil, err
	}
	defer release()
	row, held, err := s.find(ctx, input.FolderID)
	if err != nil {
		return nil, err
	}
	if _, err := s.queries.RemoveFolder(ctx, row.ID); err != nil {
		return nil, fmt.Errorf("remove a folder: %w", err)
	}
	s.changed(ctx, removeAction, row.ID, nodesOf(held))
	return nil, nil
}

func (s *Service) find(ctx context.Context, folderID string) (store.Folder, []store.ListFolderComputersRow, error) {
	id, err := uuid.Parse(folderID)
	if err != nil {
		return store.Folder{}, nil, huma.Error422UnprocessableEntity("the id of the folder is not valid")
	}
	row, err := s.queries.FindFolder(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return store.Folder{}, nil, huma.Error404NotFound("this folder is not known")
	}
	if err != nil {
		return store.Folder{}, nil, fmt.Errorf("find a folder: %w", err)
	}
	held, err := s.queries.ListFolderComputers(ctx, []uuid.UUID{id})
	if err != nil {
		return store.Folder{}, nil, fmt.Errorf("list the computers of a folder: %w", err)
	}
	return row, held, nil
}

func nodesOf(held []store.ListFolderComputersRow) []string {
	nodeIDs := make([]string, 0, len(held))
	for _, computer := range held {
		nodeIDs = append(nodeIDs, computer.NodeID)
	}
	return nodeIDs
}

func joinedNodes(places []chosenPlace) []string {
	nodeIDs := make([]string, 0, len(places))
	for _, place := range places {
		nodeIDs = append(nodeIDs, place.nodeID)
	}
	return nodeIDs
}

func nameFrom(text string) (string, error) {
	name := strings.TrimSpace(text)
	if name == "" {
		return "", huma.Error422UnprocessableEntity("the folder needs a name")
	}
	return name, nil
}

type chosenPlace struct {
	nodeID       string
	path         string
	mayHoldFiles bool
}

func addComputers(ctx context.Context, queries *store.Queries, folderID uuid.UUID, now time.Time, places []chosenPlace) error {
	for order, place := range places {
		if err := queries.AddFolderComputer(ctx, store.AddFolderComputerParams{
			FolderID: folderID, NodeID: place.nodeID, Path: place.path, Joining: core.OrderedIDAt(now, order), MayHoldFiles: place.mayHoldFiles, AddedAt: now,
		}); err != nil {
			return err
		}
	}
	return nil
}

func storeProblem(err error) error {
	var refused *pgconn.PgError
	if errors.As(err, &refused) && refused.Code == uniqueViolation {
		return core.Problem(409, refusedKind, "another folder lies at the same place on one of these computers")
	}
	return fmt.Errorf("store a folder: %w", err)
}

func (s *Service) changed(ctx context.Context, action string, folderID uuid.UUID, nodeIDs []string) {
	if err := s.dependencies.Audit.Record(ctx, action, folderID.String(), core.Succeeded); err != nil {
		s.dependencies.Logger.Error("record a change of a folder", "folder", folderID, "error", err)
	}
	s.dependencies.Events.Publish(events.FoldersUpdated, nil)
	s.askToLook(nodeIDs...)
}

func (s *Service) LinkHandlers(nodeID string) map[string]nodelink.Handler {
	return map[string]nodelink.Handler{
		nodelink.MethodFoldersWanted: func(ctx context.Context, _ json.RawMessage, _ *nodelink.Stream) (any, error) {
			return s.wanted(ctx, nodeID)
		},
		nodelink.MethodFoldersReport: func(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
			return struct{}{}, s.report(ctx, nodeID, body)
		},
	}
}
