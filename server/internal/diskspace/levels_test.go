package diskspace

import "testing"

func TestWhenADiskIsLow(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		total, free  int64
		level, keeps int32
	}{
		"a large disk with room":     {1000, 25, 0, 0},
		"a large disk near the end":  {1000, 23, 0, 1},
		"a large disk that is low":   {1000, 19, 1, 1},
		"a small server with room":   {40, 7, 0, 0},
		"a small server that is low": {40, 4, 1, 1},
		"almost nothing left":        {40, 1, 2, 2},
		"a little was deleted":       {40, 2, 1, 2},
		"a tiny disk":                {8, 3, 0, 0},
	} {
		level, keeps := Space{Total: test.total * gibibyte, Free: test.free * gibibyte}.Levels()
		if level != test.level || keeps != test.keeps {
			t.Errorf("%s gives level %d and keeps %d, want %d and %d", name, level, keeps, test.level, test.keeps)
		}
	}
}
