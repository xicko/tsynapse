package agent

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/version"
)

const (
	modelsTimeout  = 20 * time.Second
	modelsPatience = 3 * time.Second
	modelsLifetime = time.Hour
	modelLimit     = 50
	modelsLine     = 4 << 20

	claudeWithFable = "2.1.170"
)

func newModels() *answers[[]nodelink.AgentModel] {
	return newAnswers(func(_ []nodelink.AgentModel, failure error) time.Duration {
		if failure != nil {
			return versionLifetime
		}
		return modelsLifetime
	})
}

func (e *Executor) modelsOf(ctx context.Context, provider provider, program, version string) []nodelink.AgentModel {
	ctx, cancel := context.WithTimeout(ctx, modelsPatience)
	defer cancel()
	known, err := e.models.get(ctx, provider.name()+" "+version+" "+program, func(ctx context.Context) ([]nodelink.AgentModel, error) {
		return provider.models(ctx, program, version)
	})
	if err != nil {
		return nil
	}
	return known
}

func (claude) models(_ context.Context, _, version string) ([]nodelink.AgentModel, error) {
	known := []nodelink.AgentModel{{ID: "opus", Name: "Opus"}, {ID: "sonnet", Name: "Sonnet"}, {ID: "haiku", Name: "Haiku"}}
	if compareVersions(version, claudeWithFable) >= 0 {
		known = append([]nodelink.AgentModel{{ID: "fable", Name: "Fable"}}, known...)
	}
	return known, nil
}

func (codex) models(ctx context.Context, program, _ string) ([]nodelink.AgentModel, error) {
	var answer struct {
		Data []struct {
			Model  string `json:"model"`
			Name   string `json:"displayName"`
			Hidden bool   `json:"hidden"`
		} `json:"data"`
	}
	if err := askCodex(ctx, program, "model/list", map[string]any{"limit": modelLimit}, &answer); err != nil {
		return nil, err
	}
	var known []nodelink.AgentModel
	for _, offered := range answer.Data {
		if !offered.Hidden && modelPattern.MatchString(offered.Model) && len(known) < modelLimit {
			known = append(known, nodelink.AgentModel{ID: offered.Model, Name: cut(visible(offered.Name), nameLimit)})
		}
	}
	return known, nil
}

func askCodex(ctx context.Context, program, method string, params, result any) error {
	ctx, cancel := context.WithTimeout(ctx, modelsTimeout)
	defer cancel()
	folder := os.TempDir()
	distrust, err := codexDistrust(folder)
	if err != nil {
		return err
	}
	command, err := commandFor(ctx, program, []string{"app-server", "--config", distrust})
	if err != nil {
		return err
	}
	command.Dir = folder
	command.Env = environment(os.Environ(), program)
	command.WaitDelay = time.Second
	input, err := command.StdinPipe()
	if err != nil {
		return fmt.Errorf("connect the input of codex: %w", err)
	}
	output, err := command.StdoutPipe()
	if err != nil {
		return errors.Join(fmt.Errorf("connect the output of codex: %w", err), input.Close())
	}
	if err := command.Start(); err != nil {
		return fmt.Errorf("start codex: %w", err)
	}
	defer func() {
		_ = input.Close()
		cancel()
		_ = command.Wait()
	}()
	write := json.NewEncoder(input)
	lines := bufio.NewScanner(output)
	lines.Buffer(nil, modelsLine)
	call := func(id int, method string, params, result any) error {
		if err := write.Encode(map[string]any{"id": id, "method": method, "params": params}); err != nil {
			return fmt.Errorf("ask codex: %w", err)
		}
		return readAnswer(lines, id, result)
	}
	err = call(1, "initialize", map[string]any{
		"clientInfo": map[string]string{"name": "tsynapse", "title": "tsynapse", "version": version.Current()},
	}, &struct{}{})
	if err != nil {
		return err
	}
	if err := write.Encode(map[string]any{"method": "initialized", "params": struct{}{}}); err != nil {
		return fmt.Errorf("ask codex: %w", err)
	}
	return call(2, method, params, result)
}

func readAnswer(lines *bufio.Scanner, id int, result any) error {
	for lines.Scan() {
		var message codexMessage
		if json.Unmarshal(lines.Bytes(), &message) != nil || string(message.ID) != strconv.Itoa(id) || message.Method != "" {
			continue
		}
		if message.Error != nil {
			return errors.New("codex refused to answer")
		}
		return json.Unmarshal(message.Result, result)
	}
	return errors.New("codex ended without an answer")
}
