package agent

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	commandsLifetime = 2 * time.Minute
	commandsPatience = 8 * time.Second
	mostCommands     = 400
	commandAbout     = 200
	probeID          = "tsynapse"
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
	if err := json.Unmarshal(body, &request); err != nil {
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
	ctx, cancel := context.WithTimeout(ctx, commandsPatience)
	defer cancel()
	found, err := e.offered.get(ctx, provider.name()+" "+program+"\x00"+directory, func(ctx context.Context) ([]nodelink.AgentCommand, error) {
		return provider.commands(ctx, program, directory)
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
		command.About = cut(visible(strings.Join(strings.Fields(command.About), " ")), commandAbout)
		command.Hint = cut(visible(strings.Join(strings.Fields(command.Hint), " ")), nameLimit)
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

func (claude) commands(ctx context.Context, program, directory string) ([]nodelink.AgentCommand, error) {
	var answer struct {
		Commands []claudeCommand `json:"commands"`
	}
	err := lookInto(ctx, program, directory, claudeProbe, func(asked probe) error {
		request := claudeControl{Type: "control_request", ID: probeID, Request: map[string]any{"subtype": "initialize"}}
		if err := asked.write.Encode(request); err != nil {
			return fmt.Errorf("ask claude: %w", err)
		}
		for asked.lines.Scan() {
			var told struct {
				Type     string `json:"type"`
				Response struct {
					Subtype string          `json:"subtype"`
					ID      string          `json:"request_id"`
					Answer  json.RawMessage `json:"response"`
				} `json:"response"`
			}
			if json.Unmarshal(asked.lines.Bytes(), &told) != nil || told.Type != "control_response" || told.Response.ID != probeID {
				continue
			}
			if told.Response.Subtype != "success" {
				return errors.New("claude refused to answer")
			}
			return json.Unmarshal(told.Response.Answer, &answer)
		}
		return errors.New("claude ended without an answer")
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

func (codex) commands(ctx context.Context, program, directory string) ([]nodelink.AgentCommand, error) {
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
	if err := askCodex(ctx, program, directory, "skills/list", map[string]any{"cwds": []string{directory}}, &answer); err != nil {
		return nil, err
	}
	found := []nodelink.AgentCommand{{Name: strings.TrimPrefix(compactMessage, "/"), About: "Shorten the conversation to make room", Insert: compactMessage}}
	for _, folder := range answer.Data {
		for _, skill := range folder.Skills {
			if skill.IsEnabled {
				found = append(found, nodelink.AgentCommand{Name: skill.Name, About: cmp.Or(skill.Interface.Short, skill.Short, skill.About), Insert: "$" + skill.Name})
			}
		}
	}
	return tidyCommands(found), nil
}
