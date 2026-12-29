package agent

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"slices"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

var (
	errBadInstructions = nodelink.Errorf(nodelink.CodeInvalid, "the instructions for agents are not valid")
	instructionNames   = []string{nodelink.InstructionsForClaude, nodelink.InstructionsForAll}
	readerOf           = map[string]string{nodelink.InstructionsForClaude: claudeName, nodelink.InstructionsForAll: codexName}
)

type instructionPlace struct {
	textFile
	name       string
	isPersonal bool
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
	return instructionPlace{name: name, textFile: textFile{path: filepath.Join(folder, name), within: append([]string{folder}, e.allowed()...)}}, nil
}

func (e *Executor) personalInstructions(name string) (instructionPlace, error) {
	home, err := e.homeOf(readerOf[name])
	if err != nil {
		return instructionPlace{}, err
	}
	folder, err := filepath.EvalSymlinks(home)
	if err != nil {
		return instructionPlace{}, errTextGone
	}
	return instructionPlace{name: name, isPersonal: true, textFile: textFile{path: filepath.Join(folder, name), within: append([]string{folder}, homeOfUser()...)}}, nil
}

func (e *Executor) tellInstructions(place instructionPlace) nodelink.AgentInstructionFile {
	told := nodelink.AgentInstructionFile{Name: place.name, Personal: place.isPersonal, Path: place.path}
	content, err := place.read()
	switch {
	case err == nil:
		told.Path, told.Text, told.Version = whereItIs(place.path), inApp(content), sumOf(content)
	case errors.Is(err, errTextGone):
	case errors.Is(err, errTextElsewhere):
		told.Obstacle = nodelink.InstructionsElsewhere
	case errors.Is(err, errTextLarge):
		told.Obstacle = nodelink.InstructionsLarge
	default:
		if !errors.Is(err, errTextUnfit) {
			e.logger.Warn("a file with instructions for agents cannot be read", "error", withoutPath(err))
		}
		told.Obstacle = nodelink.InstructionsUnreadable
	}
	return told
}

func (e *Executor) saveInstructions(_ context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var change nodelink.AgentInstructionsChange
	if err := json.Unmarshal(body, &change); err != nil || !slices.Contains(instructionNames, change.Name) || checkText([]byte(change.Text)) != nil {
		return nil, errBadInstructions
	}
	place, err := e.instructionsAt(change.Directory, change.Name)
	if err != nil {
		return nil, err
	}
	e.textsWritten.Lock()
	defer e.textsWritten.Unlock()
	isSaved, err := place.save(change.Version, change.Text)
	if err != nil {
		return nil, err
	}
	return nodelink.AgentInstructionsSaved{Saved: isSaved}, nil
}
