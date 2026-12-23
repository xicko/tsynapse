package notifications

import (
	"log/slog"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

const (
	mostGrowth   = 5 << 20
	manyMessages = 200
)

func TestLongTextsAreNotHeldInMemory(t *testing.T) {
	blank := strings.Repeat(" ", 1<<17)
	reader := desktopReader()
	executor := newExecutor(nil, nil, slog.New(slog.DiscardHandler))
	before := heldMemory()
	for number := range manyMessages {
		short := strconv.Itoa(number)
		texts := hints{"title": hint(blank + short), "body": hint(blank + short)}
		for _, message := range []string{"id" + blank + short, "id" + short} {
			post, shown := reader.read(addNotification("org.example.Chat"+blank, message, texts))
			if !shown {
				t.Fatal("a long notification was not read")
			}
			executor.accept(post)
		}
		post, _ := reader.read(notify(blank+"chat", 0, "Ann", blank+"<b>"+short+"</b>", hints{"desktop-entry": hint(blank + "chat")}))
		executor.accept(post)
	}
	if growth := heldMemory() - before; growth > mostGrowth {
		t.Errorf("%d short notifications hold %d MB", len(executor.outbox.entries), growth>>20)
	}
	if kept := executor.outbox.entries; len(kept) < manyMessages || kept[len(kept)-1].content.Body != "199" {
		t.Errorf("kept %d notifications, the last says %q", len(kept), kept[len(kept)-1].content.Body)
	}
	runtime.KeepAlive(reader)
}

func heldMemory() int64 {
	runtime.GC()
	runtime.GC()
	var memory runtime.MemStats
	runtime.ReadMemStats(&memory)
	return int64(memory.HeapAlloc)
}
