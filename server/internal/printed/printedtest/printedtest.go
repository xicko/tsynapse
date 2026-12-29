package printedtest

import (
	"bytes"
	"strings"
	"sync"
)

type Buffer struct {
	mutex sync.Mutex
	text  bytes.Buffer
}

func (b *Buffer) Write(printed []byte) (int, error) {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	return b.text.Write(printed)
}

func (b *Buffer) String() string {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	return b.text.String()
}

func (b *Buffer) Count(words string) int {
	return strings.Count(b.String(), words)
}
