package jobs

import "time"

type AgentPrompt struct {
	Text      string `json:"text" maxLength:"100000" doc:"Empty once a prompt that is sent one time went out. The session has it"`
	SessionID string `json:"sessionId,omitempty" format:"uuid" doc:"Send the prompt to this session, after its turn. Without it each run starts a new session"`

	NodeID         string `json:"nodeId,omitempty" maxLength:"64" doc:"For a new session"`
	Provider       string `json:"provider,omitempty" maxLength:"40" doc:"For a new session"`
	Directory      string `json:"directory,omitempty" maxLength:"1000" doc:"For a new session"`
	Model          string `json:"model,omitempty" maxLength:"100" doc:"For a new session. Without it the agent decides"`
	Effort         string `json:"effort,omitempty" pattern:"^[a-z][a-z0-9_-]{0,39}$" doc:"For a new session. Without it the agent decides"`
	ApprovalPolicy string `json:"approvalPolicy,omitempty" enum:"ask,read_only,edit,auto" doc:"For a new session. Without it the prompt gets the one of the settings when it is planned, and keeps it when they change. A session that exists keeps its own"`
	WorktreeFrom   string `json:"worktreeFrom,omitempty" maxLength:"250" doc:"For a new session: make a Git worktree with a new branch for each run, which begins from this branch"`
	PlanFirst      bool   `json:"planFirst,omitempty" doc:"For a new session: the agent changes nothing before its plan is approved. Not together with read_only"`

	WhenAway  string `json:"whenAway,omitempty" enum:"wait,skip" doc:"What happens when the computer is off at the time. wait without it: the prompt goes out when the computer is back"`
	Wake      bool   `json:"wake,omitempty" doc:"Wake the computer with Wake on LAN when it is off at the time, once for each run. Only a computer of the one who made the plan, and only while waking is on in the settings. When it does not come, whenAway decides"`
	WaitHours int32  `json:"waitHours,omitempty" minimum:"1" maximum:"48" doc:"How long the prompt can wait for its computer or for another agent in its folder, 12 without it"`
}

type JobLimits struct {
	EndsAt   *time.Time `json:"endsAt,omitempty" doc:"No prompt goes out after this time"`
	MostRuns *int32     `json:"mostRuns,omitempty" minimum:"1" maximum:"1000" doc:"How often the prompt goes out at most"`
}
