package agent

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/node/processes"
	"github.com/xicko/tsynapse/server/internal/printed"
	"github.com/xicko/tsynapse/server/internal/version"
)

const (
	probeTimeout = 20 * time.Second
	outputGrace  = 10 * time.Second
	probeLine    = 4 << 20
	probeOutput  = 1 << 20

	endingPatience = time.Second
	exitOfWrongUse = 2
)

var (
	errRefused  = errors.New("the agent refused to answer")
	errTooOld   = errors.New("the agent does not know the question")
	errWrongUse = errors.New("the agent does not know an option")
	unknownAsks = []string{"unsupported control request", "unknown variant", "method not found", "unknown method"}
)

type probe struct {
	write    *json.Encoder
	lines    *bufio.Scanner
	distrust codexDistrust
}

func outputOf(ctx context.Context, program string, arguments ...string) ([]byte, error) {
	ctx, cancel := within(ctx, probeTimeout)
	defer cancel()
	command, err := commandFor(ctx, program, arguments)
	if err != nil {
		return nil, err
	}
	command.Dir = os.TempDir()
	command.Env = environment(os.Environ(), program)
	command.WaitDelay = outputGrace
	output, err := printed.Answer(command)
	if err != nil {
		return nil, fmt.Errorf("ask the agent: %w", err)
	}
	return output[:min(len(output), probeOutput)], nil
}

type visit struct {
	program   string
	folder    string
	arguments []string
	variables []string
	patience  time.Duration
	hasOthers bool
	leaves    time.Duration
}

func lookInto(ctx context.Context, program, folder string, arguments []string, work func(asked probe) error) error {
	return visit{program: program, folder: folder, arguments: arguments, patience: probeTimeout}.make(ctx, work)
}

func (v visit) make(ctx context.Context, work func(asked probe) error) (failure error) {
	ctx, cancel := within(ctx, v.patience)
	defer cancel()
	command, err := commandFor(ctx, v.program, v.arguments)
	if err != nil {
		return err
	}
	command.Dir = v.folder
	command.Env = append(environment(os.Environ(), v.program), v.variables...)
	command.WaitDelay = time.Second
	if v.hasOthers {
		command.Cancel = func() error {
			processes.EndWithChildren(context.WithoutCancel(ctx), command.Process.Pid, endingPatience)
			return nil
		}
	}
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
		enough := time.AfterFunc(v.leaves, cancel)
		defer enough.Stop()
		_ = command.Wait()
		if failure != nil && command.ProcessState.ExitCode() == exitOfWrongUse {
			failure = errors.Join(errWrongUse, failure)
		}
	}()
	lines := bufio.NewScanner(output)
	lines.Buffer(nil, probeLine)
	return work(probe{write: json.NewEncoder(input), lines: lines})
}

func (p probe) control(request map[string]any, result any) error {
	id := uuid.NewString()
	if err := p.write.Encode(claudeControl{Type: "control_request", ID: id, Request: request}); err != nil {
		return fmt.Errorf("ask claude: %w", err)
	}
	for p.lines.Scan() {
		var told struct {
			Type     string `json:"type"`
			Response struct {
				Subtype string          `json:"subtype"`
				ID      string          `json:"request_id"`
				Answer  json.RawMessage `json:"response"`
				Error   string          `json:"error"`
			} `json:"response"`
		}
		if json.Unmarshal(p.lines.Bytes(), &told) != nil || told.Type != "control_response" || told.Response.ID != id {
			continue
		}
		if told.Response.Subtype != "success" {
			return refusedWith(told.Response.Error)
		}
		if len(told.Response.Answer) == 0 {
			return nil
		}
		return json.Unmarshal(told.Response.Answer, result)
	}
	return errors.New("claude ended without an answer")
}

func askCodex(ctx context.Context, program, folder, method string, params, result any) error {
	return consultCodex(ctx, program, folder, func(asked probe) error { return asked.call(2, method, params, result) })
}

func consultCodex(ctx context.Context, program, folder string, work func(asked probe) error) error {
	return visitCodex(ctx, visit{program: program, folder: folder, patience: probeTimeout}, nil, work)
}

func visitCodex(ctx context.Context, wanted visit, capabilities map[string]bool, work func(asked probe) error) error {
	distrust, err := codexDistrustOf(wanted.folder)
	if err != nil {
		return err
	}
	ctx, cancel := within(ctx, wanted.patience)
	defer cancel()
	hello := map[string]any{"clientInfo": map[string]string{"name": "tsynapse", "title": "tsynapse", "version": version.Current()}}
	if capabilities != nil {
		hello["capabilities"] = capabilities
	}
	begin := func(asked probe) error {
		if err := asked.call(1, "initialize", hello, &struct{}{}); err != nil {
			return err
		}
		asked.distrust = distrust
		if err := asked.write.Encode(map[string]any{"method": "initialized", "params": struct{}{}}); err != nil {
			return fmt.Errorf("ask codex: %w", err)
		}
		if wanted.folder != os.TempDir() {
			if err := asked.distrusts(); err != nil {
				return err
			}
		}
		return work(asked)
	}
	wanted.arguments = distrust.arguments()
	if err := wanted.make(ctx, begin); !errors.Is(err, errWrongUse) {
		return err
	}
	wanted.arguments = []string{codexServes}
	return wanted.make(ctx, begin)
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
			return refusedWith(message.Error.Message)
		}
		return json.Unmarshal(message.Result, result)
	}
	return errors.New("codex ended without an answer")
}

func (p probe) gather(first int, method string, questions []any, take func(result json.RawMessage)) error {
	waiting := map[string]bool{}
	for index, params := range questions {
		if err := p.write.Encode(map[string]any{"id": first + index, "method": method, "params": params}); err != nil {
			return fmt.Errorf("ask codex: %w", err)
		}
		waiting[strconv.Itoa(first+index)] = true
	}
	for len(waiting) > 0 && p.lines.Scan() {
		var message codexMessage
		if json.Unmarshal(p.lines.Bytes(), &message) != nil || message.Method != "" || !waiting[string(message.ID)] {
			continue
		}
		delete(waiting, string(message.ID))
		if message.Error != nil {
			if reason := refusedWith(message.Error.Message); errors.Is(reason, errTooOld) {
				return reason
			}
			continue
		}
		take(message.Result)
	}
	return nil
}

func agentRefused(err error) bool {
	return errors.Is(err, errRefused) || errors.Is(err, errTooOld)
}

func refusedWith(reason string) error {
	reason = strings.ToLower(reason)
	if slices.ContainsFunc(unknownAsks, func(sign string) bool { return strings.Contains(reason, sign) }) {
		return errTooOld
	}
	return errRefused
}
