package agent

import (
	"context"
	"encoding/json"

	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (e *Executor) Handlers(hub node.Caller) map[string]nodelink.Handler {
	return map[string]nodelink.Handler{
		nodelink.MethodAgentList:             e.list,
		nodelink.MethodAgentFolders:          e.folders,
		nodelink.MethodAgentPlaces:           e.places,
		nodelink.MethodAgentMakeFolder:       e.makeFolder,
		nodelink.MethodAgentClone:            e.clone,
		nodelink.MethodAgentStart:            e.start,
		nodelink.MethodAgentSend:             e.send,
		nodelink.MethodAgentStop:             e.stop,
		nodelink.MethodAgentWatch:            e.watch,
		nodelink.MethodAgentInterrupt:        e.interrupt,
		nodelink.MethodAgentAdjust:           e.adjust,
		nodelink.MethodAgentAskOwner:         e.askOwner,
		nodelink.MethodAgentSkipChecks:       e.skipChecks,
		nodelink.MethodAgentAskStep:          e.askForStep,
		nodelink.MethodAgentSignStep:         e.signStep,
		nodelink.MethodAgentStepGuard:        e.stepGuard,
		nodelink.MethodAgentCheckAgain:       e.checkAgain,
		nodelink.MethodAgentRoom:             e.roomParts,
		nodelink.MethodAgentCommands:         e.commands,
		nodelink.MethodAgentFiles:            e.files,
		nodelink.MethodAgentAccounts:         e.listAccounts,
		nodelink.MethodAgentAside:            e.aside,
		nodelink.MethodAgentSkills:           e.skills,
		nodelink.MethodAgentMCPServers:       e.mcpServers,
		nodelink.MethodAgentMCPLogin:         e.beginMCPLogin,
		nodelink.MethodAgentMCPLoginBack:     e.endMCPLogin,
		nodelink.MethodAgentInstructions:     e.instructions,
		nodelink.MethodAgentSaveInstructions: e.saveInstructions,
		nodelink.MethodAgentNotes:            e.notes,
		nodelink.MethodAgentNote:             e.note,
		nodelink.MethodAgentDeleteNote:       e.deleteNote,
		nodelink.MethodAgentLoad:             e.load,
		nodelink.MethodAgentTokens:           e.countTokens,

		nodelink.MethodAgentConversations:    e.findConversations,
		nodelink.MethodAgentReadConversation: e.readConversation,

		nodelink.MethodAgentLimit:     e.setLimit,
		nodelink.MethodAgentCrewRole:  e.changeCrewRole,
		nodelink.MethodAgentReadBuild: e.readBuild,
		nodelink.MethodAgentPage:      e.page,
		nodelink.MethodAgentFile: func(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
			return e.giveFile(ctx, node.HubOf(hub), body)
		},
		nodelink.MethodAgentSites:     e.listSites,
		nodelink.MethodAgentOpenSite:  e.openSite,
		nodelink.MethodAgentCloseSite: e.closeSite,

		nodelink.MethodAgentInstallHere:      e.installHere,
		nodelink.MethodAgentInstallSimulated: e.installSimulated,
		nodelink.MethodAgentLookSimulated:    e.lookSimulated,
		nodelink.MethodAgentDoSimulated:      e.doSimulated,
		nodelink.MethodAgentPickSimulated:    e.pickSimulated,
		nodelink.MethodAgentPermitSimulated:  e.permitSimulated,
		nodelink.MethodAgentLogSimulated:     e.logSimulated,
		nodelink.MethodAgentEndSimulated:     e.endSimulated,

		nodelink.MethodAgentStartAttached: e.start,
		nodelink.MethodAgentSendAttached:  e.send,
		nodelink.MethodAgentSendNext:      e.sendNext,
		nodelink.MethodAgentStartPlanned:  e.start,
		nodelink.MethodAgentForget:        e.forget,

		nodelink.MethodAgentChanges: e.changes,
		nodelink.MethodAgentDiff:    e.diff,
		nodelink.MethodAgentGone:    e.gone,

		nodelink.MethodAgentTurns:       e.turns,
		nodelink.MethodAgentTurnChanges: e.turnChanges,
		nodelink.MethodAgentTurnDiff:    e.turnDiff,
		nodelink.MethodAgentTakeBack:    e.takeBack,
		nodelink.MethodAgentTakeAllBack: e.takeAllBack,
		nodelink.MethodAgentRewind:      e.rewind,
		nodelink.MethodAgentStopLoops:   e.stopLoops,

		nodelink.MethodAgentBranch:         e.branch,
		nodelink.MethodAgentBranches:       e.branches,
		nodelink.MethodAgentPullRequests:   e.pullRequests,
		nodelink.MethodAgentPullRequest:    e.pullRequest,
		nodelink.MethodAgentUnfinished:     e.unfinished,
		nodelink.MethodAgentPush:           e.push,
		nodelink.MethodAgentStartWorktree:  e.start,
		nodelink.MethodAgentRemoveWorktree: e.removeWorktree,
		nodelink.MethodAgentLeftovers:      e.listLeftovers,
		nodelink.MethodAgentDone:           e.doneLeftovers,
		nodelink.MethodAgentClear:          e.clearLeftover,
		nodelink.MethodAgentBringBack:      e.bringBackLeftover,
		nodelink.MethodAgentClearBuilds:    e.clearBuilds,

		nodelink.MethodAgentCheckFork:   e.checkFork,
		nodelink.MethodAgentStartForked: e.start,

		nodelink.MethodAgentStartQuestion: e.start,

		nodelink.MethodAgentPullRequestFiles: e.pullRequestFiles,
		nodelink.MethodAgentMergePullRequest: e.mergePullRequest,
		nodelink.MethodAgentCommentOnRequest: e.commentOnPullRequest,
		nodelink.MethodAgentMergeLater:       e.mergePullRequestLater,
		nodelink.MethodAgentMergeNever:       e.mergePullRequestNever,
		nodelink.MethodAgentPullWishes:       e.pullRequestWishes,
	}
}
