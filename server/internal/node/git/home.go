package git

import (
	"context"
	"net/url"
	"path/filepath"
	"slices"
	"strings"
)

const (
	usualRemote  = "origin"
	gitFolder    = ".git"
	addressLimit = 300
)

var remoteSchemes = []string{"ssh", "git", "https", "http", "git+ssh", "ssh+git"}

type Home struct {
	Top     string
	Main    string
	Remote  string
	IsApart bool
}

func (p Program) Home(ctx context.Context, folder string) (Home, error) {
	home, err := p.placeOf(ctx, folder)
	if err != nil {
		return Home{}, err
	}
	home.Remote, err = p.remoteOf(ctx, folder)
	return home, err
}

func (p Program) IsApart(ctx context.Context, folder string) (bool, error) {
	home, err := p.placeOf(ctx, folder)
	return home.IsApart, err
}

func (p Program) placeOf(ctx context.Context, folder string) (Home, error) {
	output, err := p.read(ctx, call{folder: folder, arguments: []string{"rev-parse", "--show-toplevel", "--git-dir", "--git-common-dir"}})
	if err != nil {
		return Home{}, unreadable(err)
	}
	lines := strings.Split(strings.TrimRight(string(output), "\r\n"), "\n")
	if len(lines) != 3 {
		return Home{}, ErrUnreadable
	}
	for index, line := range lines {
		path := filepath.FromSlash(strings.TrimRight(line, "\r"))
		if !filepath.IsAbs(path) {
			path = filepath.Join(folder, path)
		}
		lines[index] = path
	}
	home := Home{Top: lines[0], Main: mainFolder(lines[0], lines[1], lines[2]), IsApart: lines[1] != lines[2]}
	home.Remote, err = p.remoteOf(ctx, folder)
	return home, err
}

func mainFolder(top, own, common string) string {
	switch {
	case own == common:
		return top
	case filepath.Base(common) == gitFolder:
		return filepath.Dir(common)
	default:
		return common
	}
}

func (p Program) remoteOf(ctx context.Context, folder string) (string, error) {
	names, err := p.remotes(ctx, folder)
	if err != nil || len(names) == 0 {
		return "", err
	}
	return p.addressAt(ctx, folder, chosenRemote(names, usualRemote))
}

func (p Program) remotes(ctx context.Context, folder string) ([]string, error) {
	output, err := p.read(ctx, call{folder: folder, arguments: []string{"remote"}})
	if err != nil {
		return nil, unreadable(err)
	}
	return strings.Fields(string(output)), nil
}

func chosenRemote(names []string, wanted string) string {
	for _, name := range []string{wanted, usualRemote} {
		if slices.Contains(names, name) {
			return name
		}
	}
	return names[0]
}

func (p Program) addressAt(ctx context.Context, folder, name string) (string, error) {
	output, err := p.read(ctx, call{folder: folder, arguments: []string{"remote", "get-url", "--", name}})
	if err != nil {
		return "", unreadable(err)
	}
	remote, _, _ := strings.Cut(string(output), "\n")
	return addressOf(remote), nil
}

func addressOf(remote string) string {
	remote = strings.TrimSpace(remote)
	host, path, isShort := strings.Cut(remote, ":")
	if isShort && len(host) > 1 && !strings.Contains(host, "/") && !strings.HasPrefix(path, "//") && !strings.HasPrefix(path, ":") {
		remote = "ssh://" + host + "/" + strings.TrimPrefix(path, "/")
	}
	parsed, err := url.Parse(remote)
	if err != nil || !slices.Contains(remoteSchemes, strings.ToLower(parsed.Scheme)) {
		return ""
	}
	path = strings.Trim(strings.TrimSuffix(strings.TrimRight(parsed.Path, "/"), ".git"), "/")
	address := strings.ToLower(parsed.Hostname()) + "/" + path
	if parsed.Hostname() == "" || path == "" || len(address) > addressLimit || strings.ContainsFunc(address, isStrange) {
		return ""
	}
	return address
}

func isStrange(letter rune) bool {
	return letter <= ' ' || letter == '\u007f' || letter == '\\'
}
