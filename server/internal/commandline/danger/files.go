package danger

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const (
	globMarks = "*?["
	noted     = "#!"

	stepsForScript = 200
)

func (r *reader) at(path string) string {
	if !filepath.IsAbs(path) {
		if r.folder == "" {
			return ""
		}
		path = filepath.Join(r.folder, path)
	}
	return path
}

func (r *reader) enter(arguments []field) {
	arguments = slices.DeleteFunc(slices.Clone(arguments), field.isFlag)
	switch {
	case len(arguments) == 0:
		r.folder = r.place.Home
	case arguments[0].isOpen:
		r.folder = ""
	default:
		r.folder = r.at(arguments[0].text)
	}
}

func (r *reader) remove(arguments []field) {
	areNames := false
	for _, argument := range arguments {
		switch {
		case !areNames && argument.text == "--":
			areNames = true
		case !areNames && argument.isFlag():
		case r.isElsewhere(argument, false):
			r.found.add(DeletesElsewhere)
		}
	}
}

func (r *reader) isElsewhere(target field, mayBeRoot bool) bool {
	named := beforeGlob(target.text)
	path := r.at(named)
	if target.isOpen || path == "" {
		return true
	}
	path = filepath.Clean(path)
	if base := named[strings.LastIndex(named, "/")+1:]; base == "" || base == "." || base == ".." {
		path = real(path)
	} else {
		path = filepath.Join(real(filepath.Dir(path)), filepath.Base(path))
	}
	if inside, isInside := below(r.place.Root, path); isInside {
		return inside == "." && !mayBeRoot || oldestInGit.has(strings.ToLower(inside))
	}
	return !slices.ContainsFunc(r.place.Temporary, func(folder string) bool {
		inside, isInside := below(folder, path)
		return isInside && inside != "."
	})
}

func below(folder, path string) (inside string, isInside bool) {
	if folder == "" {
		return "", false
	}
	inside, err := filepath.Rel(folder, path)
	return inside, err == nil && filepath.IsLocal(inside)
}

func beforeGlob(path string) string {
	at := strings.IndexAny(path, globMarks)
	if at < 0 {
		return path
	}
	folder := path[:strings.LastIndex(path[:at], "/")+1]
	if strings.Trim(path[len(folder):], ".*") == "" {
		return folder + "."
	}
	return folder + "matching"
}

func (r *reader) find(arguments []field, given input) {
	var roots []field
	at := slices.IndexFunc(arguments, func(argument field) bool { return !argument.isFlag() })
	for ; at >= 0 && at < len(arguments) && !arguments[at].isFlag() && arguments[at].text != "(" && arguments[at].text != "!"; at++ {
		roots = append(roots, arguments[at])
	}
	if len(roots) == 0 {
		roots = []field{{text: "."}}
	}
	for index, argument := range arguments {
		switch argument.text {
		case "-delete":
			r.removeFound(roots)
		case "-exec", "-execdir", "-ok", "-okdir":
			r.each(arguments[index+1:], roots, given)
		}
	}
}

func (r *reader) removeFound(roots []field) {
	if slices.ContainsFunc(roots, func(root field) bool { return r.isElsewhere(root, true) }) {
		r.found.add(DeletesElsewhere)
	}
}

func (r *reader) each(command, roots []field, given input) {
	if end := slices.IndexFunc(command, func(word field) bool { return word.text == ";" || word.text == "+" }); end >= 0 {
		command = command[:end]
	}
	if len(command) == 0 {
		return
	}
	isPlace := func(word field) bool { return strings.Contains(word.text, "{}") }
	if removers.has(command[0].program()) {
		r.removeFound(roots)
		r.remove(slices.DeleteFunc(slices.Clone(command[1:]), isPlace))
		return
	}
	command = slices.Clone(command)
	for index, word := range command {
		if isPlace(word) {
			command[index] = field{text: strings.ReplaceAll(word.text, "{}", openValue), isOpen: true}
		}
	}
	r.judge(command, given)
}

func (r *reader) eachFound(arguments []field, given input) {
	at := slices.IndexFunc(arguments, func(argument field) bool { return startsForEach.has(argument.text) })
	if at >= 0 {
		r.each(arguments[at+1:], []field{{text: openValue, isOpen: true}}, given)
	}
}

func (r *reader) source(arguments []field) {
	if len(arguments) == 0 {
		return
	}
	if text, isScript := r.scriptAt(arguments[0]); isScript {
		r.text(text)
	}
}

func (r *reader) program(named field) {
	text, isScript := r.scriptAt(named)
	first, _, _ := strings.Cut(text, "\n")
	if !isScript || !strings.HasPrefix(first, noted) {
		return
	}
	for word := range strings.FieldsSeq(strings.TrimPrefix(first, noted)) {
		if shells.has(field{text: word}.program()) {
			r.inside().text(text)
			return
		}
	}
}

func (r *reader) scriptAt(named field) (text string, isScript bool) {
	path := r.at(named.text)
	if named.isOpen || path == "" || !r.found.wait(stepsForScript) {
		return "", false
	}
	content, err := readShort(path)
	if err != nil || bytes.IndexByte(content, 0) >= 0 {
		return "", false
	}
	return string(content), true
}

func readShort(path string) (content []byte, err error) {
	path = real(path)
	found, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !found.Mode().IsRegular() {
		return nil, os.ErrInvalid
	}
	file, err := os.OpenInRoot(filepath.Dir(path), filepath.Base(path))
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	return io.ReadAll(io.LimitReader(file, longestText+1))
}
