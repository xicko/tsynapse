package processes

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"strconv"
	"strings"
)

const (
	accountField  = 7
	serviceEnding = ".service"
	ofAnAccount   = "user@"
)

type Holders struct {
	seen map[string]Holder
}

func (h *Holders) Below(ctx context.Context, limit uint16) ([]Holder, error) {
	open, err := portsBelow(limit)
	if err != nil {
		return nil, err
	}
	found := map[string]Holder{}
	isNew := false
	for socket := range open {
		holder, isKnown := h.seen[socket]
		found[socket] = holder
		isNew = isNew || !isKnown
	}
	if isNew {
		if err := findPrograms(ctx, open, found); err != nil {
			return nil, err
		}
	}
	h.seen = found
	var held []Holder
	for _, holder := range found {
		if holder.Program != "" {
			held = append(held, holder)
		}
	}
	return inOrder(held), nil
}

func portsBelow(limit uint16) (map[string]uint16, error) {
	own := strconv.Itoa(os.Geteuid())
	open := map[string]uint16{}
	for _, table := range []string{"net/tcp", "net/tcp6"} {
		content, err := fs.ReadFile(os.DirFS("/proc"), table)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("list the open ports: %w", err)
		}
		for line := range strings.Lines(string(content)) {
			place, socket, isListening := listenerIn(line)
			if isListening && place.Port() < limit && strings.Fields(line)[accountField] == own {
				open[socket] = place.Port()
			}
		}
	}
	return open, nil
}

func findPrograms(ctx context.Context, open map[string]uint16, found map[string]Holder) error {
	running, err := listRunning()
	if err != nil {
		return err
	}
	for id, process := range running {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if !isForeign(running, id) || markOf(id) != "" {
			continue
		}
		for socket := range socketsOf([]Member{{ID: id}}) {
			if port, isOpen := open[socket]; isOpen && !isInService(id) {
				found[socket] = Holder{Port: port, Program: process.name}
			}
		}
	}
	return nil
}

func markOf(id int) string {
	variables, err := os.ReadFile(fmt.Sprintf("/proc/%d/environ", id))
	if err != nil {
		return ""
	}
	return markIn(variables)
}

func isInService(id int) bool {
	groups, err := os.ReadFile(fmt.Sprintf("/proc/%d/cgroup", id))
	return err == nil && isServiceGroup(string(groups))
}

func isServiceGroup(groups string) bool {
	for group := range strings.Lines(groups) {
		unit := path.Base(strings.TrimSpace(group))
		if strings.HasSuffix(unit, serviceEnding) && !strings.HasPrefix(unit, ofAnAccount) {
			return true
		}
	}
	return false
}
