package hub

import (
	"context"
	"errors"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

func TestTheHubStartsAgainWhenItsComputerChangesOnTheTailnet(t *testing.T) {
	silent := errors.New("no such file")
	for name, test := range map[string]struct {
		change func(ctx context.Context, after time.Duration) ([]string, error)
		ends   time.Duration
		reason string
	}{
		"nothing changes": {func(context.Context, time.Duration) ([]string, error) { return []string{"hub", "100.64.0.1"}, nil }, 0, ""},
		"another address": {func(_ context.Context, after time.Duration) ([]string, error) {
			if after > 5*time.Minute {
				return []string{"hub", "100.64.0.2"}, nil
			}
			return []string{"hub", "100.64.0.1"}, nil
		}, 5*time.Minute + namesInterval, "is now [hub 100.64.0.2]"},
		"tailscale starts again": {func(_ context.Context, after time.Duration) ([]string, error) {
			if after > 5*time.Minute && after <= 5*time.Minute+namesPatience {
				return nil, silent
			}
			return []string{"hub", "100.64.0.1"}, nil
		}, 0, ""},
		"tailscale does not come back": {func(_ context.Context, after time.Duration) ([]string, error) {
			if after > 5*time.Minute {
				return nil, silent
			}
			return []string{"hub", "100.64.0.1"}, nil
		}, 5*time.Minute + namesPatience + namesInterval, "no such file"},
		"tailscale accepts questions and never answers": {func(ctx context.Context, after time.Duration) ([]string, error) {
			if after > 5*time.Minute {
				<-ctx.Done()
				return nil, ctx.Err()
			}
			return []string{"hub", "100.64.0.1"}, nil
		}, 5*time.Minute + namesPatience + namesInterval, "deadline exceeded"},
	} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctx, cancel := context.WithTimeout(t.Context(), time.Hour)
				defer cancel()
				started := time.Now()
				ask := func(ctx context.Context) ([]string, error) { return test.change(ctx, time.Since(started)) }
				err := watchNames(ctx, []string{"hub", "100.64.0.1"}, ask, namesInterval, namesPatience)
				if test.reason == "" {
					if err != nil || time.Since(started) != time.Hour {
						t.Fatalf("ended after %s with %v", time.Since(started), err)
					}
					return
				}
				if err == nil || !strings.Contains(err.Error(), test.reason) || time.Since(started) != test.ends {
					t.Fatalf("ended after %s with %v, want %q after %s", time.Since(started), err, test.reason, test.ends)
				}
			})
		})
	}
}
