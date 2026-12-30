package onlookers

import (
	"cmp"
	"context"
	"log/slog"
	"net/netip"
	"slices"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/poke"
)

const (
	lookEvery   = 15 * time.Second
	lookTimeout = 10 * time.Second

	rememberedFor = 3 * time.Minute
)

type source interface {
	look(ctx context.Context, running programs) ([]nodelink.ScreenView, error)
}

type watched interface {
	source
	follow(ctx context.Context, soon func())
}

type Keeper struct {
	list   func(ctx context.Context) ([]program, error)
	screen source
	phones source
	logger *slog.Logger
	news   chan struct{}
	soon   chan struct{}

	mutex    sync.Mutex
	now      nodelink.ScreenViews
	seen     []nodelink.ScreenView
	missedAt time.Time
}

func New(logger *slog.Logger) *Keeper {
	return keeping(listPrograms, thisScreen(logger), newPhones(), logger)
}

func keeping(list func(ctx context.Context) ([]program, error), screen, phones source, logger *slog.Logger) *Keeper {
	return &Keeper{list: list, screen: screen, phones: phones, logger: logger, news: make(chan struct{}, 1), soon: make(chan struct{}, 1)}
}

func (k *Keeper) News() <-chan struct{} { return k.news }

func (k *Keeper) Now() nodelink.ScreenViews {
	k.mutex.Lock()
	defer k.mutex.Unlock()
	return nodelink.ScreenViews{Views: slices.Clone(k.now.Views), Sees: k.now.Sees}
}

func (k *Keeper) Run(ctx context.Context) {
	var following sync.WaitGroup
	defer following.Wait()
	if screen, follows := k.screen.(watched); follows {
		following.Go(func() { screen.follow(ctx, func() { poke.Send(k.soon) }) })
	}
	var screenProblem, phonesProblem string
	var lookedAt time.Time
	for ctx.Err() == nil {
		began := time.Now()
		running := sync.OnceValues(func() ([]program, error) { return k.list(ctx) })
		seen, err := k.lookAt(ctx, k.screen, running)
		phones, phonesErr := k.lookAt(ctx, k.phones, running)
		if ctx.Err() != nil {
			return
		}
		screenProblem = k.note("who looks at this screen is not seen here", screenProblem, err)
		phonesProblem = k.note("whose phone is shown here is not seen", phonesProblem, phonesErr)
		k.keep(nodelink.ScreenViews{Views: append(seen, phones...), Sees: err == nil}, err == nil && phonesErr == nil, lookedAt, began)
		lookedAt = began
		k.rest(ctx)
	}
}

func (k *Keeper) lookAt(ctx context.Context, at source, running programs) ([]nodelink.ScreenView, error) {
	ctx, cancel := context.WithTimeout(ctx, lookTimeout)
	defer cancel()
	return at.look(ctx, running)
}

func (k *Keeper) rest(ctx context.Context) {
	select {
	case <-ctx.Done():
	case <-k.soon:
	case <-time.After(lookEvery):
	}
}

func (k *Keeper) note(what, before string, err error) string {
	if err == nil {
		return ""
	}
	if err.Error() != before {
		k.logger.Info(what, "error", err)
	}
	return err.Error()
}

func (k *Keeper) keep(seen nodelink.ScreenViews, isWhole bool, lookedAt, now time.Time) {
	k.mutex.Lock()
	defer k.mutex.Unlock()
	seen.Views = once(seen.Views)
	for index := range seen.Views {
		view := &seen.Views[index]
		before := slices.IndexFunc(k.seen, view.IsSameAs)
		switch {
		case before >= 0:
			view.Since, view.BeganBefore = k.seen[before].Since, k.seen[before].BeganBefore
		case view.Since.Before(lookedAt) || view.Since.IsZero():
			view.Since, view.BeganBefore = now, lookedAt.IsZero()
		}
		view.Since = view.Since.UTC().Truncate(time.Second)
	}
	k.remember(seen.Views, isWhole, now)
	if seen.Equal(k.now) {
		return
	}
	k.now = seen
	poke.Send(k.news)
}

func (k *Keeper) remember(views []nodelink.ScreenView, isWhole bool, now time.Time) {
	switch {
	case isWhole:
		k.missedAt = time.Time{}
	case k.missedAt.IsZero():
		k.missedAt = now
	}
	remembered := slices.Clone(views)
	if !isWhole && now.Sub(k.missedAt) < rememberedFor {
		remembered = once(append(remembered, k.seen...))
	}
	k.seen = remembered
}

func once(views []nodelink.ScreenView) []nodelink.ScreenView {
	var found []nodelink.ScreenView
	for _, view := range views {
		if !slices.ContainsFunc(found, view.IsSameAs) && len(found) < nodelink.MostScreenViews {
			found = append(found, view)
		}
	}
	slices.SortFunc(found, func(one, other nodelink.ScreenView) int {
		return cmp.Or(cmp.Compare(one.Way, other.Way), one.From.Compare(other.From), slices.CompareFunc(one.Phone, other.Phone, func(a, b netip.Addr) int { return a.Compare(b) }))
	})
	return found
}
