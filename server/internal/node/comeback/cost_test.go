package comeback

import (
	"log/slog"
	"testing"
)

func BenchmarkOneLook(b *testing.B) {
	keeper := New(b.TempDir(), slog.New(slog.DiscardHandler))
	for b.Loop() {
		if err := keeper.look(b.Context()); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkEachPart(b *testing.B) {
	for kind, list := range listers() {
		b.Run(string(kind), func(b *testing.B) {
			for b.Loop() {
				if _, err := list(b.Context()); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
