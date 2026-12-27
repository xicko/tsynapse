package agenthooks

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"

	"github.com/tailscale/hujson"
)

const (
	Command = "agent-hook"
	Claude  = "claude"

	settingsMode = 0o600
	folderMode   = 0o700
	unfinished   = ".tsynapse"

	hooksPath  = "/hooks"
	mostAtOnce = 1 << 20

	endPatience = 5
)

var (
	forms = []string{"  ", "    ", "\t"}

	errNotReadable = errors.New("its settings are no JSON object")
)

type handler struct {
	Type    string   `json:"type"`
	Command string   `json:"command"`
	Args    []string `json:"args"`
	Async   bool     `json:"async,omitempty"`
	Timeout int      `json:"timeout,omitempty"`
}

type group struct {
	Matcher string    `json:"matcher,omitempty"`
	Hooks   []handler `json:"hooks"`
}

type Settings struct {
	Path string
}

func OfClaude(home string) Settings {
	folder := os.Getenv("CLAUDE_CONFIG_DIR")
	if folder == "" {
		folder = filepath.Join(home, ".claude")
	}
	return Settings{Path: filepath.Join(folder, "settings.json")}
}

func wantedBy(program string) map[string]group {
	behind := []handler{{Type: "command", Command: program, Args: []string{Command, Claude}, Async: true}}
	return map[string]group{
		eventNews:   {Matcher: newsThatCount, Hooks: behind},
		eventFailed: {Hooks: behind},
		eventPrompt: {Hooks: behind},
		eventEnd:    {Hooks: []handler{{Type: "command", Command: program, Args: []string{Command, Claude}, Timeout: endPatience}}},
	}
}

func (s Settings) AreSet() (bool, error) {
	read, err := s.read()
	if err != nil {
		return false, err
	}
	program := read.calls()
	return program != "" && isThere(program) && read.has(program), nil
}

func (s Settings) AreOn() bool {
	isSet, err := s.AreSet()
	return err == nil && isSet
}

func (s Settings) AreReadable() bool {
	_, err := s.read()
	return err == nil
}

func (f *settingsFile) has(program string) bool {
	for event, wanted := range wantedBy(program) {
		if !slices.ContainsFunc(f.groups[event], func(known group) bool {
			return known.Matcher == wanted.Matcher && slices.EqualFunc(known.Hooks, wanted.Hooks, isSame)
		}) {
			return false
		}
	}
	return true
}

func (f *settingsFile) calls() (program string) {
	for _, groups := range f.groups {
		for _, known := range groups {
			for _, one := range known.Hooks {
				if one.isOurs() {
					return one.Command
				}
			}
		}
	}
	return ""
}

func isThere(program string) bool {
	about, err := os.Stat(program)
	return err == nil && about.Mode().IsRegular()
}

func isSame(one, other handler) bool {
	return one.Type == other.Type && one.Command == other.Command && slices.Equal(one.Args, other.Args) && one.Async == other.Async && one.Timeout == other.Timeout
}

func (h handler) isOurs() bool {
	return slices.Equal(h.Args, []string{Command, Claude})
}

type settingsFile struct {
	value  hujson.Value
	form   string
	groups map[string][]group
	mode   fs.FileMode
	path   string
}

func (s Settings) read() (*settingsFile, error) {
	read := &settingsFile{path: s.Path, mode: settingsMode}
	if led, err := filepath.EvalSymlinks(s.Path); err == nil {
		read.path = led
	}
	content, err := readSmall(read.path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		content = []byte("{}\n")
	case err != nil:
		return nil, fmt.Errorf("read the settings of the agent: %w", err)
	default:
		if about, err := os.Stat(read.path); err == nil {
			read.mode = about.Mode().Perm()
		}
	}
	if read.value, err = hujson.Parse(content); err != nil {
		return nil, fmt.Errorf("%s: %w: %w", s.Path, errNotReadable, err)
	}
	read.form = formOf(content)
	plain := read.value.Clone()
	plain.Standardize()
	var known struct {
		Hooks map[string][]group `json:"hooks"`
	}
	if err := json.Unmarshal(plain.Pack(), &known); err != nil {
		return nil, fmt.Errorf("%s: %w: %w", s.Path, errNotReadable, err)
	}
	read.groups = known.Hooks
	return read, nil
}

func formOf(content []byte) string {
	for _, form := range forms {
		if bytes.Equal(inForm(content, form), content) {
			return form
		}
	}
	return ""
}

func inForm(content []byte, form string) []byte {
	var formed bytes.Buffer
	if form == "" || json.Indent(&formed, content, "", form) != nil {
		return content
	}
	return formed.Bytes()
}

func readSmall(path string) ([]byte, error) {
	about, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if about.Size() > mostAtOnce {
		return nil, errors.New("the file is too large")
	}
	return fs.ReadFile(os.DirFS(filepath.Dir(path)), filepath.Base(path))
}

type change struct {
	Do    string `json:"op"`
	Path  string `json:"path"`
	Value any    `json:"value,omitempty"`
}

func (f *settingsFile) apply(changes []change) error {
	for _, one := range changes {
		patch, err := json.Marshal([]change{one})
		if err != nil {
			return fmt.Errorf("prepare the settings of the agent: %w", err)
		}
		if err := f.value.Patch(patch); err != nil {
			return fmt.Errorf("change the settings of the agent: %w", err)
		}
	}
	return nil
}

func (f *settingsFile) withoutOurs() (changes []change) {
	left := 0
	for event, groups := range f.groups {
		kept := len(groups)
		for place, known := range slices.Backward(groups) {
			ours := 0
			for index, one := range slices.Backward(known.Hooks) {
				if one.isOurs() {
					ours++
					changes = append(changes, change{Do: "remove", Path: at(event, place) + "/hooks/" + strconv.Itoa(index)})
				}
			}
			if ours > 0 && ours == len(known.Hooks) {
				kept--
				changes = append(changes, change{Do: "remove", Path: at(event, place)})
			}
		}
		if kept == 0 && len(groups) > 0 {
			changes = append(changes, change{Do: "remove", Path: hooksPath + "/" + event})
			continue
		}
		left++
	}
	if left == 0 && len(changes) > 0 {
		changes = append(changes, change{Do: "remove", Path: hooksPath})
	}
	return changes
}

func at(event string, place int) string {
	return hooksPath + "/" + event + "/" + strconv.Itoa(place)
}

func (s Settings) Set(program string) error {
	read, err := s.read()
	if err != nil || read.has(program) {
		return err
	}
	if err := s.Remove(); err != nil {
		return err
	}
	if read, err = s.read(); err != nil {
		return err
	}
	var changes []change
	if read.groups == nil {
		changes = append(changes, change{Do: "add", Path: hooksPath, Value: map[string]any{}})
	}
	for _, event := range events {
		if read.groups[event] == nil {
			changes = append(changes, change{Do: "add", Path: hooksPath + "/" + event, Value: []group{}})
		}
		changes = append(changes, change{Do: "add", Path: hooksPath + "/" + event + "/-", Value: wantedBy(program)[event]})
	}
	if err := read.apply(changes); err != nil {
		return err
	}
	return read.write()
}

func (s Settings) Repair(program string) error {
	read, err := s.read()
	if err != nil {
		return err
	}
	if called := read.calls(); called == "" || isThere(called) {
		return nil
	}
	return s.Set(program)
}

func (s Settings) Remove() error {
	read, err := s.read()
	if err != nil {
		return err
	}
	changes := read.withoutOurs()
	if len(changes) == 0 {
		return nil
	}
	if err := read.apply(changes); err != nil {
		return err
	}
	return read.write()
}

func (f *settingsFile) write() error {
	folder := filepath.Dir(f.path)
	if err := os.MkdirAll(folder, folderMode); err != nil {
		return fmt.Errorf("create the folder of the agent: %w", err)
	}
	next := f.path + unfinished
	if err := os.WriteFile(next, inForm(f.value.Pack(), f.form), f.mode); err != nil {
		return fmt.Errorf("write the settings of the agent: %w", err)
	}
	if err := os.Rename(next, f.path); err != nil {
		return errors.Join(fmt.Errorf("put the settings of the agent in place: %w", err), os.Remove(next))
	}
	return nil
}
