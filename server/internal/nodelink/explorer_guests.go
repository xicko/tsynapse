package nodelink

import (
	"net/netip"
	"time"
)

const (
	MethodExplorerAdmit = "explorer.admit"
	MethodExplorerVisit = "explorer.visit"
	MethodExplorerDoor  = "explorer.door"
	MethodExplorerSend  = "explorer.send"
	MethodExplorerThere = "explorer.there"
	MethodExplorerMeet  = "explorer.meet"
	MethodExplorerRelay = "explorer.relay"
)

const LargestExplorerPiece = 8 << 20

const (
	VisitLook   = "look"
	VisitMake   = "make"
	VisitDress  = "dress"
	VisitPut    = "put"
	VisitSettle = "settle"
	VisitDrop   = "drop"
	VisitLeave  = "leave"
)

type ExplorerAdmit struct {
	SenderID string       `json:"senderId"`
	Key      string       `json:"key"`
	To       ExplorerSpot `json:"to"`
}

type ExplorerGuest struct {
	ID     string `json:"id"`
	Folder string `json:"folder"`
}

type ExplorerHost struct {
	DeviceID string        `json:"deviceId"`
	Guest    ExplorerGuest `json:"guest"`
}

type ExplorerSending struct {
	ExplorerNewJob

	Host ExplorerHost `json:"host"`
}

type ExplorerVisit struct {
	Guest     string    `json:"guest"`
	SenderID  string    `json:"senderId,omitempty"`
	Number    int64     `json:"number,omitempty"`
	Do        string    `json:"do"`
	Folder    string    `json:"folder,omitempty"`
	Name      string    `json:"name,omitempty"`
	Replaces  bool      `json:"replaces,omitempty"`
	IsLasting bool      `json:"isLasting,omitempty"`
	Mode      uint32    `json:"mode,omitempty"`
	ChangedAt time.Time `json:"changedAt,omitzero"`
	Offset    int64     `json:"offset,omitempty"`
	Length    int64     `json:"length,omitempty"`
	SHA256    string    `json:"sha256,omitempty"`
	IsEnd     bool      `json:"isEnd,omitempty"`
	Ticket    string    `json:"ticket,omitempty"`
}

type ExplorerSeen struct {
	Mode      uint32    `json:"mode,omitempty"`
	SizeBytes int64     `json:"sizeBytes,omitempty"`
	ChangedAt time.Time `json:"changedAt,omitzero"`
}

type ExplorerThere struct {
	DeviceID string        `json:"deviceId"`
	Visit    ExplorerVisit `json:"visit"`
}

type ExplorerDoor struct {
	Guest    string     `json:"guest"`
	SenderID string     `json:"senderId"`
	Address  netip.Addr `json:"address"`
}

type ExplorerOpenDoor struct {
	Port        uint16 `json:"port"`
	SenderKey   string `json:"senderKey"`
	ReceiverKey string `json:"receiverKey"`
}

type ExplorerMeet struct {
	DeviceID string `json:"deviceId"`
	Guest    string `json:"guest"`
}

type ExplorerMet struct {
	ComputerURL string `json:"computerUrl"`
	SenderKey   string `json:"senderKey"`
	ReceiverKey string `json:"receiverKey"`
}

type ExplorerRelay struct {
	DeviceID string `json:"deviceId"`
	Length   int64  `json:"length"`
}

type ExplorerTicket struct {
	Ticket string `json:"ticket"`
}
