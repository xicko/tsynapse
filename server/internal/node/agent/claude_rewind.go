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

	"github.com/google/uuid"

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
	look, err := claudeLook(ctx, wanted)
	return look.obstacle, err
}

func claudeLook(ctx context.Context, wanted rewindWish) (claudeReach, error) {
	home, err := conversationHome(claudeName)
	if err != nil {
		return claudeReach{}, err
	}
	projects, err := os.OpenRoot(filepath.Join(home, "projects"))
	if errors.Is(err, fs.ErrNotExist) {
		return claudeReach{obstacle: nodelink.RewindObstacleGone}, nil
	}
	if err != nil {
		return claudeReach{}, err
	}
	defer func() { _ = projects.Close() }()
	kept, err := fs.Glob(projects.FS(), "*/"+wanted.conversation+".jsonl")
	if err != nil || len(kept) == 0 {
		return claudeReach{obstacle: nodelink.RewindObstacleGone}, err
	}
	file, err := projects.Open(kept[0])
	if err != nil {
		return claudeReach{}, err
	}
	defer func() { _ = file.Close() }()
	return claudeReaches(ctx, file, wanted.target())
}

type claudeReach struct {
	obstacle    string
	hasNewGoal  bool
	pursuesGoal bool
}

func claudeReaches(ctx context.Context, conversation io.Reader, target string) (reach claudeReach, err error) {
	named := []byte(`"uuid":"` + target + `"`)
	reach.obstacle = nodelink.RewindObstacleGone
	lines := bufio.NewReaderSize(conversation, claudeReadAhead)
	for {
		line, err := lines.ReadBytes('\n')
		if goal, isGoal := claudeGoalIn(line); isGoal {
			reach.pursuesGoal = goal.isActive()
			reach.hasNewGoal = reach.hasNewGoal || goal.begins()
		}
		switch {
		case bytes.Contains(line, named):
			reach.obstacle = ""
			reach.hasNewGoal = reach.hasNewGoal && bytes.Contains(line, claudeGoalCommand)
		case reach.obstacle == "" && bytes.Contains(line, claudeShortened):
			return claudeReach{obstacle: nodelink.RewindObstacleShortened}, nil
		case reach.obstacle != "" && bytes.Contains(line, claudeGoalCommand):
			reach.hasNewGoal = false
		}
		if errors.Is(err, io.EOF) {
			return reach, nil
		}
		if err := errors.Join(err, ctx.Err()); err != nil {
			return claudeReach{}, fmt.Errorf("read a conversation: %w", err)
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
	if err != nil || !done.isDone(wanted) {
		return done, err
	}
	return done, claudeForgets(ctx, wanted)
}

func claudeForgets(ctx context.Context, wanted rewindWish) error {
	look, err := claudeLook(ctx, wanted)
	if err != nil || !look.hasNewGoal || !look.pursuesGoal {
		return err
	}
	visiting := visit{
		program: wanted.program, folder: wanted.folder, patience: probeTimeout, leaves: leavePatience, variables: claudeAsideVariables,
		arguments: append(append([]string{}, claudeClearsGoal...), "--resume", wanted.conversation),
	}
	return visiting.make(ctx, func(asked probe) error {
		said := claudeInput{Type: "user", UUID: uuid.NewString(), Message: claudeMessage{Role: "user", Content: goalClear}}
		if err := asked.write.Encode(said); err != nil {
			return fmt.Errorf("remove the goal of the conversation: %w", err)
		}
		_, err := asked.claudeAnswer()
		return err
	})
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
