package comeback

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"testing"
	"time"
)

type computer struct {
	t      *testing.T
	folder string
	start  string
	now    time.Time
	runs   []Thing
	broken map[Kind]bool
}

func (c *computer) node() *Keeper {
	c.t.Helper()
	keeper := New(c.folder, slog.New(slog.DiscardHandler))
	keeper.start = func() (string, error) { return c.start, nil }
	keeper.now = func() time.Time { return c.now }
	keeper.listers = map[Kind]Lister{}
	for _, kind := range []Kind{Service, Tmux, Port} {
		keeper.listers[kind] = func(context.Context) ([]Thing, error) {
			if c.broken[kind] {
				return nil, errors.New("does not answer")
			}
			return slices.DeleteFunc(slices.Clone(c.runs), func(one Thing) bool { return one.Kind != kind }), nil
		}
	}
	if err := keeper.begin(); err != nil {
		c.t.Fatal(err)
	}
	return keeper
}

func look(t *testing.T, keeper *Keeper, times int) {
	t.Helper()
	for range times {
		if err := keeper.look(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
}

func wantMissing(t *testing.T, keeper *Keeper, want ...string) {
	t.Helper()
	var ids []string
	for _, one := range keeper.Missing().Things {
		ids = append(ids, one.ID())
	}
	slices.Sort(ids)
	if !slices.Equal(ids, want) {
		t.Errorf("missing are %v, want %v", ids, want)
	}
}

var (
	database = Thing{Kind: Service, Name: "database.service"}
	web      = Thing{Kind: Port, Name: "node", Port: 3000}
	work     = Thing{Kind: Tmux, Name: "work", Windows: []Window{{Name: "edit", Folder: "/tmp"}}}
)

func TestAfterAStartOnlyWhatIsMissingIsNamed(t *testing.T) {
	t.Parallel()
	c := &computer{t: t, folder: t.TempDir(), start: "monday", now: time.Now(), runs: []Thing{database, web, work}}
	look(t, c.node(), 2)

	c.start, c.runs = "tuesday", nil
	keeper := c.node()
	wantMissing(t, keeper)
	c.runs = []Thing{database}
	look(t, keeper, 1)
	wantMissing(t, keeper, "port:3000", "tmux:work")
	if len(keeper.Changes()) != 1 || !keeper.Missing().Since.Equal(c.now) {
		t.Error("nobody is told, or not since when")
	}

	c.runs = append(c.runs, web)
	look(t, c.node(), 1)
	wantMissing(t, c.node(), "tmux:work")
	if err := keeper.Forget(work.ID()); err != nil {
		t.Fatal(err)
	}
	look(t, c.node(), 1)
	wantMissing(t, c.node())
}

func TestWhatSomebodyClosedBeforeIsNotMissed(t *testing.T) {
	t.Parallel()
	c := &computer{t: t, folder: t.TempDir(), start: "monday", now: time.Now(), runs: []Thing{database, work}}
	keeper := c.node()
	look(t, keeper, 2)
	c.runs = []Thing{database}
	look(t, keeper, 1)
	c.start = "tuesday"
	keeper = c.node()
	look(t, keeper, 1)
	wantMissing(t, keeper)
	if len(keeper.Changes()) != 0 {
		t.Error("somebody is told although nothing is missing")
	}
}

func TestWhatRanForAMomentDoesNotCount(t *testing.T) {
	t.Parallel()
	c := &computer{t: t, folder: t.TempDir(), start: "monday", now: time.Now(), runs: []Thing{web, database, work}}
	look(t, c.node(), 1)
	c.start, c.runs = "tuesday", nil
	keeper := c.node()
	look(t, keeper, 1)
	wantMissing(t, keeper)
}

func TestTwoStartsInARowLoseNothing(t *testing.T) {
	t.Parallel()
	c := &computer{t: t, folder: t.TempDir(), start: "monday", now: time.Now(), runs: []Thing{work}}
	look(t, c.node(), 2)
	c.start, c.runs = "tuesday", nil
	c.node()
	c.start = "wednesday"
	keeper := c.node()
	look(t, keeper, 1)
	wantMissing(t, keeper, "tmux:work")
	c.now = c.now.Add(8 * 24 * time.Hour)
	look(t, keeper, 1)
	wantMissing(t, keeper)
}

func TestAPartThatDoesNotAnswerChangesNothing(t *testing.T) {
	t.Parallel()
	c := &computer{t: t, folder: t.TempDir(), start: "monday", now: time.Now(), runs: []Thing{database, work}}
	keeper := c.node()
	look(t, keeper, 2)
	c.broken = map[Kind]bool{Tmux: true}
	if err := keeper.look(t.Context()); err == nil {
		t.Error("a part that does not answer is not named")
	}
	c.start, c.runs, c.broken = "tuesday", []Thing{database}, nil
	keeper = c.node()
	look(t, keeper, 1)
	wantMissing(t, keeper, "tmux:work")
}

func TestWhatCannotBeReadAfterTheRestartIsNotMissing(t *testing.T) {
	t.Parallel()
	c := &computer{t: t, folder: t.TempDir(), start: "monday", now: time.Now(), runs: []Thing{database, work}}
	look(t, c.node(), 2)
	c.start, c.runs, c.broken = "tuesday", nil, map[Kind]bool{Service: true}
	keeper := c.node()
	if err := keeper.look(t.Context()); err == nil {
		t.Fatal("a part that does not answer is not named")
	}
	wantMissing(t, keeper, "tmux:work")
	c.broken = nil
	look(t, c.node(), 1)
	wantMissing(t, c.node(), "service:database.service", "tmux:work")
	c.runs = []Thing{database}
	look(t, c.node(), 1)
	wantMissing(t, c.node(), "tmux:work")
}

func TestAStartSaysOnlyWhatBecameOfItself(t *testing.T) {
	t.Parallel()
	refused := errors.New("tmux is not installed")
	for _, outcome := range []error{nil, refused} {
		c := &computer{t: t, folder: t.TempDir(), start: "monday", now: time.Now(), runs: []Thing{work}}
		look(t, c.node(), 2)
		c.start, c.runs = "tuesday", nil
		keeper := c.node()
		look(t, keeper, 1)
		c.broken = map[Kind]bool{Service: true}
		keeper.starters = map[Kind]starter{Tmux: func(context.Context, Thing) error {
			if outcome == nil {
				c.runs = []Thing{work}
			}
			return outcome
		}}
		if err := keeper.StartAgain(t.Context(), work.ID()); !errors.Is(err, outcome) {
			t.Errorf("a start gives %v, want %v", err, outcome)
		}
		if outcome == nil {
			wantMissing(t, keeper)
		} else {
			wantMissing(t, keeper, "tmux:work")
		}
	}
}
