package backuplink

import (
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	Capability nodelink.Capability = "backup"

	MethodNewest = "backup.newest"
	MethodCopied = "backup.copied"
	MethodLook   = "backup.look"
)

type Newest struct {
	HubID     string    `json:"hubId"`
	Name      string    `json:"name"`
	Size      int64     `json:"size"`
	CreatedAt time.Time `json:"createdAt"`
}

type Copied struct {
	Name     string   `json:"name"`
	Problem  string   `json:"problem,omitempty"`
	Unusable []string `json:"unusable,omitempty"`
}
