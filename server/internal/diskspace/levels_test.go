package diskspace

import (
	"testing"
	"time"
)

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
		level, keeps := Outlook{Space: Space{Total: test.total * gibibyte, Free: test.free * gibibyte}}.Levels()
		if level != test.level || keeps != test.keeps {
			t.Errorf("%s gives level %d and keeps %d, want %d and %d", name, level, keeps, test.level, test.keeps)
		}
	}
}

func TestHowSoonADiskIsFullCountsToo(t *testing.T) {
	t.Parallel()
	for fullIn, want := range map[time.Duration][2]int32{
		0: {0, 0}, 40 * time.Hour: {0, 0}, 30 * time.Hour: {0, Low}, 20 * time.Hour: {Low, Low}, 3 * time.Hour: {Low, AlmostOut}, time.Hour: {AlmostOut, AlmostOut},
	} {
		roomy := Outlook{Space: Space{Total: 1000 * gibibyte, Free: 300 * gibibyte}, FullIn: fullIn}
		if level, keeps := roomy.Levels(); level != want[0] || keeps != want[1] {
			t.Errorf("full in %s gives level %d and keeps %d, want %d", fullIn, level, keeps, want)
		}
	}
	nearlyEmpty := Outlook{Space: Space{Total: 1000 * gibibyte, Free: gibibyte}, FullIn: 20 * time.Hour}
	if level, keeps := nearlyEmpty.Levels(); level != AlmostOut || keeps != AlmostOut || nearlyEmpty.FillsUp() {
		t.Errorf("a disk with almost nothing left gives %d and %d", level, keeps)
	}
}

func TestTheWordsForADiskThatFillsUp(t *testing.T) {
	t.Parallel()
	outlook := Outlook{Space: Space{Free: 54 * gigabyte, Total: 932 * gigabyte}, FullIn: 9 * time.Hour}
	if pace := outlook.Pace().String(); pace != "It loses about 6 GB an hour, and 54 GB are left." || !outlook.FillsUp() {
		t.Errorf("the pace is %q", pace)
	}
	for fullIn, want := range map[time.Duration]string{20 * time.Minute: "in less than an hour", 70 * time.Minute: "in about an hour", 9 * time.Hour: "in about 9 hours", 16 * time.Hour: "in about 15 hours"} {
		if soon := (Outlook{FullIn: fullIn}).Soon().String(); soon != want {
			t.Errorf("%s is %q, want %q", fullIn, soon, want)
		}
	}
}
