//go:build darwin || linux

package tmux

import (
	"bytes"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"
)

const (
	aFlood     = 512 << 10
	readerRest = 8 * time.Millisecond
)

func TestTheLastOutputComesAfterAFlood(t *testing.T) {
	t.Parallel()
	keeper := newKeeper(t, time.Hour)
	for range 4 {
		opened, _ := keeper.script(t, `trap : INT; yes 0123456789abcdef; echo THE-END; sleep 600`)
		t.Cleanup(opened.Close)
		flooded, ended := make(chan struct{}), make(chan struct{})
		go func() {
			defer close(ended)
			buffer := make([]byte, 4<<10)
			var tail []byte
			seen := 0
			for !bytes.Contains(tail, []byte("THE-END")) {
				count, err := opened.Read(buffer)
				if err != nil {
					return
				}
				tail = append(tail[max(0, len(tail)-len("THE-END")):], buffer[:count]...)
				if seen < aFlood && seen+count >= aFlood {
					close(flooded)
				}
				seen += count
				<-time.After(readerRest)
			}
		}()
		<-flooded
		opened.Type([]byte{3})
		select {
		case <-ended:
		case <-time.After(until.Patience()):
			t.Fatal("the output after the flood never came")
		}
	}
}
