package core

import (
	"crypto/rand"
	"encoding/binary"
	"time"

	"github.com/google/uuid"
)

const (
	stampBytes  = 6
	latestStamp = 1<<48 - 1
	mostOrdered = 1<<12 - 1
)

func IDAt(moment time.Time) uuid.UUID {
	id := uuid.UUID{}
	_, _ = rand.Read(id[stampBytes:])
	stamp := min(max(moment.UnixMilli(), 0), latestStamp)
	whole := binary.BigEndian.AppendUint64(nil, uint64(stamp))
	copy(id[:stampBytes], whole[len(whole)-stampBytes:])
	id[6] = id[6]&0x0f | 0x70
	id[8] = id[8]&0x3f | 0x80
	return id
}

func OrderedIDAt(moment time.Time, order int) uuid.UUID {
	id := IDAt(moment)
	binary.BigEndian.PutUint16(id[stampBytes:], 0x7000|uint16(min(max(order, 0), mostOrdered)))
	return id
}
