package graphics

import (
	"testing"
	"testing/fstest"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const recorded = `NVIDIA GeForce Example 5GB, 7, 1030, 5120
Tesla T4, [N/A], [N/A], [N/A]
`

func files(contents map[string]string) fstest.MapFS {
	system := fstest.MapFS{}
	for name, content := range contents {
		system[name] = &fstest.MapFile{Data: []byte(content + "\n")}
	}
	return system
}

func never(t *testing.T) func() []nodelink.GraphicsVitals {
	return func() []nodelink.GraphicsVitals {
		t.Error("a card that sleeps was asked, which wakes it")
		return nil
	}
}

func TestReadsWhatTheProgramOfNvidiaPrints(t *testing.T) {
	t.Parallel()
	cards := readNvidia([]byte(recorded))
	if len(cards) != 2 {
		t.Fatalf("it reads %+v", cards)
	}
	first, second := cards[0], cards[1]
	if first.Name != "NVIDIA GeForce Example 5GB" || *first.BusyPercent != 7 || *first.Memory != (nodelink.MemoryVitals{UsedBytes: 1030 << 20, TotalBytes: 5 << 30}) {
		t.Errorf("the first card is %+v", first)
	}
	if second.Name != "Tesla T4" || second.BusyPercent != nil || second.Memory != nil {
		t.Errorf("a card that does not say it has %+v", second)
	}
	if cards := readNvidia([]byte("NVIDIA-SMI has failed because it couldn't communicate with the NVIDIA driver.\n")); len(cards) != 0 {
		t.Errorf("a failure counts as %+v", cards)
	}
}

func TestACardOfAMDIsReadFromTheSystem(t *testing.T) {
	t.Parallel()
	cards := cardsBelow(files(map[string]string{
		"class/drm/card1/device/vendor":                    "0x1002",
		"class/drm/card1/device/gpu_busy_percent":          "42",
		"class/drm/card1/device/mem_info_vram_used":        "1073741824",
		"class/drm/card1/device/mem_info_vram_total":       "8589934592",
		"class/drm/card1/device/power/runtime_status":      "active",
		"class/drm/card1-DP-1/device/vendor":               "0x1002",
		"class/drm/card2/device/vendor":                    "0x8086",
		"class/drm/card3/device/uevent":                    "DRIVER=vgem",
		"class/drm/renderD128/device/mem_info_vram_total":  "8589934592",
		"class/drm/renderD128/device/power/runtime_status": "active",
	}), func() []nodelink.GraphicsVitals { return nil })
	if len(cards) != 2 {
		t.Fatalf("it finds %+v", cards)
	}
	if amd := cards[0]; amd.Name != "AMD" || *amd.BusyPercent != 42 || *amd.Memory != (nodelink.MemoryVitals{UsedBytes: 1 << 30, TotalBytes: 8 << 30}) {
		t.Errorf("the card of AMD is %+v", amd)
	}
	if intel := cards[1]; intel.Name != "Intel" || intel.Asleep || intel.BusyPercent != nil || intel.Memory != nil {
		t.Errorf("a card that says nothing is %+v", intel)
	}
}

func TestACardThatSleepsIsNotWoken(t *testing.T) {
	t.Parallel()
	cards := cardsBelow(files(map[string]string{
		"bus/pci/drivers/nvidia/0000:01:00.0/power/runtime_status": "suspended",
		"bus/pci/drivers/nvidia/new_id":                            "",
		"class/drm/card1/device/vendor":                            "0x10de",
		"class/drm/card2/device/vendor":                            "0x1002",
		"class/drm/card2/device/power/runtime_status":              "suspended",
		"class/drm/card2/device/gpu_busy_percent":                  "0",
	}), never(t))
	if len(cards) != 2 {
		t.Fatalf("it finds %+v", cards)
	}
	for _, card := range cards {
		if !card.Asleep || card.BusyPercent != nil || card.Memory != nil {
			t.Errorf("a card that sleeps is %+v", card)
		}
	}
}

func TestAnAwakeCardOfNvidiaIsAsked(t *testing.T) {
	t.Parallel()
	system := files(map[string]string{
		"bus/pci/drivers/nvidia/0000:01:00.0/power/runtime_status": "active",
		"class/drm/card1/device/vendor":                            "0x10de",
	})
	told := cardsBelow(system, func() []nodelink.GraphicsVitals { return readNvidia([]byte(recorded))[:1] })
	if len(told) != 1 || told[0].BusyPercent == nil {
		t.Errorf("it finds %+v", told)
	}
	silent := cardsBelow(system, func() []nodelink.GraphicsVitals { return nil })
	if len(silent) != 1 || silent[0].Name != "NVIDIA" || silent[0].BusyPercent != nil {
		t.Errorf("without its program it finds %+v", silent)
	}
}
