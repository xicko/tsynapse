package agents

import (
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"

	"github.com/xicko/tsynapse/server/internal/core"
)

const tag = "agents"

type AgentProvider struct {
	NodeID      string       `json:"nodeId"`
	Name        string       `json:"name" doc:"For example claude or codex"`
	Version     string       `json:"version"`
	Models      []AgentModel `json:"models,omitempty" nullable:"false" doc:"What the agent offers there, and what earlier sessions used. Another name can work too"`
	Problem     string       `json:"problem,omitempty" doc:"Why the agent probably cannot work now, for example because nobody logged in to it" translate:"yes"`
	Directories []string     `json:"directories" nullable:"false" doc:"Where sessions may run on this node"`
	Missing     []string     `json:"missing,omitempty" nullable:"false" doc:"The folders for agents that cannot be opened now, for example on a disk that is not connected"`
	Efforts     []string     `json:"efforts,omitempty" nullable:"false" doc:"How hard the agent can think with its usual model, the least first"`
	Offers      []string     `json:"offers,omitempty" nullable:"false" doc:"What the computer can do for a running session: settings, room, commands, files and queue, auto for a new one, rewind to go back to an earlier message, fork and fork_earlier to go on in a new session from the newest or from an earlier answer, new_folder to make a folder for a new project, and clone to clone a project from its Git address. Missing for an older one"`
	Limits      []AgentLimit `json:"limits,omitempty" nullable:"false" doc:"How much of the subscription is used, as far as the agent told it since its computer started"`
	Plans       bool         `json:"plans,omitempty" doc:"True when a session can start with a plan there"`
}

type AgentModel struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Efforts []string `json:"efforts,omitempty" nullable:"false" doc:"How hard the agent can think with this model, the least first"`
	Cost    int64    `json:"cost,omitempty" doc:"How expensive the model is beside the others of this agent, 1 for the cheapest. Missing when nobody knows it"`
}

type AgentProviderProblem struct {
	NodeID  string `json:"nodeId"`
	Message string `json:"message" translate:"yes"`
}

type AgentProviderList struct {
	Items    []AgentProvider        `json:"items" nullable:"false"`
	Problems []AgentProviderProblem `json:"problems" nullable:"false" doc:"The connected nodes that run agents but did not answer"`
}

type AgentSession struct {
	ID             string       `json:"id" format:"uuid"`
	GroupID        string       `json:"groupId,omitempty" format:"uuid" doc:"Shared by sessions started together"`
	NodeID         string       `json:"nodeId"`
	Provider       string       `json:"provider"`
	Directory      string       `json:"directory" doc:"Empty for a question, which works in a folder of its own"`
	Title          string       `json:"title"`
	Prompt         string       `json:"prompt" doc:"In a list of sessions or projects only its beginning. The session itself has all of it"`
	Model          string       `json:"model,omitempty"`
	Effort         string       `json:"effort,omitempty" doc:"How hard the agent thinks. Missing while the agent decides it"`
	ApprovalPolicy string       `json:"approvalPolicy" enum:"ask,read_only,edit,auto" doc:"With auto the program of the agent decides with a check of its own, and asks or stops what it does not want to decide"`
	BegunPolicy    string       `json:"begunPolicy,omitempty" enum:"ask,read_only,edit,auto" doc:"The approval policy that the session started with"`
	Room           *AgentRoom   `json:"room,omitempty" doc:"How full the conversation is. Missing until the agent told it"`
	Tokens         *AgentTokens `json:"tokens,omitempty" doc:"What the agent and its helpers used so far, which is not how full the conversation is. At most a minute old. Missing while its computer told nothing, for example because the conversation is no longer there"`
	State          string       `json:"state" enum:"starting,working,waiting,idle,stopped,failed" doc:"working also between two turns, while the next message of the queue goes out by itself"`
	Failure        string       `json:"failure,omitempty" doc:"Why the session failed, or why it never started" translate:"yes"`
	Unanswered     string       `json:"unanswered,omitempty" doc:"The tool of the request that nobody answered in time, so the agent stopped its turn. Gone as soon as the agent works again"`
	LastTool       string       `json:"lastTool,omitempty" doc:"The tool that the agent used last in this turn"`
	LastSequence   int64        `json:"lastSequence" doc:"The sequence of the newest event, 0 before the first one"`
	QuietSince     *time.Time   `json:"quietSince,omitempty" doc:"Set when an agent that works said nothing for 20 minutes. Gone with its next sign of life"`
	Continues      string       `json:"continues,omitempty" enum:"restart,limit" doc:"Set while an ended turn goes on by itself: after a restart of the computer, or when a usage limit is reset"`
	Background     int64        `json:"background,omitempty" doc:"How many tasks the agent still runs in the background"`
	Helpers        int64        `json:"helpers,omitempty" doc:"How many helpers of the agent work now, also those that work in the background"`
	ContinuesAt    *time.Time   `json:"continuesAt,omitempty" doc:"When the usage limit is reset, while continues is limit"`
	Pinned         bool         `json:"pinned" required:"false" doc:"On top of the list and never removed because of its age"`
	Archived       bool         `json:"archived" required:"false" doc:"Not in the list, but in the archive and in the search"`
	Kept           bool         `json:"kept" required:"false" doc:"The same as pinned, for apps that know only this word"`
	SeenThrough    int64        `json:"seenThrough" required:"false" doc:"The newest event that a device of the owner showed, 0 before the first one. What comes after it is new on every device"`
	RemovedThrough int64        `json:"removedThrough,omitempty" doc:"The events up to this sequence were removed because of their age"`
	BegunBy        string       `json:"begunBy,omitempty" enum:"schedule,hand_over,manager,opinion,rule,repair" doc:"What started the session, when it was not the owner: a schedule, a rule, a pull request that is repaired by itself, another agent that stopped at its usage limit, or the manager of its project. With opinion the owner asked for a second opinion"`
	CreatedBy      string       `json:"createdBy"`
	CreatedAt      time.Time    `json:"createdAt"`
	UpdatedAt      time.Time    `json:"updatedAt"`
	EndedAt        *time.Time   `json:"endedAt,omitempty"`

	RunningModel  string `json:"runningModel,omitempty" doc:"The model that answers, as the agent named it last. It can change in the middle of a session. Missing until the agent named one, and after another model was chosen"`
	RunningEffort string `json:"runningEffort,omitempty" doc:"How hard that model thinks, none for a model without such a setting. Missing while the agent did not tell it"`
	RunningPolicy string `json:"runningPolicy,omitempty" enum:"ask,read_only,edit" doc:"What holds instead, when the approval policy is auto and the program has no such mode. Missing while the approval policy holds"`
	WithoutAuto   string `json:"withoutAuto,omitempty" enum:"model,program,refused,computer,steps" doc:"Why auto does not hold: the model has no such mode, the program or the node is too old for it, the program refuses it, for example because of the account, or the computer asks for a fingerprint before dangerous steps, which this program does not support in auto"`

	Attachments []AgentAttachment `json:"attachments,omitempty" nullable:"false" doc:"What went with the prompt"`
	Planning    bool              `json:"planning,omitempty" doc:"True until a plan of the agent is approved, for a session that started with one. Until then the agent changes nothing"`
	Tasks       *AgentTasks       `json:"tasks,omitempty" doc:"The list of tasks that the agent keeps for itself. Missing without one, and from an older computer. A finished list is gone with the next turn"`
	Loops       []AgentLoop       `json:"loops,omitempty" nullable:"false" doc:"What the agent does again and again, or later, without a message of the owner, the next one first. Only while the session goes on by itself"`
	Goal        *AgentGoal        `json:"goal,omitempty" doc:"What the agent works toward over many turns. Missing without one, from an older computer and in a list of sessions. An ended goal is gone with the next turn"`
	HandOver    *AgentHandOver    `json:"handOver,omitempty" doc:"What happens at a usage limit, and the sessions that share the task because of one"`
	Worktree    *AgentWorktree    `json:"worktree,omitempty" doc:"The Git worktree of its own in which the agent works, instead of in the folder"`

	ProjectID string `json:"projectId,omitempty" format:"uuid" doc:"The project that the session belongs to. Missing for a moment after an update of the hub"`
	Role      string `json:"role,omitempty" enum:"manager,worker" doc:"What the session is in its project. Missing for another conversation"`
	Moved     bool   `json:"moved,omitempty" doc:"The owner moved it to this project, whatever folder it works in"`

	ForkedFrom       *AgentForkLink  `json:"forkedFrom,omitempty" doc:"The answer of another session from which this one went on. Missing when that session was deleted"`
	ConversationFrom string          `json:"conversationFrom,omitempty" doc:"The conversation on the same computer of which this session began as a copy, for example one from a terminal"`
	Forks            []AgentForkLink `json:"forks,omitempty" nullable:"false" doc:"The sessions that went on from an answer of this one, the oldest first"`

	OpinionOf *AgentForkLink `json:"opinionOf,omitempty" doc:"The session that this one gives a second opinion on. The sequence is 0 when it is about a plan"`
	Opinions  int64          `json:"opinions,omitempty" doc:"How many second opinions there are on what this session planned and answered. Missing without one"`

	Artifacts *AgentArtifactCount `json:"artifacts,omitempty" doc:"What the agent left for the owner in this session: pages, documents, pictures and files. Missing without any"`

	SuggestedMessage string `json:"suggestedMessage,omitempty" doc:"What the owner may want to write next, one line that the agent made up after its answer. Nothing sends it. Gone with the next turn, and missing in a list of sessions"`

	SuggestedTitle string `json:"suggestedTitle,omitempty" doc:"What the agent calls this session, a few words about the conversation. An app shows it while nobody gave a title. No message, widget or branch carries it. Missing until the agent named the session"`

	WithoutChecks *AgentWithoutChecks `json:"withoutChecks,omitempty" doc:"Set while the agent runs every command and changes every file without asking, because the owner allowed it with a fingerprint. Gone with the program of the agent, at a usage limit and with another approval policy"`

	Rewound []AgentRewoundPart `json:"rewound,omitempty" nullable:"false" doc:"The parts that the agent forgot because the owner went back to an earlier message, the oldest first. They can be read, but nothing goes on from them"`

	Overload     *AgentOverload `json:"overload,omitempty" doc:"Set while the model of the agent is overloaded and nobody answered yet whether it may continue with another one. It never changes the model by itself"`
	SwitchedFrom string         `json:"switchedFrom,omitempty" doc:"The model that the session had before the owner let it continue with another one, because that model was overloaded. Gone when the model is changed again"`

	Allowance *AgentAllowanceUse `json:"allowance,omitempty" doc:"How much the session may use before it stops, and how much it used. Missing without one"`

	Question bool `json:"question,omitempty" doc:"It began as a question without a folder. It belongs to no project, and it is archived 7 days after its last change unless it is pinned"`
}

type AgentSessionList struct {
	Items []AgentSession `json:"items" nullable:"false"`
}

type AgentTarget struct {
	NodeID    string `json:"nodeId" minLength:"1" maxLength:"64"`
	Provider  string `json:"provider" minLength:"1" maxLength:"40"`
	Directory string `json:"directory,omitempty" maxLength:"1000" doc:"Where the agent works. Needed for everything but a question"`
	Model     string `json:"model,omitempty" maxLength:"100"`
	Effort    string `json:"effort,omitempty" pattern:"^[a-z][a-z0-9_-]{0,39}$" doc:"One of the efforts that the agent offers for the model. Without it the agent decides"`

	WorktreeFrom string `json:"worktreeFrom,omitempty" maxLength:"250" doc:"Make a Git worktree with a new branch for the session, which begins from this branch. Without it the agent works in the folder itself"`

	Question bool `json:"question,omitempty" doc:"A question or a small job without a folder. The computer makes an empty one for it. It asks first unless another approval policy is given, and it is refused while the computer is away"`
}

type StartAgentsInput struct {
	IdempotencyKey string `header:"Idempotency-Key" pattern:"^[0-9A-Za-z_-]{8,64}$" doc:"Made up by the client for one start. The same request sent again with it answers with the sessions that it started already"`
	Body           struct {
		Prompt         string        `json:"prompt" maxLength:"100000" doc:"Empty only together with attachments"`
		Title          string        `json:"title,omitempty" maxLength:"200"`
		ApprovalPolicy string        `json:"approvalPolicy,omitempty" enum:"ask,read_only,edit,auto" doc:"Without it each session gets what the settings say for its node or its agent, and ask if they say nothing"`
		Targets        []AgentTarget `json:"targets" minItems:"1" maxItems:"20" doc:"One session starts for each target"`

		Attachments []string `json:"attachments,omitempty" nullable:"false" maxItems:"20" uniqueItems:"true" doc:"The ids of the uploaded pictures and files that go with the prompt"`

		PlanFirst bool            `json:"planFirst,omitempty" doc:"The agent changes nothing before its plan is approved. Not together with read_only"`
		Allowance *AgentAllowance `json:"allowance,omitempty" doc:"How much each of the sessions may use before it stops. Without it nothing stops them but the owner and the usage limit"`
		AsManager bool            `json:"asManager,omitempty" doc:"The session becomes the manager of its project. Without it that happens only when the project has no manager, or one that ended"`
	}
}

type ListInput struct {
	core.PageInput
	State   string `query:"state" enum:"starting,working,waiting,idle,stopped,failed,at_work" doc:"at_work stands for starting, working and waiting together"`
	GroupID string `query:"groupId" format:"uuid"`
	Order   string `query:"order" enum:"started,updated" default:"started" doc:"What comes first: the session that started last or the one that changed last, after the pinned ones. A session that changes between two pages can appear on both"`

	Archived bool `query:"archived" doc:"Only what is in the archive. Without this the archive is left out"`

	ProjectID string `query:"projectId" format:"uuid" doc:"Only the sessions of this project"`
	Question  bool   `query:"question" doc:"Only questions"`
}

type PathInput struct {
	SessionID string `path:"sessionId" format:"uuid"`
}

type AgentMessageInput struct {
	PathInput
	IdempotencyKey string `header:"Idempotency-Key" pattern:"^[0-9A-Za-z_-]{8,64}$" doc:"Made up by the client for one message, which then arrives once, however often it is sent. With it a message for a computer that is away waits in the hub, for at most 24 hours. Without it such a message is refused"`
	Body           struct {
		Text        string   `json:"text" maxLength:"100000" doc:"Empty only together with attachments"`
		Attachments []string `json:"attachments,omitempty" nullable:"false" maxItems:"20" uniqueItems:"true" doc:"The ids of the uploaded pictures and files that go with the message"`
		When        string   `json:"when,omitempty" enum:"now,after_turn" doc:"now without it. after_turn waits in the hub until the turn of the agent has ended, behind the messages that wait already, and needs an Idempotency-Key. While no turn runs and nothing waits it goes out at once"`
	}
}

type SentMessage struct {
	Queued bool `json:"queued" doc:"The message waits in the hub, until the computer is back or the turn has ended"`
}

type WaitingMessage struct {
	ID        string    `json:"id" format:"uuid"`
	Text      string    `json:"text"`
	CreatedBy string    `json:"createdBy"`
	CreatedAt time.Time `json:"createdAt"`

	Attachments []AgentAttachment `json:"attachments,omitempty" nullable:"false"`
	AfterTurn   bool              `json:"afterTurn,omitempty" doc:"It waits for the end of the turn. Without this it waits for the computer"`
	Revision    int64             `json:"revision,omitempty" doc:"Goes up with every change of the text or the attachments"`
}

type WaitingMessageList struct {
	Items []WaitingMessage `json:"items" nullable:"false"`
	Held  string           `json:"held,omitempty" enum:"stopped,failed,unanswered,limit,refused,old,editing,outdated" doc:"Why the next message after the turn does not go out by itself although no turn runs: how the last turn ended, or that the computer refused the message, that it is older than 24 hours, that somebody edits it, or that the computer needs an update"`
}

type WaitingMessageInput struct {
	PathInput
	MessageID string `path:"messageId" format:"uuid"`
}

type AgentEvent struct {
	Sequence int64         `json:"sequence"`
	Kind     string        `json:"kind" enum:"prompt,message,tool,result,state,error,page,picture" doc:"page is an HTML page and picture a picture that the agent shows. What it shows is the text, and it is the one attachment. A new kind can come, show its text"`
	Text     string        `json:"text,omitempty"`
	Tool     string        `json:"tool,omitempty"`
	Detail   string        `json:"detail,omitempty"`
	Call     string        `json:"call,omitempty" doc:"The same for a tool and its result. A later run of the session can use it again. Missing in what an older computer sent"`
	Action   string        `json:"action,omitempty" enum:"run,read,edit,search,fetch,task,other" doc:"What the tool does. The result can know it better than the tool"`
	About    string        `json:"about,omitempty" doc:"One line: the command, the path in the folder of the session, or what was looked for"`
	Changes  []AgentChange `json:"changes,omitempty" nullable:"false" doc:"What a result changed in files"`
	At       time.Time     `json:"at"`

	Attachments []AgentAttachment `json:"attachments,omitempty" nullable:"false" doc:"What went with a prompt, or with a message that was not delivered, or the page or picture that the agent shows"`
	Asked       *AgentAsked       `json:"asked,omitempty" doc:"A question or a plan that no longer waits, with its answer"`
	News        []AgentWorkerNews `json:"news,omitempty" nullable:"false" doc:"What a manager was told about its workers. The text says the same. Missing when the hub cannot take the text apart"`
	HelperID    string            `json:"helperId,omitempty" format:"uuid" doc:"The helper that the agent started with this step"`
	Forkable    bool              `json:"forkable,omitempty" doc:"Set on the end of a turn whose last answer has a known place in the conversation, so that a new session can go on from it later too"`
	Shortened   bool              `json:"shortened,omitempty" doc:"True when the text or the detail of a step was cut because short steps were asked for"`
	Rewindable  bool              `json:"rewindable,omitempty" doc:"Set on a message of the owner that the conversation may go back to before, unless the agent has forgotten it already"`
	LeftOut     int64             `json:"leftOut,omitempty" doc:"How many characters in the middle of a long output were removed because of its age. A line with … stands in their place"`
}

type AgentEventList struct {
	Items []AgentEvent `json:"items" nullable:"false"`
}

type EventsInput struct {
	PathInput
	After int64 `query:"after" minimum:"0" doc:"Return events after this sequence"`
	Limit int   `query:"limit" minimum:"1" maximum:"500" default:"200"`
	StepsInput
}

type StepsInput struct {
	Steps string `query:"steps" enum:"whole,short" default:"whole" doc:"With short, the input and the output of a tool end after 200 characters. Prompts and messages stay whole"`
}

type AgentApproval struct {
	ID         string     `json:"id" format:"uuid"`
	SessionID  string     `json:"sessionId" format:"uuid"`
	Tool       string     `json:"tool"`
	Summary    string     `json:"summary"`
	Status     string     `json:"status" enum:"pending,allowed,denied,expired"`
	Reason     string     `json:"reason,omitempty" translate:"some"`
	DecidedBy  string     `json:"decidedBy,omitempty"`
	Repeatable bool       `json:"repeatable,omitempty" doc:"True when a yes can also cover exactly the same command until the program of the session ends"`
	ForSession bool       `json:"forSession,omitempty" doc:"True when the yes did so"`
	CreatedAt  time.Time  `json:"createdAt"`
	ExpiresAt  time.Time  `json:"expiresAt" doc:"Without an answer until then, the answer is no and the agent stops its turn"`
	DecidedAt  *time.Time `json:"decidedAt,omitempty"`

	Kind      string          `json:"kind" required:"false" enum:"permission,question,plan" doc:"For a plan the summary is the plan in Markdown, for a question it is the whole question as text"`
	Questions []AgentQuestion `json:"questions,omitempty" nullable:"false"`
	Answers   []AgentAnswer   `json:"answers,omitempty" nullable:"false" doc:"One for each question"`

	KeptAnswer *AgentKeptAnswer `json:"keptAnswer,omitempty" doc:"While the request is pending: the answer that waits until the computer asks again. Afterwards: an answer that never reached the agent"`

	Helper *AgentHelperName `json:"helper,omitempty" doc:"The helper that asks. Missing when the agent itself does"`

	Command *AgentApprovalCommand `json:"command,omitempty" doc:"The plain command that waits for a yes. Missing for everything else, and from a node that is older"`
	Worker  *AgentWorker          `json:"worker,omitempty" doc:"The worker that an agent wants to start on another computer. A yes counts for every worker of the project there, until somebody removes it from the approval rules. Missing for everything else"`
	RuleID  string                `json:"ruleId,omitempty" format:"uuid" doc:"The approval rule that allowed it, or that the yes made"`

	Dangers []string `json:"dangers,omitempty" nullable:"false" doc:"Why the computer calls the command dangerous, such as becomes_root or deletes_elsewhere. A yes needs the signature of the owner then. Missing for everything else"`

	ProjectID string `json:"projectId,omitempty" format:"uuid" doc:"The project of the session that asks"`
	Role      string `json:"role,omitempty" enum:"manager,worker" doc:"What that session is in its project"`
}

type ApprovalsInput struct {
	core.PageInput
	Status    string `query:"status" enum:"pending,allowed,denied,expired"`
	ProjectID string `query:"projectId" format:"uuid" doc:"Only what the sessions of this project ask"`
}

type ApprovalPathInput struct {
	ApprovalID string `path:"approvalId" format:"uuid"`
}

type DecideApprovalInput struct {
	ApprovalPathInput
	Body struct {
		Decision   string `json:"decision" enum:"allow,deny"`
		Reason     string `json:"reason,omitempty" maxLength:"1000"`
		Keep       bool   `json:"keep,omitempty" doc:"When the computer does not listen now, keep the answer and hand it over once it asks the same again, at the latest at expiresAt. Without it a yes is refused with 503 then"`
		ForSession bool   `json:"forSession,omitempty" doc:"Also allow exactly the same command in the same folder until the program of the session ends. Only for a repeatable request"`

		Signature []byte `json:"signature,omitempty" maxLength:"400" doc:"The statement of the question of this request, signed with the key of the owner. Only a yes to a request with dangers needs it"`

		Always *AlwaysAllow `json:"always,omitempty" doc:"Also allow exactly this command from now on. Only with allow, only for a request with a command that may, and only from a device that may trust computers"`

		Answers []AgentAnswer `json:"answers,omitempty" nullable:"false" maxItems:"10" doc:"One for each question. Allow answers a question with them, and approves a plan. Deny lets the agent decide itself, or keeps it planning, with the reason as what it should change"`
	}
}

var openToMachines = []string{
	"stop-agent-session", "interrupt-agent-session", "stop-all-agents", "decide-agent-approval",
	"see-agent-session", "open-agent-page", "open-agent-site", "close-agent-site", "upload-agent-attachment",
}

func (s *Service) Register(parent huma.API, sockets chi.Router) {
	api := core.ChangedByAPerson(parent, "only a person can start or steer an agent, and this device has no owner", openToMachines...)
	sockets.Get("/agent-sessions/{sessionId}/live", s.showLive)
	huma.Register(api, core.Operation("list-agent-providers", http.MethodGet, "/agent-providers", tag, "List the coding agents installed on each node", http.StatusOK), s.listProviders)
	huma.Register(api, core.Operation("list-agent-folders", http.MethodGet, "/agent-folders", tag, "List the folders of a node where agents may work and that hold a Git repository or were used", http.StatusOK), s.listFolders)
	huma.Register(api, core.Operation("list-new-agent-folders", http.MethodGet, "/agent-new-folders", tag, "List the folders of projects where no agent worked yet, on every node", http.StatusOK), s.listNewFolders)
	huma.Register(api, core.Operation("list-agent-sessions", http.MethodGet, "/agent-sessions", tag, "List agent sessions, newest first unless another order is asked for", http.StatusOK), s.listSessions)
	huma.Register(api, core.Operation("start-agent-sessions", http.MethodPost, "/agent-sessions", tag, "Start one session on each target", http.StatusCreated), s.startSessions)
	huma.Register(api, core.Operation("get-agent-session", http.MethodGet, "/agent-sessions/{sessionId}", tag, "Read an agent session", http.StatusOK), s.getSession)
	huma.Register(api, core.Operation("change-agent-session", http.MethodPatch, "/agent-sessions/{sessionId}", tag, "Rename, pin or archive an agent session", http.StatusOK), s.changeSession)
	huma.Register(api, core.Operation("delete-agent-session", http.MethodDelete, "/agent-sessions/{sessionId}", tag, "Delete an agent session that does not work, with everything it did", http.StatusNoContent), s.deleteSession)
	huma.Register(api, core.Operation("stop-agent-session", http.MethodPost, "/agent-sessions/{sessionId}/stop", tag, "Stop an agent session", http.StatusAccepted), s.stopSession)
	huma.Register(api, core.Operation("get-agent-session-room", http.MethodGet, "/agent-sessions/{sessionId}/room", tag, "Tell what fills the conversation of an agent", http.StatusOK), s.readRoomParts)
	huma.Register(api, core.Operation("interrupt-agent-session", http.MethodPost, "/agent-sessions/{sessionId}/interrupt", tag, "Stop the turn of an agent, which then waits for the next message", http.StatusAccepted), s.interruptSession)
	s.registerAtWork(api)
	s.registerStopAll(api)
	s.registerExport(api)
	s.registerSteering(api)
	s.registerChecks(api)
	s.registerSignedSteps(api)
	s.registerApprovalRules(api)
	s.registerTemplates(api)
	s.registerSearch(api)
	s.registerConversations(api)
	s.registerSeen(api)
	huma.Register(api, core.Operation("send-agent-message", http.MethodPost, "/agent-sessions/{sessionId}/messages", tag, "Send a message to an agent session", http.StatusAccepted), s.sendMessage)
	huma.Register(api, core.Operation("list-waiting-agent-messages", http.MethodGet, "/agent-sessions/{sessionId}/messages", tag, "List the messages that wait for the computer or for the end of the turn, oldest first", http.StatusOK), s.listMessages)
	huma.Register(api, core.Operation("take-back-agent-message", http.MethodDelete, "/agent-sessions/{sessionId}/messages/{messageId}", tag, "Take back a message that still waits", http.StatusNoContent), s.removeMessage)
	s.registerQueue(api)
	huma.Register(api, core.Operation("list-agent-events", http.MethodGet, "/agent-sessions/{sessionId}/events", tag, "List what an agent session did, oldest first", http.StatusOK), s.listEvents)
	s.registerHelpers(api)
	s.registerChanges(api)
	s.registerPages(api)
	s.registerArtifacts(api)
	s.registerSites(api)
	s.registerBranch(api)
	s.registerPullRequests(api)
	s.registerWorktrees(api)
	s.registerLeftovers(api)
	s.registerClearing(api)
	s.registerTakeBack(api)
	s.registerRewind(api)
	s.registerLoops(api)
	s.registerGoal(api)
	s.registerAllowance(api)
	s.registerUnfinished(api)
	s.registerPush(api)
	s.registerForks(api)
	s.registerOpinions(api)
	s.registerQuestionChoices(api)
	s.registerHandOver(api)
	s.registerProjects(api)
	s.registerTodos(api)
	s.registerTokens(api)
	s.registerSkills(api)
	s.registerMCPServers(api)
	s.registerMCPLogins(api)
	s.registerInstructions(api)
	s.registerNotes(api)
	s.registerMorning(api)
	huma.Register(api, uploadOperation(), s.uploadAttachment)
	huma.Register(api, attachmentOperation(), s.getAttachmentContent)
	huma.Register(api, core.Operation("list-agent-approvals", http.MethodGet, "/agent-approvals", tag, "List approval requests, newest first", http.StatusOK), s.listApprovals)
	huma.Register(api, core.Operation("get-agent-approval", http.MethodGet, "/agent-approvals/{approvalId}", tag, "Read an approval request", http.StatusOK), s.getApproval)
	huma.Register(api, core.Operation("decide-agent-approval", http.MethodPost, "/agent-approvals/{approvalId}/decision", tag, "Allow or deny a request", http.StatusOK), s.decideApproval)
	huma.Register(api, core.Operation("take-back-agent-answer", http.MethodDelete, "/agent-approvals/{approvalId}/decision", tag, "Take back an answer that still waits for its computer", http.StatusOK), s.removeDecision)
}
