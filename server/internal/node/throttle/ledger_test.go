package throttle

import (
	"math"
	"testing"
	"time"
)

func TestTheLimitIsDividedByWhatIsNeeded(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct{ needs, want []float64 }{
		"both want everything": {needs: []float64{8, 8}, want: []float64{4, 4}},
		"one rests":            {needs: []float64{8, 0}, want: []float64{8, 0}},
		"one needs little":     {needs: []float64{1, 8, 8}, want: []float64{1, 3.5, 3.5}},
		"nobody":               {needs: nil, want: []float64{}},
	} {
		got := divide(8, test.needs)
		for index := range test.want {
			if len(got) != len(test.want) || math.Abs(got[index]-test.want[index]) > 0.001 {
				t.Errorf("%s: %v, want %v", name, got, test.want)
				break
			}
		}
	}
}

func simulate(capacity float64, wishes map[string]func(turn int) float64, count int) map[string]float64 {
	const processors = 8
	var books ledger
	spent := map[string]float64{}
	for turn := range count {
		eager := map[string]float64{}
		sum := 0.0
		for project, wish := range wishes {
			if !books.mustWait(project) {
				eager[project] = wish(turn)
			}
			sum += eager[project]
		}
		used := map[string]time.Duration{}
		for project := range wishes {
			got := eager[project] * min(1, processors/max(sum, 1)) * 0.1
			spent[project] += got
			used[project] = inSeconds(got)
		}
		books.settle(capacity, 100*time.Millisecond, used)
	}
	for project := range spent {
		spent[project] /= float64(count) * 0.1
	}
	return spent
}

func always(wish float64) func(int) float64 { return func(int) float64 { return wish } }

func TestProjectsShareALimit(t *testing.T) {
	t.Parallel()
	near := func(got, want float64) bool { return math.Abs(got-want) < 0.25 }
	if got := simulate(4, map[string]func(int) float64{"shop": always(8), "engine": always(8)}, 600); !near(got["shop"], 2) || !near(got["engine"], 2) {
		t.Errorf("two busy projects got %v", got)
	}
	if got := simulate(4, map[string]func(int) float64{"shop": always(8), "engine": always(0)}, 600); !near(got["shop"], 4) {
		t.Errorf("a project beside a resting one got %v", got)
	}
	if got := simulate(2, map[string]func(int) float64{"shop": always(8), "engine": always(0.5)}, 600); !near(got["shop"], 1.5) || !near(got["engine"], 0.5) {
		t.Errorf("a project beside a quiet one got %v", got)
	}
	if got := simulate(0.4, map[string]func(int) float64{"shop": always(8)}, 1200); math.Abs(got["shop"]-0.4) > 0.05 {
		t.Errorf("under a small limit a project got %v", got)
	}
	changing := func(turn int) float64 { return float64(turn/100%2) * 8 }
	if got := simulate(4, map[string]func(int) float64{"shop": always(8), "engine": changing}, 1000); !near(got["shop"], 3) || !near(got["engine"], 1) {
		t.Errorf("a project beside one that comes and goes got %v", got)
	}
}
