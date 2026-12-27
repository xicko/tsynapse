package agents

import (
	"cmp"
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	pushAction = "agent.push"

	pushTimeout       = 2 * time.Minute
	notPushed         = "agents:not-pushed"
	pushReasonMax     = 300
	pushAddressMax    = 300
	mostFilesOfPush   = 50
	thisRemote        = "the remote"
	everythingPushed  = "Everything here is pushed already."
	nothingMayBeSent  = "Nothing here can be pushed. The files are too large, look like a secret or need a filter of Git."
	cannotReadForPush = "Git cannot read this repository."
)

var (
	omittedReasons = []string{nodelink.OmittedLarge, nodelink.OmittedSecret, nodelink.OmittedFilter, nodelink.OmittedRepository}

	errCannotPush = core.Problem(http.StatusConflict, olderNode, core.TooOld(core.ThisComputer, "push"))
)

type PushUnfinishedCodeInput struct {
	Body struct {
		NodeID string `json:"nodeId" minLength:"1" maxLength:"64"`
		Folder string `json:"folder" minLength:"1" maxLength:"1000" doc:"The folder with the work. For a branch in no folder, the main folder of its repository"`
		Branch string `json:"branch,omitempty" maxLength:"250" doc:"Only for a branch in no folder. Without it, the files that are not committed go along"`
		Seen   string `json:"seen,omitempty" maxLength:"100" doc:"The seal of an earlier answer. Nothing is pushed without it, or when the work changed since"`
	}
}

type UnfinishedCodePush struct {
	Pushed       bool              `json:"pushed" doc:"False when nobody said yes to exactly this yet"`
	Address      string            `json:"address" doc:"The host and path of the remote"`
	Branch       string            `json:"branch" doc:"The new branch on the remote. It never replaces another one"`
	Commits      int64             `json:"commits" doc:"How many commits no remote has, as far as the computer knows"`
	Files        []string          `json:"files" nullable:"false" doc:"The first files with changes that are not committed. They go along in one more commit"`
	FileCount    int64             `json:"fileCount" doc:"How many of them there are"`
	Omitted      []OmittedFromPush `json:"omitted" nullable:"false" doc:"The first files that stay on the computer"`
	OmittedCount int64             `json:"omittedCount" doc:"How many of them there are"`
	Seal         string            `json:"seal" doc:"Stands for exactly this work. Send it as seen to push it"`
}

type OmittedFromPush struct {
	Path   string `json:"path"`
	Reason string `json:"reason" enum:"large,secret,filter,repository" doc:"It is too large, looks like a secret, needs a filter of Git such as LFS, or is a repository of its own"`
}

func (s *Service) registerPush(api huma.API) {
	huma.Register(api, core.Operation("push-unfinished-code", http.MethodPost, "/unfinished-code/push", tag, "Push the work of a folder or a branch to a new branch, after a yes to exactly this work", http.StatusOK), s.pushUnfinished)
}

func (s *Service) pushUnfinished(ctx context.Context, input *PushUnfinishedCodeInput) (*PrivateOutput[UnfinishedCodePush], error) {
	if _, err := callerOf(ctx); err != nil {
		return nil, err
	}
	asked := input.Body
	var told nodelink.AgentPush
	err := s.call(context.WithoutCancel(ctx), pushTimeout, asked.NodeID, nodelink.MethodAgentPush, nodelink.AgentPushAsk{Folder: asked.Folder, Branch: asked.Branch, Seen: asked.Seen}, &told)
	switch {
	case nodelink.HasCode(err, nodelink.CodeUnknownMethod):
		return nil, errCannotPush
	case err != nil:
		err = core.NodeError(err)
	case told.Obstacle != "":
		err = core.Problem(http.StatusConflict, notPushed, whyNotPushed(told))
	}
	switch {
	case err != nil && asked.Seen != "":
		s.record(ctx, pushAction, asked.NodeID, core.Failed)
	case told.Pushed:
		s.record(ctx, pushAction, asked.NodeID, core.Succeeded)
	}
	if err != nil {
		return nil, err
	}
	return &PrivateOutput[UnfinishedCodePush]{CacheControl: privateAnswer, Body: toPush(told)}, nil
}

func whyNotPushed(told nodelink.AgentPush) string {
	remote := cmp.Or(shorten.Line(told.Address, pushAddressMax), thisRemote)
	switch told.Obstacle {
	case nodelink.ObstacleNoGit:
		return "Git is not installed on this computer."
	case nodelink.ObstacleSlow:
		return "This takes too long. Push it in a terminal."
	case nodelink.ObstacleAbove:
		return "This repository begins outside of the folders for agents."
	case nodelink.PushNoRemote:
		return "This repository has no remote yet. Add one in a terminal."
	case nodelink.PushOtherAddress:
		return "The remote of this repository is a folder. Push it in a terminal."
	case nodelink.PushAllSent:
		if told.OmittedCount > 0 {
			return nothingMayBeSent
		}
		return everythingPushed
	case nodelink.PushSignedOut:
		return fmt.Sprintf("Git on this computer is not logged in to %s, or may not push there.", remote)
	case nodelink.PushLoginWaits:
		return "The login manager of this computer did not answer. It probably waits for you on its screen. Answer there, then push again."
	case nodelink.PushUnknownHost:
		return fmt.Sprintf("This computer does not know the key of %s yet. Connect to it once in a terminal.", remote)
	case nodelink.PushUnreachable:
		return fmt.Sprintf("This computer cannot reach %s.", remote)
	case nodelink.PushRefused:
		if reason := shorten.Line(told.Reason, pushReasonMax); reason != "" {
			return fmt.Sprintf("The branch was refused by %s: %s", remote, reason)
		}
		return fmt.Sprintf("The branch was refused by %s.", remote)
	default:
		return cannotReadForPush
	}
}

func toPush(told nodelink.AgentPush) UnfinishedCodePush {
	push := UnfinishedCodePush{
		Pushed: told.Pushed, Address: shorten.Line(told.Address, pushAddressMax), Branch: shorten.To(storable(told.Branch), branchLimit), Commits: max(told.Commits, 0),
		Files: []string{}, FileCount: max(told.FileCount, 0), Omitted: []OmittedFromPush{}, OmittedCount: max(told.OmittedCount, 0), Seal: told.Seal,
	}
	for _, path := range told.Files[:min(len(told.Files), mostFilesOfPush)] {
		push.Files = append(push.Files, shorten.To(storable(path), folderLimit))
	}
	for _, omitted := range told.Omitted[:min(len(told.Omitted), mostFilesOfPush)] {
		push.Omitted = append(push.Omitted, OmittedFromPush{Path: shorten.To(storable(omitted.Path), folderLimit), Reason: known(omitted.Reason, omittedReasons, nodelink.OmittedLarge)})
	}
	return push
}
