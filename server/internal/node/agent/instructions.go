package agent

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	newInstructionsMode = 0o644
	byteOrderMark       = "\uFEFF"
	windowsLine         = "\r\n"
)

var (
	errBadInstructions       = nodelink.Errorf(nodelink.CodeInvalid, "the instructions for agents are not valid")
	errInstructionsLarge     = nodelink.Errorf(nodelink.CodeUnfit, "instructions for agents may have at most %d KB", nodelink.InstructionsLimit>>10)
	errInstructionsElsewhere = nodelink.Errorf(nodelink.CodeForbidden, "this file leads out of the folders where agents may work")
	errInstructionsGone      = nodelink.Errorf(nodelink.CodeNotFound, "this file is no longer on the computer")
	errInstructionsUnfit     = nodelink.Errorf(nodelink.CodeUnfit, "this file cannot be read as text")
	errInstructionsReadOnly  = nodelink.Errorf(nodelink.CodeForbidden, "this file cannot be written on the computer")

	instructionFiles = &showable{
		endings: []string{".md"}, atMost: nodelink.InstructionsLimit, check: checkInstructions,
		other: errInstructionsUnfit, elsewhere: errInstructionsElsewhere, gone: errInstructionsGone, large: errInstructionsLarge,
	}
	instructionNames = []string{nodelink.InstructionsForClaude, nodelink.InstructionsForAll}
	readerOf         = map[string]string{nodelink.InstructionsForClaude: claudeName, nodelink.InstructionsForAll: codexName}
)

type instructionPlace struct {
	name       string
	path       string
	within     []string
	isPersonal bool
}

func checkInstructions(content []byte) error {
	if !utf8.Valid(content) || bytes.ContainsRune(content, 0) {
		return errInstructionsUnfit
	}
	return nil
}

func (e *Executor) instructions(_ context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var wanted nodelink.AgentInstructionsWanted
	if err := json.Unmarshal(body, &wanted); err != nil {
		return nil, errBadInstructions
	}
	var places []instructionPlace
	if wanted.Directory != "" {
		for _, name := range instructionNames {
			place, err := e.instructionsIn(wanted.Directory, name)
			if err != nil {
				return nil, err
			}
			places = append(places, place)
		}
	}
	for _, name := range instructionNames {
		if place, err := e.personalInstructions(name); err == nil {
			places = append(places, place)
		}
	}
	answer := nodelink.AgentInstructions{Files: []nodelink.AgentInstructionFile{}}
	for _, place := range places {
		answer.Files = append(answer.Files, e.tellInstructions(place))
	}
	return answer, nil
}

func (e *Executor) instructionsAt(directory, name string) (instructionPlace, error) {
	if directory == "" {
		return e.personalInstructions(name)
	}
	return e.instructionsIn(directory, name)
}

func (e *Executor) instructionsIn(directory, name string) (instructionPlace, error) {
	folder, err := e.openDirectory(directory)
	if err != nil {
		return instructionPlace{}, err
	}
	return instructionPlace{name: name, path: filepath.Join(folder, name), within: append([]string{folder}, e.allowed()...)}, nil
}

func (e *Executor) personalInstructions(name string) (instructionPlace, error) {
	home, err := e.homeOf(readerOf[name])
	if err != nil {
		return instructionPlace{}, err
	}
	folder, err := filepath.EvalSymlinks(home)
	if err != nil {
		return instructionPlace{}, errInstructionsGone
	}
	place := instructionPlace{name: name, path: filepath.Join(folder, name), within: []string{folder}, isPersonal: true}
	if user, err := os.UserHomeDir(); err == nil {
		if resolved, err := filepath.EvalSymlinks(user); err == nil {
			place.within = append(place.within, resolved)
		}
	}
	return place, nil
}

func (e *Executor) tellInstructions(place instructionPlace) nodelink.AgentInstructionFile {
	told := nodelink.AgentInstructionFile{Name: place.name, Personal: place.isPersonal, Path: place.path}
	content, err := place.read()
	switch {
	case err == nil:
		told.Path, told.Text, told.Version = whereItIs(place.path), inApp(content), sumOf(content)
	case errors.Is(err, errInstructionsGone):
	case errors.Is(err, errInstructionsElsewhere):
		told.Obstacle = nodelink.InstructionsElsewhere
	case errors.Is(err, errInstructionsLarge):
		told.Obstacle = nodelink.InstructionsLarge
	default:
		if !errors.Is(err, errInstructionsUnfit) {
			e.logger.Warn("a file with instructions for agents cannot be read", "error", withoutPath(err))
		}
		told.Obstacle = nodelink.InstructionsUnreadable
	}
	return told
}

func (p instructionPlace) read() ([]byte, error) {
	content, err := instructionFiles.readFrom(p.within, p.path)
	if errors.Is(err, errInstructionsGone) {
		if _, err := os.Lstat(p.path); err == nil {
			return nil, errInstructionsUnfit
		}
	}
	return content, err
}

func (e *Executor) saveInstructions(_ context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var change nodelink.AgentInstructionsChange
	if err := json.Unmarshal(body, &change); err != nil || !slices.Contains(instructionNames, change.Name) || checkInstructions([]byte(change.Text)) != nil {
		return nil, errBadInstructions
	}
	place, err := e.instructionsAt(change.Directory, change.Name)
	if err != nil {
		return nil, err
	}
	e.instructionsWritten.Lock()
	defer e.instructionsWritten.Unlock()
	isSaved, err := place.save(change)
	if errors.Is(err, fs.ErrPermission) {
		return nil, errInstructionsReadOnly
	}
	if err != nil {
		return nil, err
	}
	return nodelink.AgentInstructionsSaved{Saved: isSaved}, nil
}

func (p instructionPlace) save(change nodelink.AgentInstructionsChange) (isSaved bool, err error) {
	before, err := p.read()
	isNew := errors.Is(err, errInstructionsGone)
	if err != nil && !isNew {
		return false, err
	}
	if isNew != (change.Version == "") || !isNew && sumOf(before) != change.Version {
		return false, nil
	}
	content := onDisk(change.Text, before)
	if len(content) > nodelink.InstructionsLimit {
		return false, errInstructionsLarge
	}
	path := whereItIs(p.path)
	folder, err := os.OpenRoot(filepath.Dir(path))
	if err != nil {
		return false, fmt.Errorf("open the folder of the instructions: %w", withoutPath(err))
	}
	defer func() { _ = folder.Close() }()
	name := filepath.Base(path)
	if isNew {
		err = writeNew(folder, name, content, newInstructionsMode)
		if errors.Is(err, fs.ErrExist) {
			return false, nil
		}
		return err == nil, err
	}
	return p.replace(folder, name, content, change.Version)
}

func (p instructionPlace) replace(folder *os.Root, name string, content []byte, version string) (isSaved bool, err error) {
	writable, err := folder.OpenFile(name, os.O_WRONLY, 0)
	if err != nil {
		return false, fmt.Errorf("open the instructions: %w", withoutPath(err))
	}
	details, err := writable.Stat()
	if err := errors.Join(err, writable.Close()); err != nil {
		return false, fmt.Errorf("look at the instructions: %w", withoutPath(err))
	}
	unfinished := "." + name + ".tsynapse"
	if err := folder.Remove(unfinished); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return false, fmt.Errorf("clear the place for the instructions: %w", withoutPath(err))
	}
	defer func() {
		if !isSaved {
			_ = folder.Remove(unfinished)
		}
	}()
	if err := writeNew(folder, unfinished, content, details.Mode().Perm()); err != nil {
		return false, err
	}
	if now, err := p.read(); err != nil || sumOf(now) != version {
		return false, nil
	}
	if err := folder.Rename(unfinished, name); err != nil {
		return false, fmt.Errorf("put the instructions in place: %w", withoutPath(err))
	}
	return true, nil
}

func writeNew(folder *os.Root, name string, content []byte, mode fs.FileMode) error {
	file, err := folder.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
	if err != nil {
		return fmt.Errorf("create the instructions: %w", withoutPath(err))
	}
	_, err = file.Write(content)
	if err := errors.Join(err, file.Chmod(mode), file.Sync(), file.Close()); err != nil {
		return errors.Join(fmt.Errorf("write the instructions: %w", withoutPath(err)), folder.Remove(name))
	}
	return nil
}

func sumOf(content []byte) string {
	sum := sha256.Sum256(content)
	return hex.EncodeToString(sum[:])
}

func inApp(content []byte) string {
	return strings.ReplaceAll(strings.TrimPrefix(string(content), byteOrderMark), windowsLine, "\n")
}

func onDisk(text string, before []byte) []byte {
	text = strings.ReplaceAll(text, windowsLine, "\n")
	if bytes.Contains(before, []byte(windowsLine)) {
		text = strings.ReplaceAll(text, "\n", windowsLine)
	}
	if bytes.HasPrefix(before, []byte(byteOrderMark)) {
		text = byteOrderMark + text
	}
	return []byte(text)
}
