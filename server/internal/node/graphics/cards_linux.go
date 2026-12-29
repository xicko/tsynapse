package graphics

import (
	"context"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"strconv"
	"strings"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/printed"
)

const (
	systemFolder  = "/sys"
	nvidiaDriver  = "bus/pci/drivers/nvidia"
	nvidiaProgram = "nvidia-smi"
	nvidiaInWSL   = "/usr/lib/wsl/lib/nvidia-smi"

	nvidiaVendor = "0x10de"
	asleep       = "suspended"
)

var makers = map[string]string{"0x1002": "AMD", "0x8086": "Intel", nvidiaVendor: "NVIDIA"}

func lookAtCards() func(ctx context.Context) []nodelink.GraphicsVitals {
	return func(ctx context.Context) []nodelink.GraphicsVitals {
		return cardsBelow(os.DirFS(systemFolder), func() []nodelink.GraphicsVitals { return askNvidia(ctx, programOfNvidia()) })
	}
}

func cardsBelow(system fs.FS, askNvidia func() []nodelink.GraphicsVitals) []nodelink.GraphicsVitals {
	nvidia := nvidiaCards(system, askNvidia)
	cards := nvidia
	folders, _ := fs.Glob(system, "class/drm/card*/device")
	for _, folder := range folders {
		vendor := wordIn(system, path.Join(folder, "vendor"))
		if isConnector := strings.Contains(path.Dir(folder), "-"); isConnector || makers[vendor] == "" {
			continue
		}
		if vendor == nvidiaVendor && len(nvidia) > 0 {
			continue
		}
		cards = append(cards, cardIn(system, folder, makers[vendor]))
	}
	return cards
}

func nvidiaCards(system fs.FS, ask func() []nodelink.GraphicsVitals) []nodelink.GraphicsVitals {
	folders, _ := fs.Glob(system, nvidiaDriver+"/*:*:*")
	cards := make([]nodelink.GraphicsVitals, 0, len(folders))
	isAnyAsleep := false
	for _, folder := range folders {
		sleeps := sleepsIn(system, folder)
		isAnyAsleep = isAnyAsleep || sleeps
		cards = append(cards, nodelink.GraphicsVitals{Name: makers[nvidiaVendor], Asleep: sleeps})
	}
	if isAnyAsleep {
		return cards
	}
	if told := ask(); len(told) > 0 {
		return told
	}
	return cards
}

func cardIn(system fs.FS, folder, maker string) nodelink.GraphicsVitals {
	card := nodelink.GraphicsVitals{Name: maker, Asleep: sleepsIn(system, folder)}
	if card.Asleep {
		return card
	}
	if busy, err := strconv.ParseFloat(wordIn(system, path.Join(folder, "gpu_busy_percent")), 64); err == nil {
		card.BusyPercent = &busy
	}
	total, totalProblem := strconv.ParseInt(wordIn(system, path.Join(folder, "mem_info_vram_total")), 10, 64)
	used, usedProblem := strconv.ParseInt(wordIn(system, path.Join(folder, "mem_info_vram_used")), 10, 64)
	if totalProblem == nil && usedProblem == nil && total > 0 {
		card.Memory = &nodelink.MemoryVitals{UsedBytes: used, TotalBytes: total}
	}
	return card
}

func sleepsIn(system fs.FS, folder string) bool {
	return wordIn(system, path.Join(folder, "power", "runtime_status")) == asleep
}

func wordIn(system fs.FS, name string) string {
	content, err := fs.ReadFile(system, name)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(content))
}

func programOfNvidia() string {
	if program, err := exec.LookPath(nvidiaProgram); err == nil {
		return program
	}
	return nvidiaInWSL
}

func askNvidia(ctx context.Context, program string) []nodelink.GraphicsVitals {
	command := exec.CommandContext(ctx, program)
	command.Args = append(command.Args, "--query-gpu=name,utilization.gpu,memory.used,memory.total", "--format=csv,noheader,nounits")
	told, err := printed.Answer(command)
	if err != nil {
		return nil
	}
	return readNvidia(told)
}
