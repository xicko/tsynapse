package git

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
)

const (
	usualFormat  = "sha1"
	longerFormat = "sha256"

	keptSettings = `^core\.(autocrlf|eol|filemode|ignorecase|longpaths|precomposeunicode|symlinks|excludesfile)$`
)

var switches = []string{"filemode", "ignorecase", "longpaths", "precomposeunicode", "symlinks"}

type Place struct {
	Folder string
	Top    string

	prefix   string
	objects  string
	index    string
	excludes []string
	format   string
	settings []string
}

func (p Program) Locate(ctx context.Context, folder string) (Place, error) {
	output, err := p.read(ctx, call{folder: folder, arguments: []string{
		"rev-parse", "--show-toplevel", "--show-prefix", "--show-object-format", "--git-path", "objects", "--git-path", "index", "--git-path", "info/exclude",
	}})
	if err != nil {
		return Place{}, unreadable(err)
	}
	lines := strings.Split(strings.TrimRight(string(output), "\r\n"), "\n")
	if len(lines) != 6 {
		return Place{}, ErrUnreadable
	}
	from := func(path string) string {
		path = filepath.FromSlash(strings.TrimRight(path, "\r"))
		if filepath.IsAbs(path) {
			return path
		}
		return filepath.Join(folder, path)
	}
	place := Place{
		Folder: folder, Top: from(lines[0]), prefix: strings.TrimRight(lines[1], "\r"), format: usualFormat,
		objects: from(lines[3]), index: from(lines[4]),
	}
	if strings.TrimSpace(lines[2]) == longerFormat {
		place.format = longerFormat
	}
	if err := p.readSettings(ctx, &place); err != nil {
		return Place{}, err
	}
	place.excludes = append(place.excludes, from(lines[5]))
	return place, nil
}

func unreadable(err error) error {
	var failed *failure
	switch {
	case !errors.As(err, &failed):
		return err
	case failed.says("not a git repository"), failed.says("must be run in a work tree"), failed.says("cannot use bare repository"):
		return ErrNoRepository
	default:
		return errors.Join(ErrUnreadable, err)
	}
}

func (p Program) readSettings(ctx context.Context, place *Place) error {
	output, err := p.read(ctx, call{folder: place.Folder, arguments: []string{"config", "--null", "--get-regexp", keptSettings}})
	var failed *failure
	if errors.As(err, &failed) && failed.code == 1 {
		output, err = nil, nil
	}
	if err != nil {
		return fmt.Errorf("read the settings of a repository: %w", err)
	}
	home, base := p.homes()
	found := map[string]string{}
	if base != "" {
		found["excludesfile"] = filepath.Join(base, "git", "ignore")
	}
	for _, record := range records(output) {
		name, value, hasValue := strings.Cut(record, "\n")
		if !hasValue {
			value = "true"
		}
		found[strings.TrimPrefix(strings.ToLower(name), "core.")] = value
	}
	for _, name := range switches {
		if value, known := asSwitch(found[name]); known {
			place.settings = append(place.settings, name+" = "+value)
		}
	}
	if value, known := asSwitch(found["autocrlf"]); known {
		place.settings = append(place.settings, "autocrlf = "+value)
	} else if strings.EqualFold(found["autocrlf"], "input") {
		place.settings = append(place.settings, "autocrlf = input")
	}
	if ending := strings.ToLower(found["eol"]); ending == "lf" || ending == "crlf" || ending == "native" {
		place.settings = append(place.settings, "eol = "+ending)
	}
	excludes := filepath.FromSlash(found["excludesfile"])
	if rest, isAtHome := strings.CutPrefix(excludes, "~"+string(filepath.Separator)); isAtHome && home != "" {
		excludes = filepath.Join(home, rest)
	}
	if filepath.IsAbs(excludes) {
		place.excludes = append(place.excludes, excludes)
	}
	return nil
}

func asSwitch(value string) (string, bool) {
	switch strings.ToLower(value) {
	case "true", "yes", "on", "1":
		return "true", true
	case "false", "no", "off", "0":
		return "false", true
	default:
		return "", false
	}
}

func (p Program) homes() (home, settings string) {
	found := map[string]string{}
	for _, entry := range p.environment {
		name, value, _ := strings.Cut(entry, "=")
		if filepath.IsAbs(value) {
			found[strings.ToUpper(name)] = value
		}
	}
	home, settings = cmp.Or(found["HOME"], found["USERPROFILE"]), found["XDG_CONFIG_HOME"]
	if settings == "" && home != "" {
		settings = filepath.Join(home, ".config")
	}
	return home, settings
}
