package vitals

import (
	"net/http"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestGraphicsCardsAreReadOnlyWhileSomebodyLooks(t *testing.T) {
	t.Parallel()
	var turns, asked atomic.Int64
	busy := 41.26
	b := newBench(t, func(_ string, body any) (any, error) {
		told := toldAt(100+turns.Add(1), 1000, 0)
		if wish, isWish := body.(nodelink.VitalsRequest); isWish && wish.Graphics {
			asked.Add(1)
			told.Graphics = []nodelink.GraphicsVitals{
				{Name: strings.Repeat("a", 200), BusyPercent: &busy, Memory: &nodelink.MemoryVitals{UsedBytes: 1, TotalBytes: 2}},
				{Name: "Example", Asleep: true},
			}
		}
		return told, nil
	})
	if err := b.service.keep(t.Context(), noon); err != nil {
		t.Fatal(err)
	}
	if asked.Load() != 0 {
		t.Error("the minute that is kept asks for the graphics cards")
	}
	response := coretest.Serve(t, b.service, coretest.Caller).Get("/devices/nDESK/vitals")
	coretest.WantStatus(t, response.Code, http.StatusOK)
	cards := coretest.Decode[ComputerVitals](t, response.Body.Bytes()).Graphics
	if len(cards) != 2 || len([]rune(cards[0].Name)) != longestCardName || *cards[0].Percent != 41.3 || cards[0].Memory.TotalBytes != 2 {
		t.Fatalf("it has %+v", cards)
	}
	if !cards[1].Asleep || cards[1].Percent != nil || cards[1].Memory != nil {
		t.Errorf("a card that sleeps is %+v", cards[1])
	}
}
