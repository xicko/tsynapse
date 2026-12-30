package core

type Category string

const (
	CategoryAgents       Category = "agents"
	CategoryAgentsAtWork Category = "agents-at-work"
	CategoryBeforeUnlock Category = "before-unlock"
	CategoryBroadcast    Category = "broadcast"
	CategoryCommands     Category = "commands"
	CategoryComputers    Category = "computers"
	CategoryConsents     Category = "consents"
	CategoryDevices      Category = "devices"
	CategoryFiles        Category = "files"
	CategoryHubBack      Category = "hub-back"
	CategoryJobs         Category = "jobs"
	CategoryMorning      Category = "morning"
	CategoryNote         Category = "note"
	CategoryNotification Category = "notification"
	CategoryNudge        Category = "nudge"
	CategoryPage         Category = "page"
	CategoryProblems     Category = "problems"
	CategoryRing         Category = "ring"
	CategoryRules        Category = "rules"
	CategoryTest         Category = "test"
	CategoryWithdrawal   Category = "withdrawal"
)

const (
	ShowsArtifacts         = "artifacts"
	ShowsReview            = "review"
	ShowsSecurity          = "security"
	ShowsWirelessDebugging = "wireless-debugging"
)
