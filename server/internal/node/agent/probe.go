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

	"github.com/xicko/tsynapse/server/internal/version"
)

const (
	probeTimeout = 20 * time.Second
	probeLine    = 4 << 20
	probeOutput  = 1 << 20
)

type probe struct {
	write *json.Encoder
	lines *bufio.Scanner
}

func outputOf(ctx context.Context, program string, arguments ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, probeTimeout)
	defer cancel()
	command, err := commandFor(ctx, program, arguments)
	if err != nil {
		return nil, err
	}
	command.Dir = os.TempDir()
	command.Env = environment(os.Environ(), program)
	command.WaitDelay = time.Second
	output, err := command.Output()
	if err != nil {
		return nil, fmt.Errorf("ask the agent: %w", err)
	}
	return output[:min(len(output), probeOutput)], nil
}

func lookInto(ctx context.Context, program, folder string, arguments []string, work func(asked probe) error) error {
	ctx, cancel := context.WithTimeout(ctx, probeTimeout)
	defer cancel()
	command, err := commandFor(ctx, program, arguments)
	if err != nil {
		return err
	}
	command.Dir = folder
	command.Env = environment(os.Environ(), program)
	command.WaitDelay = time.Second
	input, err := command.StdinPipe()
	if err != nil {
		return fmt.Errorf("connect the input of the agent: %w", err)
	}
	output, err := command.StdoutPipe()
	if err != nil {
		return errors.Join(fmt.Errorf("connect the output of the agent: %w", err), input.Close())
	}
	if err := command.Start(); err != nil {
		return fmt.Errorf("start the agent: %w", err)
	}
	defer func() {
		_ = input.Close()
		cancel()
		_ = command.Wait()
	}()
	lines := bufio.NewScanner(output)
	lines.Buffer(nil, probeLine)
	return work(probe{write: json.NewEncoder(input), lines: lines})
}

func askCodex(ctx context.Context, program, folder, method string, params, result any) error {
	distrust, err := codexDistrust(folder)
	if err != nil {
		return err
	}
	return lookInto(ctx, program, folder, []string{"app-server", "--config", distrust}, func(asked probe) error {
		err := asked.call(1, "initialize", map[string]any{
			"clientInfo": map[string]string{"name": "tsynapse", "title": "tsynapse", "version": version.Current()},
		}, &struct{}{})
		if err != nil {
			return err
		}
		if err := asked.write.Encode(map[string]any{"method": "initialized", "params": struct{}{}}); err != nil {
			return fmt.Errorf("ask codex: %w", err)
		}
		return asked.call(2, method, params, result)
	})
}

func (p probe) call(id int, method string, params, result any) error {
	if err := p.write.Encode(map[string]any{"id": id, "method": method, "params": params}); err != nil {
		return fmt.Errorf("ask codex: %w", err)
	}
	for p.lines.Scan() {
		var message codexMessage
		if json.Unmarshal(p.lines.Bytes(), &message) != nil || string(message.ID) != strconv.Itoa(id) || message.Method != "" {
			continue
		}
		if message.Error != nil {
			return errors.New("codex refused to answer")
		}
		return json.Unmarshal(message.Result, result)
	}
	return errors.New("codex ended without an answer")
}
