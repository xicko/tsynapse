package nodelink

import "time"

const CapabilityExplorer Capability = "explorer"

const (
	MethodExplorerPlaces     = "explorer.places"
	MethodExplorerList       = "explorer.list"
	MethodExplorerLook       = "explorer.look"
	MethodExplorerOpen       = "explorer.open"
	MethodExplorerRead       = "explorer.read"
	MethodExplorerThumbnail  = "explorer.thumbnail"
	MethodExplorerMakeFolder = "explorer.makeFolder"
	MethodExplorerRename     = "explorer.rename"
	MethodExplorerStart      = "explorer.start"
	MethodExplorerJobs       = "explorer.jobs"
	MethodExplorerAnswer     = "explorer.answer"
	MethodExplorerUndo       = "explorer.undo"
	MethodExplorerStop       = "explorer.stop"
	MethodExplorerJobChanged = "explorer.jobChanged"
	MethodExplorerRetry      = "explorer.retry"
	MethodExplorerExpect     = "explorer.expect"

	MethodExplorerCheckServer  = "explorer.checkServer"
	MethodExplorerKeepServer   = "explorer.keepServer"
	MethodExplorerForgetServer = "explorer.forgetServer"
)

const (
	CodeExplorerMissing     Code = "explorer.missing"
	CodeExplorerExists      Code = "explorer.exists"
	CodeExplorerStale       Code = "explorer.stale"
	CodeExplorerDenied      Code = "explorer.denied"
	CodeExplorerFull        Code = "explorer.full"
	CodeExplorerNotEmpty    Code = "explorer.not_empty"
	CodeExplorerBadName     Code = "explorer.bad_name"
	CodeExplorerTooLarge    Code = "explorer.too_large"
	CodeExplorerGone        Code = "explorer.gone"
	CodeExplorerBusy        Code = "explorer.busy"
	CodeExplorerLogin       Code = "explorer.login"
	CodeExplorerChangedKey  Code = "explorer.changed_key"
	CodeExplorerUnreachable Code = "explorer.unreachable"
	CodeExplorerUnsupported Code = "explorer.unsupported"
	CodeExplorerFailed      Code = "explorer.failed"
	CodeExplorerReading     Code = "explorer.reading"
	CodeExplorerLocked      Code = "explorer.locked"
	CodeExplorerDamaged     Code = "explorer.damaged"
)

const (
	LongestExplorerPath  = 4096
	LongestExplorerName  = 255
	LongestExplorerPlace = 200
	MostExplorerEntries  = 1000
	MostExplorerItems    = 1000
	MostExplorerExpected = 500
)

type ExplorerSpot struct {
	PlaceID string `json:"placeId"`
	Path    string `json:"path"`
}

type ExplorerPlace struct {
	ID         string   `json:"id"`
	Kind       string   `json:"kind"`
	Name       string   `json:"name,omitempty"`
	Folder     string   `json:"folder,omitempty"`
	Server     string   `json:"server,omitempty"`
	State      string   `json:"state"`
	Reason     string   `json:"reason,omitempty"`
	Can        []string `json:"can"`
	FreeBytes  *int64   `json:"freeBytes,omitempty"`
	TotalBytes *int64   `json:"totalBytes,omitempty"`

	Address *ExplorerAddress `json:"address,omitempty"`
}

type ExplorerAddress struct {
	Host        string `json:"host"`
	Port        int    `json:"port,omitempty"`
	Login       string `json:"login,omitempty"`
	Folder      string `json:"folder,omitempty"`
	IsEncrypted bool   `json:"isEncrypted"`
}

type ExplorerServer struct {
	PlaceID          string  `json:"placeId,omitempty"`
	Server           *string `json:"server,omitempty"`
	Name             *string `json:"name,omitempty"`
	Host             *string `json:"host,omitempty"`
	Port             *int    `json:"port,omitempty"`
	Login            *string `json:"login,omitempty"`
	Password         *string `json:"password,omitempty"`
	Folder           *string `json:"folder,omitempty"`
	IsEncrypted      *bool   `json:"isEncrypted,omitempty"`
	TrustFingerprint string  `json:"trustFingerprint,omitempty"`
}

type ExplorerServerCheck struct {
	State       string `json:"state"`
	Reason      string `json:"reason,omitempty"`
	Fingerprint string `json:"fingerprint,omitempty"`
}

type ExplorerPlaceID struct {
	PlaceID string `json:"placeId"`
}

type ExplorerPlaces struct {
	Items []ExplorerPlace `json:"items"`
}

type ExplorerList struct {
	ExplorerSpot

	Sort       string `json:"sort,omitempty"`
	Descending bool   `json:"descending,omitempty"`
	Hidden     bool   `json:"hidden,omitempty"`
	Search     string `json:"search,omitempty"`
	Limit      int    `json:"limit"`
	Cursor     string `json:"cursor,omitempty"`
}

type ExplorerEntry struct {
	Name         string     `json:"name"`
	Kind         string     `json:"kind"`
	LeadsTo      string     `json:"leadsTo,omitempty"`
	SizeBytes    *int64     `json:"sizeBytes,omitempty"`
	ChangedAt    *time.Time `json:"changedAt,omitempty"`
	IsHidden     bool       `json:"isHidden,omitempty"`
	IsReadOnly   bool       `json:"isReadOnly,omitempty"`
	HasThumbnail bool       `json:"hasThumbnail,omitempty"`
	IsArchive    bool       `json:"isArchive,omitempty"`
}

type ExplorerFolder struct {
	Items      []ExplorerEntry `json:"items"`
	Total      int             `json:"total"`
	NextCursor string          `json:"nextCursor,omitempty"`
	Mark       string          `json:"mark"`
	CanWrite   bool            `json:"canWrite"`
	Archive    string          `json:"archive,omitempty"`

	NotShown *ExplorerNotShown `json:"notShown,omitempty"`
}

type ExplorerNotShown struct {
	Count int    `json:"count"`
	Why   string `json:"why"`
}

type ExplorerDetails struct {
	ExplorerEntry

	Folder    string     `json:"folder,omitempty"`
	Target    string     `json:"target,omitempty"`
	CreatedAt *time.Time `json:"createdAt,omitempty"`
	IsPrivate bool       `json:"isPrivate,omitempty"`
}

type ExplorerOpened struct {
	Name      string `json:"name"`
	SizeBytes int64  `json:"sizeBytes"`
	Version   string `json:"version"`
	Start     []byte `json:"start,omitempty"`
	IsPrivate bool   `json:"isPrivate,omitempty"`
}

type ExplorerRead struct {
	ExplorerSpot

	Version string `json:"version"`
	Offset  int64  `json:"offset"`
	Length  int64  `json:"length"`
	Ticket  string `json:"ticket"`
}

type ExplorerThumbnail struct {
	JPEG      []byte `json:"jpeg"`
	IsPrivate bool   `json:"isPrivate,omitempty"`
}

type ExplorerNamed struct {
	ExplorerSpot

	Name string `json:"name"`
}

type ExplorerWholeFolder struct {
	ExplorerSpot

	Hidden bool     `json:"hidden,omitempty"`
	Search string   `json:"search,omitempty"`
	Except []string `json:"except,omitempty"`
	Mark   string   `json:"mark"`
}

type ExplorerNewJob struct {
	Key       string               `json:"key"`
	Kind      string               `json:"kind"`
	Items     []ExplorerSpot       `json:"items,omitempty"`
	AllIn     *ExplorerWholeFolder `json:"allIn,omitempty"`
	To        *ExplorerSpot        `json:"to,omitempty"`
	Name      string               `json:"name,omitempty"`
	WhenThere string               `json:"whenThere,omitempty"`
}

type ExplorerExpected struct {
	SenderID string       `json:"senderId"`
	Keys     []string     `json:"keys"`
	To       ExplorerSpot `json:"to"`
}

type ExplorerQuestion struct {
	Name  string        `json:"name"`
	Here  ExplorerEntry `json:"here"`
	There ExplorerEntry `json:"there"`
}

type ExplorerProblem struct {
	Path   string `json:"path"`
	Code   Code   `json:"code"`
	Reason string `json:"reason"`
}

type ExplorerJob struct {
	ID           string            `json:"id"`
	Kind         string            `json:"kind"`
	State        string            `json:"state"`
	ToDeviceID   string            `json:"toDeviceId,omitempty"`
	IsAway       bool              `json:"isAway,omitempty"`
	Names        []string          `json:"names"`
	ItemCount    int               `json:"itemCount"`
	DoneFiles    int64             `json:"doneFiles"`
	DoneBytes    int64             `json:"doneBytes"`
	Files        *int64            `json:"files,omitempty"`
	Bytes        *int64            `json:"bytes,omitempty"`
	Current      string            `json:"current,omitempty"`
	Question     *ExplorerQuestion `json:"question,omitempty"`
	Problems     []ExplorerProblem `json:"problems"`
	ProblemCount int               `json:"problemCount"`
	CanUndo      bool              `json:"canUndo"`
	CanRetry     bool              `json:"canRetry,omitempty"`
	Undoes       string            `json:"undoes,omitempty"`

	StartedAt time.Time  `json:"startedAt"`
	EndedAt   *time.Time `json:"endedAt,omitempty"`
}

type ExplorerJobs struct {
	Items []ExplorerJob `json:"items"`
}

type ExplorerJobID struct {
	ID string `json:"id"`
}

type ExplorerJobChanged struct {
	ExplorerJobID

	Ended *ExplorerJobEnded `json:"ended,omitempty"`
}

const ExplorerUndo = "undo"

type ExplorerJobEnded struct {
	Kind         string           `json:"kind"`
	HasFailed    bool             `json:"hasFailed,omitempty"`
	Names        []string         `json:"names"`
	ItemCount    int              `json:"itemCount"`
	DoneFiles    int64            `json:"doneFiles"`
	ProblemCount int              `json:"problemCount,omitempty"`
	Problem      *ExplorerProblem `json:"problem,omitempty"`
	At           *ExplorerSpot    `json:"at,omitempty"`
	EndedAt      time.Time        `json:"endedAt"`
}

type ExplorerAnswer struct {
	ID        string `json:"id"`
	WhenThere string `json:"whenThere"`
	ForAll    bool   `json:"forAll,omitempty"`
}
