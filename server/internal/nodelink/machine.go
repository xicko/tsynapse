package nodelink

type MachineKind string

const (
	KindPhone   MachineKind = "phone"
	KindTablet  MachineKind = "tablet"
	KindLaptop  MachineKind = "laptop"
	KindDesktop MachineKind = "desktop"
	KindServer  MachineKind = "server"
	KindUnknown MachineKind = "unknown"
)

type Machine struct {
	Kind       MachineKind `json:"kind"`
	Model      string      `json:"model,omitempty"`
	System     string      `json:"system,omitempty"`
	ChosenName string      `json:"chosenName,omitempty"`
}

type Disk struct {
	FreeBytes  int64 `json:"freeBytes"`
	TotalBytes int64 `json:"totalBytes"`
}
