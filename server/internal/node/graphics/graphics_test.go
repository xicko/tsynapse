package graphics

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

func TestTheCardsHaveTimeToSleepBetweenTwoLooks(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		looks := 0
		cards := &Cards{now: time.Now, look: func(context.Context) []nodelink.GraphicsVitals {
			looks++
			return []nodelink.GraphicsVitals{{Name: "Example"}}
		}}
		for range 5 {
			if read := cards.Read(t.Context()); len(read) != 1 {
				t.Fatalf("it reads %+v", read)
			}
			until.StillAfter(3 * time.Second)
		}
		if looks != 1 {
			t.Errorf("it looked %d times in 15 seconds", looks)
		}
		cards.Read(t.Context())
		if looks != 2 {
			t.Errorf("it looked %d times after 15 seconds", looks)
		}
	})
}

func TestASlowCardHoldsNothingUp(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		cards := &Cards{now: time.Now, look: func(context.Context) []nodelink.GraphicsVitals {
			<-time.After(2 * patience)
			return []nodelink.GraphicsVitals{{Name: "Example"}}
		}}
		began := time.Now()
		if read := cards.Read(t.Context()); len(read) != 0 || time.Since(began) != patience {
			t.Errorf("after %v it reads %+v", time.Since(began), read)
		}
		until.StillAfter(patience + time.Second)
		if read := cards.Read(t.Context()); len(read) != 1 {
			t.Errorf("later it reads %+v", read)
		}
	})
}
