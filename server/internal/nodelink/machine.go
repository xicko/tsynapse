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

type DiskRole string

const (
	DiskHome   DiskRole = "home"
	DiskSystem DiskRole = "system"
	DiskHost   DiskRole = "host"
)

type Disk struct {
	Name          string   `json:"name,omitempty"`
	Role          DiskRole `json:"role"`
	FreeBytes     int64    `json:"freeBytes"`
	TotalBytes    int64    `json:"totalBytes"`
	FullInSeconds int64    `json:"fullInSeconds,omitempty"`
	HasGrown      bool     `json:"hasGrown,omitempty"`
}

type Disks struct {
	Disks []Disk `json:"disks"`
}
