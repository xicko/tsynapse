package git

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	thereName     = "there"
	sshSetting    = "core.sshcommand"
	patientSSH    = "ssh -o BatchMode=yes -o ConnectTimeout=15"
	ownSettings   = `^(credential\..*|http\..*|core\.sshcommand|ssh\.variant)$`
	shallowName   = "shallow"
	fromThere     = "remote: "
	longestReason = 300

	signInPatience = 20 * time.Second
)

var (
	ErrSignedOut   = errors.New("the remote knows nobody by this login")
	ErrUnknownHost = errors.New("the key of the remote is not known")
	ErrUnreachable = errors.New("the remote cannot be reached")
	ErrLoginWaits  = errors.New("the login did not come in time")

	outgoing = []string{
		"core.fsmonitor=false",
		"core.hooksPath=/dev/null",
		"core.askPass=",
		"credential.interactive=false",
		"gc.auto=0",
		"maintenance.auto=false",
		"protocol.allow=never",
		"protocol.http.allow=always",
		"protocol.https.allow=always",
		"protocol.ssh.allow=always",
		"push.followTags=false",
		"push.gpgSign=false",
		"push.recurseSubmodules=no",
	}

	scopesOfOwner = []string{"system", "global"}

	signedOut   = []string{"could not read Username", "could not read Password", "unable to get password from user", "Authentication failed", "Permission denied", "error: 401", "error: 403"}
	unknownHost = []string{"Host key verification failed", "REMOTE HOST IDENTIFICATION HAS CHANGED"}
	unreachable = []string{"Could not resolve host", "Failed to connect", "Couldn't connect", "Connection refused", "Connection timed out", "Connection reset", "Operation timed out", "No route to host", "Network is unreachable"}
)

type RefusedError struct {
	Reason string
}

func (r *RefusedError) Error() string { return "the remote refused the branch" }

type setting struct {
	name  string
	value string
}

func (p Program) Send(ctx context.Context, parcel Parcel) error {
	settings, err := p.settingsOfOwner(ctx, parcel.inside.top)
	if err != nil {
		return err
	}
	if err := p.copyShallow(ctx, parcel.inside); err != nil {
		return err
	}
	settings = append(settings, setting{name: "remote." + thereName + ".url", value: parcel.target})
	variables := slices.Concat(parcel.inside.place(), asVariables(settings))
	if err := p.knock(ctx, parcel, variables); err != nil {
		return err
	}
	return p.push(ctx, parcel, variables)
}

func (p Program) knock(ctx context.Context, parcel Parcel, variables []string) error {
	patient, cancel := context.WithTimeout(ctx, p.signInPatience)
	defer cancel()
	err := p.push(patient, parcel, variables, "--dry-run")
	if errors.Is(err, context.DeadlineExceeded) && ctx.Err() == nil {
		return ErrLoginWaits
	}
	return err
}

func (p Program) push(ctx context.Context, parcel Parcel, variables []string, more ...string) error {
	branch := localBranches + parcel.Branch
	return refusalOf(p.run(ctx, call{
		folder: parcel.inside.directory, leaves: true, variables: variables,
		arguments: slices.Concat([]string{"push", "--porcelain", "--no-verify", "--force-with-lease=" + branch + ":"}, more, []string{thereName, parcel.commit + ":" + branch}),
	}, io.Discard))
}

func (p Program) settingsOfOwner(ctx context.Context, folder string) ([]setting, error) {
	output, err := p.read(ctx, call{folder: folder, arguments: []string{"config", "--show-scope", "--null", "--get-regexp", ownSettings}})
	var failed *failure
	if errors.As(err, &failed) && failed.code == 1 {
		output, err = nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("find how Git signs in: %w", err)
	}
	var settings []setting
	for pair := range slices.Chunk(records(output), 2) {
		if len(pair) != 2 || !slices.Contains(scopesOfOwner, pair[0]) {
			continue
		}
		name, value, hasValue := strings.Cut(pair[1], "\n")
		if !hasValue {
			value = "true"
		}
		settings = append(settings, setting{name: name, value: value})
	}
	if !slices.ContainsFunc(settings, func(one setting) bool { return one.name == sshSetting }) {
		settings = append(settings, setting{name: sshSetting, value: patientSSH})
	}
	return settings, nil
}

func asVariables(settings []setting) []string {
	variables := []string{"GIT_CONFIG_COUNT=" + strconv.Itoa(len(settings)), "GCM_INTERACTIVE=never"}
	for index, one := range settings {
		number := strconv.Itoa(index)
		variables = append(variables, "GIT_CONFIG_KEY_"+number+"="+one.name, "GIT_CONFIG_VALUE_"+number+"="+one.value)
	}
	return variables
}

func (p Program) copyShallow(ctx context.Context, inside private) error {
	output, err := p.read(ctx, call{folder: inside.top, arguments: []string{"rev-parse", "--git-path", shallowName}})
	if err != nil {
		return fmt.Errorf("find where the history of a repository begins: %w", err)
	}
	path := filepath.FromSlash(strings.TrimRight(string(output), "\r\n"))
	if !filepath.IsAbs(path) {
		path = filepath.Join(inside.top, path)
	}
	content, err := readSome(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read where the history of a repository begins: %w", err)
	}
	if err := os.WriteFile(filepath.Join(inside.directory, shallowName), content, 0o600); err != nil {
		return fmt.Errorf("note where the history of a repository begins: %w", err)
	}
	return nil
}

func refusalOf(err error) error {
	var failed *failure
	if !errors.As(err, &failed) {
		return err
	}
	says := func(words []string) bool { return slices.ContainsFunc(words, failed.says) }
	switch {
	case says(unknownHost):
		return ErrUnknownHost
	case says(unreachable):
		return ErrUnreachable
	case says(signedOut):
		return ErrSignedOut
	default:
		return &RefusedError{Reason: reasonOf(failed.reason)}
	}
}

func reasonOf(told string) string {
	for line := range strings.Lines(told) {
		reason, isFromThere := strings.CutPrefix(line, fromThere)
		reason = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(reason), "error:"))
		if !isFromThere || reason == "" {
			continue
		}
		if len(reason) > longestReason {
			reason = strings.ToValidUTF8(reason[:longestReason], "")
		}
		return reason
	}
	return ""
}
