package wts

const (
	OwnSession = ^uint32(0)

	stateLocked = 0
)

type Details struct {
	Level uint32
	_     [2]uint32
	State uint32
	Flags int32
}

func (d Details) IsLocked() bool {
	return d.Flags == stateLocked
}
