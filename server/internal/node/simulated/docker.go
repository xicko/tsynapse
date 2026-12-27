package simulated

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/tools"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	program       = "docker"
	quickCommand  = 15 * time.Second
	slowCommand   = time.Minute
	longestAnswer = 2 << 20
	longestLog    = 256 << 10
	longestReason = 200
	outputGrace   = time.Second

	image     = "ghcr.io/aglose/apksim@sha256:fad05f9539a7f157572a1cad51b1016af860cbfc0a4ea34b68ae296387ddc819"
	network   = "tsynapse-phones"
	label     = "io.tsynapse.phones"
	insideAPK = "/build"

	memory     = 1536 << 20
	processors = "2"
	tasks      = "1024"
	keptLog    = "5m"
)

var errTooMuch = errors.New("docker printed more than expected")

type docker struct {
	find func(ctx context.Context) (string, error)
}

func usualDocker() docker {
	return docker{find: func(ctx context.Context) (string, error) { return tools.Find(ctx, program) }}
}

func (d docker) run(ctx context.Context, patience time.Duration, arguments ...string) (string, error) {
	limited, cancel := context.WithTimeout(ctx, patience)
	defer cancel()
	path, err := d.find(limited)
	if err != nil {
		return "", err
	}
	said, complained := &bounded{limit: longestAnswer}, &bounded{limit: longestAnswer}
	command := newCommand(limited, path, said, complained, arguments...)
	err = command.Run()
	switch {
	case ctx.Err() != nil:
		return "", ctx.Err()
	case limited.Err() != nil:
		return "", fmt.Errorf("docker %s did not finish within %s", arguments[0], patience)
	case err != nil:
		return "", fmt.Errorf("docker %s: %w: %s", arguments[0], err, clipped(strings.TrimSpace(complained.kept.String())))
	default:
		return strings.TrimSpace(said.kept.String()), nil
	}
}

func newCommand(ctx context.Context, path string, output, complaints io.Writer, arguments ...string) *exec.Cmd {
	command := exec.CommandContext(ctx, path)
	command.Args = append(command.Args, arguments...)
	command.Stdout, command.Stderr, command.WaitDelay = output, complaints, outputGrace
	return command
}

func clipped(text string) string {
	line, _, _ := strings.Cut(text, "\n")
	return shorten.Bytes(line, longestReason)
}

type bounded struct {
	kept  bytes.Buffer
	limit int
}

func (b *bounded) Write(data []byte) (int, error) {
	if b.kept.Len()+len(data) > b.limit {
		return 0, errTooMuch
	}
	return b.kept.Write(data)
}

type ending struct {
	kept  []byte
	limit int
}

func (e *ending) Write(data []byte) (int, error) {
	e.kept = append(e.kept, data...)
	if above := len(e.kept) - e.limit; above > 0 {
		e.kept = append(e.kept[:0], e.kept[above:]...)
	}
	return len(data), nil
}

func (d docker) hasImage(ctx context.Context) bool {
	_, err := d.run(ctx, quickCommand, "image", "inspect", "--format", "{{.Id}}", image)
	return err == nil
}

func (d docker) openNetwork(ctx context.Context) (computer string, err error) {
	if computer, err := d.computerIn(ctx); err == nil {
		return computer, nil
	}
	if _, err := d.run(ctx, quickCommand, "network", "create", "--internal", "--opt", "com.docker.network.bridge.enable_icc=false", network); err != nil {
		return "", err
	}
	return d.computerIn(ctx)
}

func (d docker) computerIn(ctx context.Context) (string, error) {
	return d.run(ctx, quickCommand, "network", "inspect", "--format", "{{(index .IPAM.Config 0).Gateway}}", network)
}

func (d docker) start(ctx context.Context, name, owner, folder, file string) error {
	limit := strconv.Itoa(memory)
	_, err := d.run(ctx, slowCommand, "run", "--detach", "--init", "--pull", "never", "--name", name, "--label", label+"="+owner,
		"--network", network, "--memory", limit, "--memory-swap", limit, "--cpus", processors, "--pids-limit", tasks,
		"--cap-drop", "ALL", "--security-opt", "no-new-privileges", "--log-driver", "local", "--log-opt", "max-size="+keptLog, "--log-opt", "max-file=2",
		"--volume", folder+":"+insideAPK+":ro", image,
		"--headless", "--fresh", "--adb", adbPort, "--control-bind", "0.0.0.0", "--anr-timeout", "60", insideAPK+"/"+file)
	return err
}

type container struct {
	isRunning bool
	ranOut    bool
	address   string
}

func (d docker) inspect(ctx context.Context, name string) (container, error) {
	said, err := d.run(ctx, quickCommand, "container", "inspect", "--format", "{{.State.Running}} {{.State.OOMKilled}}{{range .NetworkSettings.Networks}} {{.IPAddress}}{{end}}", name)
	if err != nil {
		return container{}, err
	}
	facts := strings.Fields(said)
	if len(facts) < 2 {
		return container{}, errors.New("docker describes the container in an unknown form")
	}
	seen := container{isRunning: facts[0] == "true", ranOut: facts[1] == "true"}
	if len(facts) > 2 {
		seen.address = facts[2]
	}
	return seen, nil
}

func (d docker) log(ctx context.Context, name string, lines int) (string, error) {
	limited, cancel := context.WithTimeout(ctx, quickCommand)
	defer cancel()
	path, err := d.find(limited)
	if err != nil {
		return "", err
	}
	said := &ending{limit: longestLog}
	err = newCommand(limited, path, said, said, "logs", "--tail", strconv.Itoa(lines), name).Run()
	switch {
	case ctx.Err() != nil:
		return "", ctx.Err()
	case err != nil:
		return "", fmt.Errorf("docker logs: %w", err)
	default:
		return strings.ToValidUTF8(string(said.kept), ""), nil
	}
}

func (d docker) waitFor(ctx context.Context, name, words string) (bool, error) {
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	path, err := d.find(ctx)
	if err != nil {
		return false, err
	}
	reader, writer := io.Pipe()
	command := newCommand(ctx, path, writer, writer, "logs", "--follow", name)
	if err := command.Start(); err != nil {
		return false, fmt.Errorf("docker logs: %w", err)
	}
	ended := make(chan struct{})
	go func() {
		defer close(ended)
		_ = command.Wait()
		_ = writer.Close()
	}()
	defer func() {
		stop()
		_ = reader.Close()
		<-ended
	}()
	lines := bufio.NewReader(reader)
	for {
		line, err := lines.ReadString('\n')
		if strings.Contains(line, words) {
			return true, nil
		}
		if err != nil {
			return false, nil
		}
	}
}

func (d docker) remove(ctx context.Context, names ...string) error {
	if len(names) == 0 {
		return nil
	}
	_, err := d.run(ctx, slowCommand, append([]string{"rm", "--force", "--volumes"}, names...)...)
	return err
}

func (d docker) leftBy(ctx context.Context, owner string) ([]string, error) {
	said, err := d.run(ctx, quickCommand, "ps", "--all", "--quiet", "--filter", "label="+label+"="+owner)
	return strings.Fields(said), err
}
