package agent

import (
	"cmp"
	"context"
	"encoding/json"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	commandsLifetime = 2 * time.Minute
	commandsPatience = 8 * time.Second
	mostCommands     = 400
	commandAbout     = 200
)

var claudeProbe = []string{
	"--print", "--verbose",
	"--input-format", "stream-json",
	"--output-format", "stream-json",
	"--setting-sources", "user",
	"--settings", `{"disableAllHooks":true}`,
	"--strict-mcp-config",
	"--no-session-persistence",
}

func newCommands() *answers[[]nodelink.AgentCommand] {
	return newAnswers(func(_ []nodelink.AgentCommand, failure error) time.Duration {
		if failure != nil {
			return versionLifetime
		}
		return commandsLifetime
	})
}

func (e *Executor) commands(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var request nodelink.AgentCommandsWanted
	if err := json.Unmarshal(body, &request); err != nil || len(request.SkillsOff) > nodelink.MostSkillsTurnedOff {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "the request for commands is not valid")
	}
	provider, program, err := e.providerFor(ctx, request.Provider)
	if err != nil {
		return nil, err
	}
	directory, err := e.openDirectory(request.Directory)
	if err != nil {
		return nil, err
	}
	ctx, cancel := within(ctx, commandsPatience)
	defer cancel()
	found, err := e.offered.get(ctx, strings.Join(append([]string{provider.name(), program, directory}, request.SkillsOff...), "\x00"), func(ctx context.Context) ([]nodelink.AgentCommand, error) {
		given := e.giveSkills(ctx, provider, request.SkillsOff)
		defer given.giveBack()
		return provider.commands(ctx, program, directory, given.folders)
	})
	if err != nil {
		e.logger.Warn("an agent does not list its commands", "provider", provider.name(), "error", withoutPath(err))
		return nil, nodelink.Errorf(nodelink.CodeUnavailable, "%s does not list its commands", provider.name())
	}
	return nodelink.AgentCommands{Commands: found}, nil
}

func tidyCommands(found []nodelink.AgentCommand) []nodelink.AgentCommand {
	tidy := make([]nodelink.AgentCommand, 0, len(found))
	for _, command := range found {
		isPlain := command.Name != "" && len(command.Name) <= nameLimit && visible(command.Name) == command.Name && !strings.ContainsFunc(command.Name, unicode.IsSpace)
		if !isPlain || slices.ContainsFunc(tidy, func(known nodelink.AgentCommand) bool { return known.Name == command.Name }) || len(tidy) >= mostCommands {
			continue
		}
		command.About = shorten.Bytes(visible(strings.Join(strings.Fields(command.About), " ")), commandAbout)
		command.Hint = shorten.Bytes(visible(strings.Join(strings.Fields(command.Hint), " ")), nameLimit)
		tidy = append(tidy, command)
	}
	slices.SortStableFunc(tidy, func(left, right nodelink.AgentCommand) int { return cmp.Compare(left.Name, right.Name) })
	return tidy
}

type claudeCommand struct {
	Name  string `json:"name"`
	About string `json:"description"`
	Hint  string `json:"argumentHint"`
}

func (claude) commands(ctx context.Context, program, directory string, _ []string) ([]nodelink.AgentCommand, error) {
	var answer struct {
		Commands []claudeCommand `json:"commands"`
	}
	err := lookInto(ctx, program, directory, claudeProbe, func(asked probe) error {
		return asked.control(map[string]any{"subtype": "initialize"}, &answer)
	})
	if err != nil {
		return nil, err
	}
	found := make([]nodelink.AgentCommand, 0, len(answer.Commands))
	for _, command := range answer.Commands {
		found = append(found, nodelink.AgentCommand{Name: command.Name, About: command.About, Hint: command.Hint, Insert: "/" + command.Name})
	}
	return tidyCommands(found), nil
}

func (codex) commands(ctx context.Context, program, directory string, skillFolders []string) ([]nodelink.AgentCommand, error) {
	var answer struct {
		Data []struct {
			Skills []struct {
				Name      string `json:"name"`
				About     string `json:"description"`
				Short     string `json:"shortDescription"`
				IsEnabled bool   `json:"enabled"`
				Interface struct {
					Short string `json:"shortDescription"`
				} `json:"interface"`
			} `json:"skills"`
		} `json:"data"`
	}
	err := consultCodex(ctx, program, directory, func(asked probe) error {
		if len(skillFolders) > 0 {
			err := asked.call(2, giveSkills, codexSkillFolders{Folders: skillFolders}, &struct{}{})
			if err != nil && !agentRefused(err) {
				return err
			}
		}
		return asked.call(3, "skills/list", map[string]any{"cwds": []string{directory}}, &answer)
	})
	if err != nil {
		return nil, err
	}
	found := []nodelink.AgentCommand{{Name: strings.TrimPrefix(compactMessage, "/"), About: "Shorten the conversation to make room", Insert: compactMessage},
		{Name: strings.TrimPrefix(goalMessage, "/"), About: "Work until a goal is reached", Hint: "[goal | pause | resume | clear]", Insert: goalMessage},
		{Name: strings.TrimPrefix(loopMessage, "/"), About: "Repeat a prompt until you stop it", Hint: "[10m] <prompt>", Insert: loopMessage}}
	for _, folder := range answer.Data {
		for _, skill := range folder.Skills {
			if skill.IsEnabled {
				found = append(found, nodelink.AgentCommand{Name: skill.Name, About: cmp.Or(skill.Interface.Short, skill.Short, skill.About), Insert: "$" + skill.Name})
			}
		}
	}
	return tidyCommands(found), nil
}
