//go:build darwin || linux

package tmux

import (
	"bytes"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"
)

const (
	floodLasts = 3 * time.Second
	readerRest = 8 * time.Millisecond
)

func TestTheLastOutputComesAfterAFlood(t *testing.T) {
	t.Parallel()
	keeper := newKeeper(t, time.Hour)
	for range 4 {
		opened, _ := keeper.script(t, `trap : INT; yes 0123456789abcdef; echo THE-END; sleep 600`)
		t.Cleanup(opened.Close)
		ended := make(chan struct{})
		go func() {
			defer close(ended)
			buffer := make([]byte, 4<<10)
			var tail []byte
			for !bytes.Contains(tail, []byte("THE-END")) {
				count, err := opened.Read(buffer)
				if err != nil {
					return
				}
				tail = append(tail[max(0, len(tail)-len("THE-END")):], buffer[:count]...)
				time.Sleep(readerRest)
			}
		}()
		time.Sleep(floodLasts)
		opened.Type([]byte{3})
		select {
		case <-ended:
		case <-time.After(until.Patience()):
			t.Fatal("the output after the flood never came")
		}
	}
}
