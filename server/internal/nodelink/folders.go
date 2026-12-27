package nodelink

import (
	"regexp"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/filename"
)

const (
	CapabilityFolders Capability = "folders"

	MethodFoldersCheck  = "folders.check"
	MethodFoldersLook   = "folders.look"
	MethodFoldersWanted = "folders.wanted"
	MethodFoldersReport = "folders.report"
	MethodFoldersState  = "folders.state"
)

type FolderCheck struct {
	FolderID string `json:"folderId,omitempty"`
	Name     string `json:"name"`
	Path     string `json:"path,omitempty"`
}

type FolderPlace struct {
	FolderID string `json:"folderId,omitempty"`
	Path     string `json:"path"`
	Files    int    `json:"files"`
	Bytes    int64  `json:"bytes"`
	More     bool   `json:"more,omitempty"`
	Refusal  string `json:"refusal,omitempty"`
}

type FoldersWanted struct {
	Folders []WantedFolder `json:"folders"`
}

type WantedFolder struct {
	ID           string       `json:"id"`
	Joining      string       `json:"joining"`
	Name         string       `json:"name"`
	Path         string       `json:"path"`
	MayHoldFiles bool         `json:"mayHoldFiles,omitempty"`
	Peers        []FolderPeer `json:"peers"`
}

type FolderPeer struct {
	Name     string `json:"name"`
	EngineID string `json:"engineId"`
	Address  string `json:"address,omitempty"`
}

type FoldersReport struct {
	EngineID string         `json:"engineId,omitempty"`
	Port     int            `json:"port,omitempty"`
	Problem  string         `json:"problem,omitempty"`
	Folders  []FolderReport `json:"folders,omitempty"`
}

type FolderReport struct {
	ID      string `json:"id"`
	Joining string `json:"joining"`
	Problem string `json:"problem,omitempty"`
}

type FolderPhase string

const (
	FolderRests  FolderPhase = "rests"
	FolderWorks  FolderPhase = "works"
	FolderPaused FolderPhase = "paused"
	FolderFails  FolderPhase = "fails"
)

type FolderObstacle string

const (
	FolderPeerSilent    FolderObstacle = "silent"
	FolderPeerRefuses   FolderObstacle = "refused"
	FolderPeerNoWay     FolderObstacle = "no_way"
	FolderPeerNoAddress FolderObstacle = "no_address"
	FolderPeerBreaksOff FolderObstacle = "breaks_off"
)

type FolderStates struct {
	Folders []FolderState `json:"folders"`
}

type FolderState struct {
	ID          string            `json:"id"`
	Joining     string            `json:"joining"`
	Phase       FolderPhase       `json:"phase"`
	Missing     int64             `json:"missing,omitempty"`
	Bytes       int64             `json:"bytes,omitempty"`
	Failed      int64             `json:"failed,omitempty"`
	Leftovers   int64             `json:"leftovers,omitempty"`
	Unread      int64             `json:"unread,omitempty"`
	IsUnwatched bool              `json:"isUnwatched,omitempty"`
	Sequence    int64             `json:"sequence,omitempty"`
	Peers       []FolderPeerState `json:"peers"`
}

type FolderPeerState struct {
	EngineID string         `json:"engineId"`
	IsLinked bool           `json:"isLinked,omitempty"`
	LastSeen *time.Time     `json:"lastSeen,omitempty"`
	Obstacle FolderObstacle `json:"obstacle,omitempty"`
	Seen     int64          `json:"seen,omitempty"`
}

var folderEngineID = regexp.MustCompile(`^[A-Z2-7]{7}(-[A-Z2-7]{7}){7}$`)

func IsFolderEngineID(id string) bool {
	return folderEngineID.MatchString(id)
}

func UsualFolderPath(name string) string {
	return "~/Synced/" + strings.TrimLeft(filename.Safe(name), ".")
}
