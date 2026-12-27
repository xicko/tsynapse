package agent

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/git"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	pushFolder       = "tsyn-push-"
	packPatience     = 25 * time.Second
	pushPatience     = 90 * time.Second
	filesNamedInPush = 50
)

var (
	neededToSignIn = []string{"SSH_AUTH_SOCK", "DBUS_SESSION_BUS_ADDRESS", "HTTP_PROXY", "HTTPS_PROXY", "ALL_PROXY", "NO_PROXY"}

	omittedReasons = map[git.Reason]string{
		git.TooLarge: nodelink.OmittedLarge, git.LooksSecret: nodelink.OmittedSecret, git.NeedsFilter: nodelink.OmittedFilter, git.OwnRepository: nodelink.OmittedRepository,
	}
)

func signingIn(inherited []string) []string {
	return slices.DeleteFunc(slices.Clone(inherited), func(entry string) bool {
		name, _, _ := strings.Cut(entry, "=")
		return !slices.Contains(neededToSignIn, strings.ToUpper(name))
	})
}

func (e *Executor) push(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var asked nodelink.AgentPushAsk
	if err := json.Unmarshal(body, &asked); err != nil {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "the work to push is not valid")
	}
	_, _ = e.openFolders()
	folder, err := allowedDirectory(e.allowed(), asked.Folder)
	if err != nil {
		return nil, err
	}
	answer, err := e.pushFrom(ctx, folder, asked)
	if err == nil {
		return answer, nil
	}
	if refused, ok := errors.AsType[*git.RefusedError](err); ok {
		answer.Reason = refused.Reason
	}
	answer.Obstacle = pushObstacle(err)
	if answer.Obstacle == nodelink.ObstacleUnreadable {
		e.logger.Warn("unfinished work was not pushed", "error", withoutPath(err))
	}
	return answer, nil
}

func (e *Executor) pushFrom(ctx context.Context, folder string, asked nodelink.AgentPushAsk) (nodelink.AgentPush, error) {
	path, err := e.gits.get(ctx, gitName, e.locateGit)
	if err != nil {
		return nodelink.AgentPush{}, err
	}
	program := git.New(path, append(environment(os.Environ(), path), signingIn(os.Environ())...))
	scratch, err := os.MkdirTemp("", pushFolder)
	if err != nil {
		return nodelink.AgentPush{}, err
	}
	defer func() {
		if err := os.RemoveAll(scratch); err != nil {
			e.logger.Warn("tidy after a push", "error", withoutPath(err))
		}
	}()
	parcel, err := e.pack(ctx, program, scratch, folder, asked.Branch)
	answer := toPush(parcel)
	if err != nil || asked.Seen != parcel.Seal {
		return answer, err
	}
	ctx, cancel := context.WithTimeout(ctx, pushPatience)
	defer cancel()
	if err := program.Send(ctx, parcel); err != nil {
		return answer, err
	}
	e.logger.Info("pushed unfinished work to a branch of its own", "commits", parcel.Commits, "files", len(parcel.Files))
	e.rememberPush(parcel)
	answer.Pushed = true
	return answer, nil
}

func (e *Executor) pack(ctx context.Context, program git.Program, scratch, folder, branch string) (git.Parcel, error) {
	ctx, cancel := context.WithTimeout(ctx, packPatience)
	defer cancel()
	place, err := program.Locate(ctx, folder)
	if err != nil {
		return git.Parcel{}, err
	}
	if !isAllowed(e.allowed(), place.Top) {
		return git.Parcel{}, errRepositoryAway
	}
	return program.Pack(ctx, scratch, place, branch)
}

func pushObstacle(err error) string {
	for known, obstacle := range map[error]string{
		git.ErrNoRemote: nodelink.PushNoRemote, git.ErrAddress: nodelink.PushOtherAddress, git.ErrAllSent: nodelink.PushAllSent, git.ErrNoBranch: nodelink.PushAllSent,
		git.ErrSignedOut: nodelink.PushSignedOut, git.ErrLoginWaits: nodelink.PushLoginWaits, git.ErrUnknownHost: nodelink.PushUnknownHost, git.ErrUnreachable: nodelink.PushUnreachable,
		errRepositoryAway: nodelink.ObstacleAbove,
	} {
		if errors.Is(err, known) {
			return obstacle
		}
	}
	if _, ok := errors.AsType[*git.RefusedError](err); ok {
		return nodelink.PushRefused
	}
	return obstacleOf(err)
}

func toPush(parcel git.Parcel) nodelink.AgentPush {
	answer := nodelink.AgentPush{
		Address: parcel.Address, Branch: parcel.Branch, Commits: parcel.Commits, Seal: parcel.Seal,
		Files: parcel.Files[:min(len(parcel.Files), filesNamedInPush)], FileCount: int64(len(parcel.Files)), OmittedCount: int64(len(parcel.Omitted)),
	}
	for _, omitted := range parcel.Omitted[:min(len(parcel.Omitted), filesNamedInPush)] {
		answer.Omitted = append(answer.Omitted, nodelink.PushOmitted{Path: omitted.Path, Reason: omittedReasons[omitted.Why]})
	}
	return answer
}
