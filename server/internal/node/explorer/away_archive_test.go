//go:build unix

package explorer

import (
	"testing"

	"github.com/xicko/tsynapse/server/internal/node/servers/serverstest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

func (b *bench) packedFar(serve func(b *bench, folder string) nodelink.ExplorerServer, content []byte) (string, *serverstest.Gate) {
	b.Helper()
	b.piece = testPiece
	b.write("far/", "mine/")
	b.zipped("far/a.zip", inZip{name: "long", content: string(content)}, inZip{name: "small.txt", content: "small"})
	return b.behindAGate(serve, "far")
}

func TestAnArchiveOnAServerThatComesBackGoesOn(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"sftp", "webdav"} {
		for kind, one := range map[string]struct {
			item, arrives string
			files         int64
		}{jobUnzip: {"a.zip", "mine/a/long", 2}, jobCopy: {"a.zip/long", "mine/long", 1}} {
			t.Run(name+" "+kind, func(t *testing.T) {
				t.Parallel()
				b := newBench(t)
				b.pauses = forLong
				content := noise(8, longFile)
				place, gate := b.packedFar(everyServer()[name], content)
				b.works()
				gate.CutAfter(longFile * 3 / 4)
				id := b.begins(kind, to("home", "mine"), far(place, one.item)...)
				until.True(t, "the job to wait for the server", func() bool { return b.jobNow(id).IsAway })
				gate.Open()
				told := b.ended(id)
				b.wantDone("after the cut", told, one.files)
				if told.IsAway || told.DoneBytes != *told.Bytes {
					t.Errorf("the job is %+v", told)
				}
				b.wantSame("after the cut", one.arrives, content)
				b.hasNoHalfFile("after the cut")
			})
		}
	}
}

func TestUnpackingThatFailedIsTriedAgain(t *testing.T) {
	t.Parallel()
	for name, change := range map[string]func(b *bench){
		"as it was": func(*bench) {},
		"another archive is there": func(b *bench) {
			b.zipped("far/a.zip", inZip{name: "long", content: string(noise(10, longFile+testPiece))}, inZip{name: "small.txt", content: "small"})
		},
	} {
		for _, isEarly := range []bool{true, false} {
			t.Run(name+map[bool]string{true: ", cut early", false: ", cut late"}[isEarly], func(t *testing.T) {
				t.Parallel()
				b := newBench(t)
				wanted := noise(9, longFile)
				place, gate := b.packedFar(everyServer()["sftp"], wanted)
				b.works()
				gate.CutAfter(map[bool]int64{true: longFile / 16, false: longFile * 3 / 4}[isEarly])
				told := b.ended(b.begins(jobUnzip, to("home", "mine"), far(place, "a.zip")...))
				if told.State != jobFailed || !told.CanRetry || told.Problems[0].Code != nodelink.CodeExplorerUnreachable {
					t.Fatalf("without the server the job is %+v", told)
				}
				change(b)
				if name != "as it was" {
					wanted = noise(10, longFile+testPiece)
				}
				gate.Open()
				b.triesAgain(told.ID)
				b.wantDone("tried again", b.ended(told.ID), 2)
				b.wantSame("tried again", "mine/a/long", wanted)
				b.hasNoHalfFile("tried again")
			})
		}
	}
}
