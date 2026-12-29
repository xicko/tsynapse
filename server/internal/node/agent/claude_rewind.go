package agent

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	claudeWithRewind = "2.1.357"

	claudeGone      = "target_not_found"
	claudeElsewhere = "open_elsewhere"
	claudeReadAhead = 256 << 10
)

var (
	claudeShortened = []byte(`"subtype":"compact_boundary"`)

	claudeRewinds = []string{
		"--print", "--verbose",
		"--input-format", "stream-json",
		"--output-format", "stream-json",
		"--tools", "",
		"--disallowedTools", "mcp__*",
		"--strict-mcp-config",
		"--setting-sources", "",
		"--settings", `{"disableAllHooks":true,"disableArtifact":true}`,
		"--disable-slash-commands",
	}
)

func (claude) rewindsWith(version string) bool {
	return compareVersions(version, claudeWithRewind) >= 0
}

func (claude) reaches(ctx context.Context, wanted rewindWish) (obstacle string, err error) {
	home, err := conversationHome(claudeName)
	if err != nil {
		return "", err
	}
	projects, err := os.OpenRoot(filepath.Join(home, "projects"))
	if errors.Is(err, fs.ErrNotExist) {
		return nodelink.RewindObstacleGone, nil
	}
	if err != nil {
		return "", err
	}
	defer func() { _ = projects.Close() }()
	kept, err := fs.Glob(projects.FS(), "*/"+wanted.conversation+".jsonl")
	if err != nil || len(kept) == 0 {
		return nodelink.RewindObstacleGone, err
	}
	file, err := projects.Open(kept[0])
	if err != nil {
		return "", err
	}
	defer func() { _ = file.Close() }()
	return claudeReach(ctx, file, wanted.target())
}

func claudeReach(ctx context.Context, conversation io.Reader, target string) (obstacle string, err error) {
	named := []byte(`"uuid":"` + target + `"`)
	obstacle = nodelink.RewindObstacleGone
	lines := bufio.NewReaderSize(conversation, claudeReadAhead)
	for {
		line, err := lines.ReadBytes('\n')
		switch {
		case bytes.Contains(line, named):
			obstacle = ""
		case obstacle == "" && bytes.Contains(line, claudeShortened):
			return nodelink.RewindObstacleShortened, nil
		}
		if errors.Is(err, io.EOF) {
			return obstacle, nil
		}
		if err := errors.Join(err, ctx.Err()); err != nil {
			return "", fmt.Errorf("read a conversation: %w", err)
		}
	}
}

func (claude) rewind(ctx context.Context, wanted rewindWish) (done rewound, err error) {
	visiting := visit{
		program: wanted.program, folder: wanted.folder, patience: rewindPatience, leaves: leavePatience, variables: claudeAsideVariables,
		arguments: append(append([]string{}, claudeRewinds...), "--resume", wanted.conversation),
	}
	err = visiting.make(ctx, func(asked probe) error {
		done, err = asked.rewindClaude(wanted)
		return err
	})
	return done, err
}

func (p probe) rewindClaude(wanted rewindWish) (rewound, error) {
	var done rewound
	hasMoved := false
	for index, message := range wanted.messages {
		var told struct {
			IsRewound bool   `json:"rewound"`
			Reason    string `json:"reason"`
		}
		request := map[string]any{"subtype": "rewind_conversation", "target_message_uuid": message}
		if err := p.control(request, &told); err != nil {
			return done, err
		}
		isLast := index == len(wanted.messages)-1
		switch {
		case told.IsRewound:
			hasMoved = true
		case told.Reason == claudeElsewhere && !hasMoved:
			return rewound{obstacle: nodelink.RewindObstacleElsewhere}, nil
		case told.Reason != claudeGone || isLast && hasMoved:
			return done, fmt.Errorf("claude did not go back to message %d of %d: %s", index+1, len(wanted.messages), told.Reason)
		case !isLast:
			continue
		}
		done.removed = index + 1
	}
	return done, nil
}
