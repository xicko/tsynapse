package git

import (
	"context"
	"path/filepath"
	"strings"
)

type Checkout struct {
	Path   string
	Branch string
	Commit string
	Main   bool
	Locked bool
	Gone   bool
}

func (p Program) Checkouts(ctx context.Context, folder string) ([]Checkout, error) {
	output, err := p.read(ctx, call{folder: folder, arguments: []string{"worktree", "list", "--porcelain"}})
	if err != nil {
		return nil, unreadable(err)
	}
	checkouts := parseCheckouts(string(output))
	for index := range checkouts {
		checkout := &checkouts[index]
		if real, err := filepath.EvalSymlinks(checkout.Path); err == nil {
			checkout.Path = real
		} else {
			checkout.Gone = true
		}
	}
	return checkouts, nil
}

func parseCheckouts(output string) []Checkout {
	var checkouts []Checkout
	for index, record := range strings.Split(strings.ReplaceAll(strings.TrimSpace(output), "\r\n", "\n"), "\n\n") {
		checkout, isBare := Checkout{Main: index == 0}, false
		for line := range strings.SplitSeq(record, "\n") {
			name, value, _ := strings.Cut(line, " ")
			switch name {
			case "worktree":
				checkout.Path = filepath.FromSlash(value)
			case "HEAD":
				if strings.Trim(value, "0") != "" {
					checkout.Commit = value
				}
			case "branch":
				checkout.Branch = strings.TrimPrefix(value, localBranches)
			case "locked":
				checkout.Locked = true
			case "bare":
				isBare = true
			}
		}
		if checkout.Path != "" && !isBare {
			checkouts = append(checkouts, checkout)
		}
	}
	return checkouts
}
