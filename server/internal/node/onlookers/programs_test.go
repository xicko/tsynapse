package onlookers

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestTheListOfProgramsHoldsThisOne(t *testing.T) {
	t.Parallel()
	began := time.Now()
	listed, err := listPrograms(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	at := slices.IndexFunc(listed, func(one program) bool { return int(one.id) == os.Getpid() })
	if at < 0 || listed[at].name == "" || !strings.HasPrefix(filepath.Base(os.Args[0]), listed[at].name) {
		t.Fatalf("this program is not among %v", listed)
	}
	if arguments, err := argumentsOf(t.Context(), listed[at].id); err != nil || !slices.Equal(arguments, os.Args) {
		t.Errorf("its arguments are %q, %v, want %q", arguments, err, os.Args)
	}
	if since, err := startOf(t.Context(), listed[at].id); err != nil || since.IsZero() || since.After(began.Add(time.Second)) {
		t.Errorf("it began at %v, %v", since, err)
	}
}

type asking struct{}

func (asking) look(_ context.Context, running programs) ([]nodelink.ScreenView, error) {
	_, err := running()
	return nil, err
}

func TestALookListsTheProgramsOnce(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		ctx, end := context.WithCancel(t.Context())
		asked := 0
		keeper := keeping(func(context.Context) ([]program, error) { asked++; return nil, nil }, asking{}, asking{}, slog.New(slog.DiscardHandler))
		go keeper.Run(ctx)
		synctest.Wait()
		end()
		synctest.Wait()
		if asked != 1 {
			t.Errorf("the programs were listed %d times in one look", asked)
		}
	})
}

func BenchmarkOneLook(b *testing.B) {
	keeper := New(slog.New(slog.DiscardHandler))
	for b.Loop() {
		running := sync.OnceValues(func() ([]program, error) { return listPrograms(b.Context()) })
		for _, at := range []source{keeper.screen, keeper.phones} {
			if _, err := keeper.lookAt(b.Context(), at, running); err != nil {
				b.Fatal(err)
			}
		}
	}
}
