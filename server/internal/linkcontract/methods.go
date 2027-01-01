package linkcontract

import (
	"github.com/xicko/tsynapse/server/internal/backuplink"
	"github.com/xicko/tsynapse/server/internal/livetext"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type exchange struct {
	asks    any
	answers any
}

type nothing struct{}

type method struct {
	exchange
	stream *exchange
	sunset string
}

func call(asks, answers any) method {
	return method{exchange: exchange{asks: asks, answers: answers}}
}

func (m method) carrying(sent, received any) method {
	m.stream = &exchange{asks: sent, answers: received}
	return m
}

func (m method) until(day string) method {
	m.sunset = day
	return m
}

var methods = map[string]method{
	nodelink.MethodHello:   call(nodelink.Hello{}, nodelink.Welcome{}),
	nodelink.MethodOffer:   call(nodelink.Offer{}, nothing{}),
	nodelink.MethodTrust:   call(nodelink.TrustChanged{}, nothing{}),
	nodelink.MethodRelease: call(nodelink.HubRelease{}, nothing{}),
	nodelink.MethodUpdate:  call(nodelink.Update{}, nothing{}),
	nodelink.MethodDisks:   call(nodelink.Disks{}, nothing{}),
	nodelink.MethodLogins:  call(nodelink.Logins{}, nothing{}),

	nodelink.MethodScreenViews: call(nodelink.ScreenViews{}, nothing{}),
	nodelink.MethodNotBack:     call(nodelink.NotBack{}, nothing{}),
	nodelink.MethodVitals:      call(nodelink.VitalsRequest{}, nodelink.Vitals{}),

	nodelink.MethodLookout:     call(nodelink.Lookout{}, nothing{}),
	nodelink.MethodLookoutTold: call(nodelink.LookoutTold{}, nothing{}),
	nodelink.MethodHubLeaves:   call(nothing{}, nothing{}),

	nodelink.MethodBatteryReport:            call(nodelink.BatteryReport{}, nothing{}),
	nodelink.MethodNotificationsMirror:      call(nodelink.MirroredNotification{}, nothing{}).until("2027-06-30"),
	nodelink.MethodNotificationsMirrorBatch: call(nodelink.MirrorBatch{}, nodelink.MirrorReceipt{}),

	nodelink.MethodFilesWaiting:   call(nodelink.FilesAfter{}, nodelink.WaitingFiles{}),
	nodelink.MethodFilesDelivered: call(nodelink.FileDelivered{}, nothing{}),
	nodelink.MethodFilesReceived:  call(nodelink.FileReceived{}, nothing{}),
	nodelink.MethodFilesExpect:    call(nodelink.FileExpect{}, nodelink.FileExpected{}),
	nodelink.MethodFilesLook:      call(nothing{}, nothing{}),

	nodelink.MethodFoldersCheck:  call(nodelink.FolderCheck{}, nodelink.FolderPlace{}),
	nodelink.MethodFoldersLook:   call(nothing{}, nothing{}),
	nodelink.MethodFoldersWanted: call(nothing{}, nodelink.FoldersWanted{}),
	nodelink.MethodFoldersReport: call(nodelink.FoldersReport{}, nothing{}),
	nodelink.MethodFoldersState:  call(nothing{}, nodelink.FolderStates{}),

	nodelink.MethodExplorerPlaces:     call(nothing{}, nodelink.ExplorerPlaces{}),
	nodelink.MethodExplorerList:       call(nodelink.ExplorerList{}, nodelink.ExplorerFolder{}),
	nodelink.MethodExplorerLook:       call(nodelink.ExplorerSpot{}, nodelink.ExplorerDetails{}),
	nodelink.MethodExplorerOpen:       call(nodelink.ExplorerSpot{}, nodelink.ExplorerOpened{}),
	nodelink.MethodExplorerRead:       call(nodelink.ExplorerRead{}, nothing{}),
	nodelink.MethodExplorerThumbnail:  call(nodelink.ExplorerSpot{}, nodelink.ExplorerThumbnail{}),
	nodelink.MethodExplorerMakeFolder: call(nodelink.ExplorerNamed{}, nodelink.ExplorerEntry{}),
	nodelink.MethodExplorerRename:     call(nodelink.ExplorerNamed{}, nodelink.ExplorerEntry{}),
	nodelink.MethodExplorerStart:      call(nodelink.ExplorerNewJob{}, nodelink.ExplorerJob{}),
	nodelink.MethodExplorerJobs:       call(nothing{}, nodelink.ExplorerJobs{}),
	nodelink.MethodExplorerAnswer:     call(nodelink.ExplorerAnswer{}, nodelink.ExplorerJob{}),
	nodelink.MethodExplorerUndo:       call(nodelink.ExplorerJobID{}, nodelink.ExplorerJob{}),
	nodelink.MethodExplorerRetry:      call(nodelink.ExplorerJobID{}, nodelink.ExplorerJob{}),
	nodelink.MethodExplorerStop:       call(nodelink.ExplorerJobID{}, nothing{}),
	nodelink.MethodExplorerExpect:     call(nodelink.ExplorerExpected{}, nothing{}),
	nodelink.MethodExplorerJobChanged: call(nodelink.ExplorerJobChanged{}, nothing{}),

	nodelink.MethodExplorerAdmit: call(nodelink.ExplorerAdmit{}, nodelink.ExplorerGuest{}),
	nodelink.MethodExplorerVisit: call(nodelink.ExplorerVisit{}, nodelink.ExplorerSeen{}),
	nodelink.MethodExplorerDoor:  call(nodelink.ExplorerDoor{}, nodelink.ExplorerOpenDoor{}),
	nodelink.MethodExplorerSend:  call(nodelink.ExplorerSending{}, nodelink.ExplorerJob{}),
	nodelink.MethodExplorerThere: call(nodelink.ExplorerThere{}, nodelink.ExplorerSeen{}),
	nodelink.MethodExplorerMeet:  call(nodelink.ExplorerMeet{}, nodelink.ExplorerMet{}),
	nodelink.MethodExplorerRelay: call(nodelink.ExplorerRelay{}, nodelink.ExplorerTicket{}),

	nodelink.MethodExplorerCheckServer:  call(nodelink.ExplorerServer{}, nodelink.ExplorerServerCheck{}),
	nodelink.MethodExplorerKeepServer:   call(nodelink.ExplorerServer{}, nodelink.ExplorerPlace{}),
	nodelink.MethodExplorerForgetServer: call(nodelink.ExplorerPlaceID{}, nothing{}),

	nodelink.MethodWakeCards:     call(nodelink.WakeCards{}, nothing{}),
	nodelink.MethodWakeReadiness: call(nodelink.WakeReadiness{}, nothing{}),
	nodelink.MethodWakeSend:      call(nodelink.WakeSend{}, nodelink.WakeSent{}),
	nodelink.MethodWakeNeighbour: call(nodelink.WakeLook{}, nodelink.WakeFound{}),

	nodelink.MethodPowerOffer:  call(nodelink.PowerOffer{}, nothing{}),
	nodelink.MethodPowerFailed: call(nodelink.PowerFailed{}, nothing{}),
	nodelink.MethodPowerChange: call(nodelink.PowerChange{}, nothing{}),

	nodelink.MethodADBDevices:  call(nodelink.ADBList{}, nodelink.ADBDevices{}),
	nodelink.MethodADBConnect:  call(nodelink.ADBConnect{}, nodelink.ADBDevice{}),
	nodelink.MethodADBPair:     call(nodelink.ADBPair{}, nodelink.ADBPaired{}),
	nodelink.MethodADBRun:      call(nodelink.ADBRun{}, nodelink.ADBResult{}),
	nodelink.MethodADBLook:     call(nodelink.ADBLookAsk{}, nodelink.ADBLook{}),
	nodelink.MethodADBInstall:  call(nodelink.ADBInstall{}, nodelink.ADBInstalled{}).carrying(nodelink.BuildPart{}, nodelink.BuildTaken{}),
	nodelink.MethodADBOpen:     call(nodelink.TerminalOpen{}, nodelink.TerminalExit{}).carrying(nodelink.TerminalInput{}, nodelink.TerminalOutput{}),
	nodelink.MethodADBJoin:     call(nodelink.TerminalJoin{}, nodelink.TerminalExit{}).carrying(nodelink.TerminalInput{}, nodelink.TerminalOutput{}),
	nodelink.MethodADBClose:    call(nodelink.TerminalClose{}, nothing{}),
	nodelink.MethodADBSync:     call(nodelink.TerminalSync{}, nodelink.TerminalSyncResult{}),
	nodelink.MethodCameraList:  call(nothing{}, nodelink.CameraList{}),
	nodelink.MethodCameraWatch: call(nodelink.CameraOpen{}, nothing{}).carrying(nodelink.CameraInput{}, nodelink.CameraOutput{}),

	nodelink.MethodADBScreen: call(nodelink.ScreenOpen{}, nothing{}).carrying(nodelink.ScreenInput{}, nodelink.ScreenOutput{}),

	nodelink.MethodTerminalOpen:    call(nodelink.TerminalOpen{}, nodelink.TerminalExit{}).carrying(nodelink.TerminalInput{}, nodelink.TerminalOutput{}),
	nodelink.MethodTerminalJoin:    call(nodelink.TerminalJoin{}, nodelink.TerminalExit{}).carrying(nodelink.TerminalInput{}, nodelink.TerminalOutput{}),
	nodelink.MethodTerminalClose:   call(nodelink.TerminalClose{}, nothing{}),
	nodelink.MethodTerminalSync:    call(nodelink.TerminalSync{}, nodelink.TerminalSyncResult{}),
	nodelink.MethodTerminalFolders: call(nodelink.TerminalFolders{}, nodelink.TerminalFolderList{}),
	nodelink.MethodTerminalPicture: call(nothing{}, nodelink.TerminalPictureKept{}).carrying(nodelink.BuildPart{}, nodelink.BuildTaken{}),
	nodelink.MethodFileSearch:      call(nodelink.FileSearch{}, nodelink.FoundFiles{}),
	nodelink.MethodTerminalRun:     call(nodelink.TerminalRun{}, nodelink.TerminalRan{}).carrying(nothing{}, nodelink.TerminalPart{}),
	nodelink.MethodFileRequest:     call(nodelink.FileRequest{}, nodelink.FilePromised{}),
	nodelink.MethodFileNotSent:     call(nodelink.FileNotSent{}, nothing{}),
	nodelink.MethodPackages:        call(nothing{}, nodelink.PackageLists{}),
	nodelink.MethodRunningPrograms: call(nothing{}, nodelink.RunningPrograms{}),
	nodelink.MethodNotBackList:     call(nothing{}, nodelink.NotBackList{}),
	nodelink.MethodGrownFolder:     call(nothing{}, nodelink.GrownFolder{}),
	nodelink.MethodStartAgain:      call(nodelink.NotBackChoice{}, nothing{}),
	nodelink.MethodLeaveOff:        call(nodelink.NotBackChoice{}, nothing{}),
	nodelink.MethodEndProgram:      call(nodelink.EndProgram{}, nodelink.ProgramEnded{}),
	nodelink.MethodPackageFile:     call(nodelink.PackageLists{}, nodelink.PackageCommand{}),
	nodelink.MethodTerminalWatch:   call(nodelink.TerminalWatch{}, nodelink.TerminalWatched{}),
	nodelink.MethodTmuxList:        call(nothing{}, nodelink.TmuxList{}),
	nodelink.MethodTmuxAttach:      call(nodelink.TmuxAttach{}, nodelink.TerminalExit{}).carrying(nodelink.TerminalInput{}, nodelink.TerminalOutput{}),
	nodelink.MethodTmuxChange:      call(nodelink.TmuxChange{}, nodelink.TmuxView{}),
	nodelink.MethodTmuxEnd:         call(nodelink.TmuxEnd{}, nothing{}),

	nodelink.MethodTerminalProjects: call(nothing{}, nodelink.TerminalProjects{}),

	nodelink.MethodAgentList:             call(nothing{}, nodelink.AgentProviders{}),
	nodelink.MethodAgentFolders:          call(nothing{}, nodelink.AgentFolders{}),
	nodelink.MethodAgentPlaces:           call(nodelink.AgentPlacesAsk{}, nodelink.AgentPlaces{}),
	nodelink.MethodAgentMakeFolder:       call(nodelink.AgentNewFolder{}, nodelink.AgentFolderMade{}),
	nodelink.MethodAgentClone:            call(nodelink.AgentClone{}, nodelink.AgentFolderMade{}),
	nodelink.MethodAgentStart:            call(nodelink.AgentStart{}, nodelink.AgentStarted{}),
	nodelink.MethodAgentStartAttached:    call(nodelink.AgentStart{}, nodelink.AgentStarted{}),
	nodelink.MethodAgentStartPlanned:     call(nodelink.AgentStart{}, nodelink.AgentStarted{}),
	nodelink.MethodAgentStartWorktree:    call(nodelink.AgentStart{}, nodelink.AgentStarted{}),
	nodelink.MethodAgentStartForked:      call(nodelink.AgentStart{}, nodelink.AgentStarted{}),
	nodelink.MethodAgentStartQuestion:    call(nodelink.AgentStart{}, nodelink.AgentStarted{}),
	nodelink.MethodAgentCheckFork:        call(nodelink.AgentForkCheck{}, nodelink.AgentForkChecked{}),
	nodelink.MethodAgentPage:             call(nodelink.AgentPageWanted{}, nodelink.AgentPageFound{}),
	nodelink.MethodAgentFile:             call(nodelink.AgentFileWanted{}, nodelink.AgentFileGiven{}),
	nodelink.MethodAgentFileNotSent:      call(nodelink.FileNotSent{}, nothing{}),
	nodelink.MethodAgentSites:            call(nodelink.AgentSitesAsk{}, nodelink.AgentSites{}),
	nodelink.MethodAgentOpenSite:         call(nodelink.AgentSiteOpen{}, nodelink.AgentSiteOpened{}),
	nodelink.MethodAgentCloseSite:        call(nodelink.AgentSiteClose{}, nothing{}),
	nodelink.MethodAgentSend:             call(nodelink.AgentSend{}, nothing{}),
	nodelink.MethodAgentSendAttached:     call(nodelink.AgentSend{}, nothing{}),
	nodelink.MethodAgentSendNext:         call(nodelink.AgentSend{}, nothing{}),
	nodelink.MethodAgentStop:             call(nodelink.AgentStop{}, nothing{}),
	nodelink.MethodAgentInterrupt:        call(nodelink.AgentInterrupt{}, nothing{}),
	nodelink.MethodAgentRoom:             call(nodelink.AgentRoomWanted{}, nodelink.AgentRoomParts{}),
	nodelink.MethodAgentForget:           call(nodelink.AgentForget{}, nothing{}),
	nodelink.MethodAgentWatch:            call(nodelink.AgentWatch{}, nothing{}).carrying(nothing{}, livetext.Frame{}),
	nodelink.MethodAgentAdjust:           call(nodelink.AgentAdjust{}, nodelink.AgentAdjusted{}),
	nodelink.MethodAgentCommands:         call(nodelink.AgentCommandsWanted{}, nodelink.AgentCommands{}),
	nodelink.MethodAgentFiles:            call(nodelink.AgentFilesWanted{}, nodelink.AgentFiles{}),
	nodelink.MethodAgentSkills:           call(nodelink.AgentSkillsWanted{}, nodelink.AgentSkills{}),
	nodelink.MethodAgentMCPServers:       call(nodelink.AgentMCPServersWanted{}, nodelink.AgentMCPServers{}),
	nodelink.MethodAgentMCPLogin:         call(nodelink.AgentMCPLoginWanted{}, nodelink.AgentMCPLoginBegun{}),
	nodelink.MethodAgentMCPLoginBack:     call(nodelink.AgentMCPLoginBack{}, nothing{}),
	nodelink.MethodAgentInstructions:     call(nodelink.AgentInstructionsWanted{}, nodelink.AgentInstructions{}),
	nodelink.MethodAgentSaveInstructions: call(nodelink.AgentInstructionsChange{}, nodelink.AgentInstructionsSaved{}),
	nodelink.MethodAgentNotes:            call(nodelink.AgentNotesWanted{}, nodelink.AgentNotes{}),
	nodelink.MethodAgentNote:             call(nodelink.AgentNoteWanted{}, nodelink.AgentNoteRead{}),
	nodelink.MethodAgentDeleteNote:       call(nodelink.AgentNoteDelete{}, nodelink.AgentNoteDeleted{}),
	nodelink.MethodAgentAccounts:         call(nothing{}, nodelink.AgentAccounts{}),
	nodelink.MethodAgentAccountsTold:     call(nodelink.AgentAccounts{}, nothing{}),
	nodelink.MethodAgentLoad:             call(nothing{}, nodelink.AgentLoad{}),
	nodelink.MethodAgentTokens:           call(nodelink.AgentTokensWanted{}, nodelink.AgentTokensUsed{}),
	nodelink.MethodAgentLimit:            call(nodelink.AgentLimitChoice{}, nodelink.AgentLimitState{}),
	nodelink.MethodAgentLimitWanted:      call(nothing{}, nodelink.AgentLimitChoice{}),
	nodelink.MethodAgentAskOwner:         call(nodelink.AgentOwnerAsk{}, nodelink.AgentOwnerAsked{}),
	nodelink.MethodAgentSkipChecks:       call(nodelink.AgentSkipChecks{}, nodelink.AgentChecksChanged{}),
	nodelink.MethodAgentCheckAgain:       call(nodelink.AgentCheckAgain{}, nodelink.AgentChecksChanged{}),
	nodelink.MethodAgentAskStep:          call(nodelink.AgentStepAsk{}, nodelink.AgentOwnerAsked{}),
	nodelink.MethodAgentSignStep:         call(nodelink.AgentSignStep{}, nothing{}),
	nodelink.MethodAgentStepGuard:        call(nodelink.AgentStepGuardAsk{}, nodelink.AgentStepGuard{}),
	nodelink.MethodAgentAside:            call(nodelink.AgentAside{}, nodelink.AgentAsideAnswer{}),

	nodelink.MethodAgentConversations:    call(nodelink.AgentConversationSearch{}, nodelink.AgentFoundConversations{}),
	nodelink.MethodAgentReadConversation: call(nodelink.AgentConversationWanted{}, nodelink.AgentConversationPart{}),

	nodelink.MethodAgentChanges:        call(nodelink.AgentChangesAsk{}, nodelink.AgentChanges{}),
	nodelink.MethodAgentDiff:           call(nodelink.AgentDiff{}, nodelink.AgentChange{}),
	nodelink.MethodAgentGone:           call(nodelink.AgentGone{}, nothing{}),
	nodelink.MethodAgentTurns:          call(nodelink.AgentTurnsAsk{}, nodelink.AgentTurns{}),
	nodelink.MethodAgentTurnChanges:    call(nodelink.AgentTurnChangesAsk{}, nodelink.AgentChanges{}),
	nodelink.MethodAgentTurnDiff:       call(nodelink.AgentTurnDiff{}, nodelink.AgentChange{}),
	nodelink.MethodAgentTakeAllBack:    call(nodelink.AgentTakeBackAsk{}, nodelink.AgentTakeBack{}),
	nodelink.MethodAgentTakeBack:       call(nodelink.AgentTakeBackAsk{}, nodelink.AgentTakeBack{}),
	nodelink.MethodAgentStopLoops:      call(nodelink.AgentStopLoops{}, nothing{}),
	nodelink.MethodAgentRewind:         call(nodelink.AgentRewindAsk{}, nodelink.AgentRewound{}),
	nodelink.MethodAgentBranch:         call(nodelink.AgentBranchAsk{}, nodelink.AgentBranchState{}),
	nodelink.MethodAgentPullRequests:   call(nodelink.AgentPullRequestsAsk{}, nodelink.AgentPullRequests{}),
	nodelink.MethodAgentPullRequest:    call(nodelink.AgentPullRequestAsk{}, nodelink.AgentPullRequestRead{}),
	nodelink.MethodAgentBranches:       call(nodelink.AgentBranchesAsk{}, nodelink.AgentBranches{}),
	nodelink.MethodAgentLeftovers:      call(nothing{}, nodelink.AgentLeftovers{}),
	nodelink.MethodAgentDone:           call(nothing{}, nodelink.AgentDoneLeftovers{}),
	nodelink.MethodAgentClear:          call(nodelink.AgentLeftoverToClear{}, nodelink.AgentLeftoverCleared{}),
	nodelink.MethodAgentBringBack:      call(nodelink.AgentLeftoverWanted{}, nothing{}),
	nodelink.MethodAgentClearBuilds:    call(nodelink.AgentBuildsToClear{}, nodelink.AgentBuildsCleared{}),
	nodelink.MethodAgentUnfinished:     call(nothing{}, nodelink.AgentUnfinished{}),
	nodelink.MethodAgentPush:           call(nodelink.AgentPushAsk{}, nodelink.AgentPush{}),
	nodelink.MethodAgentRemoveWorktree: call(nodelink.AgentWorktreeRemoval{}, nodelink.AgentWorktreeLeft{}),

	nodelink.MethodAgentPullRequestFiles: call(nodelink.AgentPullRequestAsk{}, nodelink.AgentPullRequestFiles{}),
	nodelink.MethodAgentMergePullRequest: call(nodelink.AgentMergeAsk{}, nodelink.AgentPullRequestDone{}),
	nodelink.MethodAgentCommentOnRequest: call(nodelink.AgentCommentAsk{}, nodelink.AgentPullRequestDone{}),
	nodelink.MethodAgentMergeLater:       call(nodelink.AgentMergeAsk{}, nodelink.AgentPullRequestDone{}),
	nodelink.MethodAgentMergeNever:       call(nodelink.AgentPullRequestAsk{}, nodelink.AgentPullRequestDone{}),
	nodelink.MethodAgentPullWishes:       call(nodelink.AgentPullWishesAsk{}, nodelink.AgentPullWishes{}),

	nodelink.MethodAgentEvents:    call(nodelink.AgentEvents{}, nodelink.AgentReceipt{}),
	nodelink.MethodAgentApproval:  call(nodelink.AgentApproval{}, nodelink.AgentDecision{}),
	nodelink.MethodAgentSync:      call(nodelink.AgentSync{}, nodelink.AgentSyncResult{}),
	nodelink.MethodAgentCrew:      call(nodelink.AgentCrewAsk{}, nodelink.AgentCrewAnswer{}),
	nodelink.MethodAgentCrewRole:  call(nodelink.AgentCrewRole{}, nothing{}),
	nodelink.MethodAgentReadBuild: call(nodelink.AgentBuildAsk{}, nothing{}).carrying(nodelink.BuildTaken{}, nodelink.BuildPart{}),

	nodelink.MethodAgentSimulates:        call(nodelink.AgentSimulates{}, nothing{}),
	nodelink.MethodAgentInstallHere:      call(nodelink.AgentSimulatedInstallHere{}, nodelink.AgentSimulatedInstalled{}),
	nodelink.MethodAgentInstallSimulated: call(nodelink.AgentSimulatedInstall{}, nodelink.AgentSimulatedInstalled{}).carrying(nodelink.BuildPart{}, nodelink.BuildTaken{}),
	nodelink.MethodAgentLookSimulated:    call(nodelink.AgentSimulatedLook{}, nodelink.ADBLook{}),
	nodelink.MethodAgentDoSimulated:      call(nodelink.AgentSimulatedSteps{}, nodelink.AgentSimulatedDone{}),
	nodelink.MethodAgentPickSimulated:    call(nodelink.AgentSimulatedPick{}, nodelink.AgentSimulatedDone{}),
	nodelink.MethodAgentPermitSimulated:  call(nodelink.AgentSimulatedPermit{}, nodelink.AgentSimulatedDone{}),
	nodelink.MethodAgentLogSimulated:     call(nodelink.AgentSimulatedLogAsk{}, nodelink.AgentSimulatedLog{}),
	nodelink.MethodAgentEndSimulated:     call(nodelink.AgentSimulated{}, nothing{}),

	backuplink.MethodNewest: call(nothing{}, backuplink.Newest{}),
	backuplink.MethodCopied: call(backuplink.Copied{}, nothing{}),
	backuplink.MethodLook:   call(nothing{}, nothing{}),
}

var parts = map[string]exchange{
	"error": {asks: nothing{}, answers: nodelink.Error{}},

	nodelink.MethodAgentCrew + "/" + nodelink.CrewStartWorker:    {asks: nodelink.CrewStart{}, answers: nothing{}},
	nodelink.MethodAgentCrew + "/" + nodelink.CrewMessageWorker:  {asks: nodelink.CrewMessage{}, answers: nothing{}},
	nodelink.MethodAgentCrew + "/" + nodelink.CrewReadWorker:     {asks: nodelink.CrewRead{}, answers: nothing{}},
	nodelink.MethodAgentCrew + "/" + nodelink.CrewWaitForWorkers: {asks: nodelink.CrewWait{}, answers: nothing{}},
	nodelink.MethodAgentCrew + "/" + nodelink.CrewStopWorker:     {asks: nodelink.CrewStop{}, answers: nothing{}},
	nodelink.MethodAgentCrew + "/" + nodelink.CrewMessageManager: {asks: nodelink.CrewReport{}, answers: nothing{}},
	nodelink.MethodAgentCrew + "/" + nodelink.CrewNameWork:       {asks: nodelink.CrewWork{}, answers: nothing{}},

	nodelink.MethodAgentCrew + "/" + nodelink.LeaveForOwner:       {asks: nodelink.LeftForOwner{}, answers: nothing{}},
	nodelink.MethodAgentCrew + "/" + nodelink.ReplaceLeftForOwner: {asks: nodelink.LeftChange{}, answers: nothing{}},

	nodelink.MethodAgentCrew + "/" + nodelink.DeviceWake:          {asks: nodelink.DeviceWakeAsk{}, answers: nothing{}},
	nodelink.MethodAgentCrew + "/" + nodelink.DeviceSend:          {asks: nodelink.DeviceSendAsk{}, answers: nothing{}},
	nodelink.MethodAgentCrew + "/" + nodelink.DeviceRun:           {asks: nodelink.DeviceRunAsk{}, answers: nothing{}},
	nodelink.MethodAgentCrew + "/" + nodelink.DeviceNotifications: {asks: nodelink.DeviceNotificationsAsk{}, answers: nothing{}},
	nodelink.MethodAgentCrew + "/" + nodelink.DeviceRule:          {asks: nodelink.DeviceRuleAsk{}, answers: nothing{}},
	nodelink.MethodAgentCrew + "/" + nodelink.DeviceMock:          {asks: nodelink.DeviceMockAsk{}, answers: nothing{}},
	nodelink.MethodAgentCrew + "/" + nodelink.DeviceMockChange:    {asks: nodelink.DeviceMockChangeAsk{}, answers: nothing{}},
	nodelink.MethodAgentCrew + "/" + nodelink.ShowPage:            {asks: nodelink.AgentPageShown{}, answers: nothing{}},

	nodelink.MethodAgentCrew + "/" + nodelink.ShowPicture: {asks: nodelink.AgentPictureShown{}, answers: nothing{}},

	nodelink.MethodAgentCrew + "/" + nodelink.PhoneTake:    {asks: nodelink.PhoneTakeAsk{}, answers: nothing{}},
	nodelink.MethodAgentCrew + "/" + nodelink.PhoneInstall: {asks: nodelink.PhoneInstallAsk{}, answers: nothing{}},
	nodelink.MethodAgentCrew + "/" + nodelink.PhoneOpen:    {asks: nodelink.PhoneOpenAsk{}, answers: nothing{}},
	nodelink.MethodAgentCrew + "/" + nodelink.PhoneTap:     {asks: nodelink.PhoneTapAsk{}, answers: nothing{}},
	nodelink.MethodAgentCrew + "/" + nodelink.PhoneType:    {asks: nodelink.PhoneTypeAsk{}, answers: nothing{}},
	nodelink.MethodAgentCrew + "/" + nodelink.PhoneSwipe:   {asks: nodelink.PhoneSwipeAsk{}, answers: nothing{}},
	nodelink.MethodAgentCrew + "/" + nodelink.PhonePick:    {asks: nodelink.PhonePickAsk{}, answers: nothing{}},
	nodelink.MethodAgentCrew + "/" + nodelink.PhonePermit:  {asks: nodelink.PhonePermitAsk{}, answers: nothing{}},
	nodelink.MethodAgentCrew + "/" + nodelink.PhonePress:   {asks: nodelink.PhonePressAsk{}, answers: nothing{}},
	nodelink.MethodAgentCrew + "/" + nodelink.PhoneLog:     {asks: nodelink.PhoneLogAsk{}, answers: nothing{}},
}
