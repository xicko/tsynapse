package graphics

import (
	"testing"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestReadsTheCountersOfWindows(t *testing.T) {
	t.Parallel()
	cards := cardsOf(
		[]adapter{
			{place: placeOf(0), name: "Left from an earlier start", vendor: 0x10de, memory: 1 << 30},
			{place: placeOf(65626), name: "Microsoft Basic Render Driver", vendor: microsoftVendor},
			{place: placeOf(4096), name: "NVIDIA GeForce Example 5GB", vendor: 0x10de, memory: 5000000000},
			{place: placeOf(1<<32 | 0x1a2b), name: "Intel(R) UHD Graphics", vendor: 0x8086},
		},
		[]engineLoad{
			{"pid_124_luid_0x00000000_0x00001000_phys_0_eng_0_engtype_3D", 20},
			{"pid_980_luid_0x00000000_0x00001000_phys_0_eng_0_engtype_3D", 15},
			{"pid_980_luid_0x00000000_0x00001000_phys_0_eng_10_engtype_Compute_1", 30},
			{"pid_980_luid_0x00000001_0x00001A2B_phys_0_eng_0_engtype_3D", 70},
			{"pid_981_luid_0x00000001_0x00001A2B_phys_0_eng_0_engtype_3D", 70},
			{"a name of a later Windows", 99},
		},
		[]memoryInUse{
			{"luid_0x00000000_0x0001005A_phys_0", 0},
			{"luid_0x00000000_0x00001000_phys_0", 36000000},
			{"luid_0x00000001_0x00001A2B_phys_0", 4096},
		},
	)
	if len(cards) != 2 {
		t.Fatalf("it finds %+v", cards)
	}
	if nvidia := cards[0]; nvidia.Name != "NVIDIA GeForce Example 5GB" || *nvidia.BusyPercent != 35 || *nvidia.Memory != (nodelink.MemoryVitals{UsedBytes: 36000000, TotalBytes: 5000000000}) {
		t.Errorf("the first card is %+v", nvidia)
	}
	if intel := cards[1]; *intel.BusyPercent != wholePercent || intel.Memory != nil {
		t.Errorf("a card without its own memory is %+v", intel)
	}
}

func TestACardThatWindowsDoesNotCountIsNotZero(t *testing.T) {
	t.Parallel()
	cards := cardsOf([]adapter{{place: placeOf(7), name: "Example"}}, nil, []memoryInUse{{"luid_0x00000000_0x00000007_phys_0", 0}})
	if len(cards) != 1 || cards[0].BusyPercent != nil || cards[0].Memory != nil {
		t.Errorf("it is %+v", cards)
	}
}
