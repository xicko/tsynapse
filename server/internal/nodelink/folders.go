package nodelink

import (
	"regexp"
	"strings"

	"github.com/xicko/tsynapse/server/internal/filename"
)

const (
	CapabilityFolders Capability = "folders"

	MethodFoldersCheck  = "folders.check"
	MethodFoldersLook   = "folders.look"
	MethodFoldersWanted = "folders.wanted"
	MethodFoldersReport = "folders.report"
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

var folderEngineID = regexp.MustCompile(`^[A-Z2-7]{7}(-[A-Z2-7]{7}){7}$`)

func IsFolderEngineID(id string) bool {
	return folderEngineID.MatchString(id)
}

func UsualFolderPath(name string) string {
	return "~/Synced/" + strings.TrimLeft(filename.Safe(name), ".")
}
