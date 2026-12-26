package packages

import (
	"bufio"
	"compress/gzip"
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	statusFormat  = "${db:Status-Status}\t${Priority}\t${Package}\n"
	isInstalled   = "installed"
	firstStatus   = "/var/log/installer/initial-status.gz"
	largestStatus = 64 << 20
)

var (
	addedPriorities = []string{"optional", "extra"}

	errAPT = errors.New("apt did not say what is installed")
)

type debian struct {
	ask         func(ctx context.Context, program string, arguments ...string) (string, error)
	firstStatus string
}

func apt() source {
	return source{manager: nodelink.ManagerAPT, read: debian{ask: ask, firstStatus: firstStatus}.read}
}

func (d debian) read(ctx context.Context) ([]nodelink.Package, error) {
	chosen, err := d.ask(ctx, "apt-mark", "showmanual")
	if errors.Is(err, exec.ErrNotFound) {
		return nil, errAbsent
	}
	known, asking := d.ask(ctx, "dpkg-query", "--show", "--showformat="+statusFormat)
	if errors.Join(err, asking) != nil {
		return nil, errAPT
	}
	added := map[string]bool{}
	for line := range strings.Lines(known) {
		fields := strings.Split(strings.TrimSpace(line), "\t")
		if len(fields) == 3 && fields[0] == isInstalled && slices.Contains(addedPriorities, fields[1]) {
			added[fields[2]] = true
		}
	}
	cameWithSystem := packagesOfSystem(d.firstStatus)
	found := []nodelink.Package{}
	for line := range strings.Lines(chosen) {
		name, _, _ := strings.Cut(strings.TrimSpace(line), ":")
		if added[name] && !cameWithSystem[name] {
			found = append(found, nodelink.Package{Name: name})
		}
	}
	return found, nil
}

func packagesOfSystem(path string) map[string]bool {
	first := map[string]bool{}
	file, err := os.OpenInRoot(filepath.Dir(path), filepath.Base(path))
	if err != nil {
		return first
	}
	defer func() { _ = file.Close() }()
	unpacked, err := gzip.NewReader(file)
	if err != nil {
		return first
	}
	lines := bufio.NewScanner(io.LimitReader(unpacked, largestStatus))
	for lines.Scan() {
		if name, isName := strings.CutPrefix(lines.Text(), "Package: "); isName {
			first[name] = true
		}
	}
	return first
}
