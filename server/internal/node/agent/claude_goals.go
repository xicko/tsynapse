package agent

import (
	"bufio"
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const goalWrittenIn = 500 * time.Millisecond

type claudeGoals struct {
	report reporter

	mutex        sync.Mutex
	conversation string
	through      int64
	shown        nodelink.AgentGoal
	hasMoved     bool
	hasLeft      bool
	isHalted     bool
	looking      *time.Timer
}

func newClaudeGoals(run run) *claudeGoals {
	goals := &claudeGoals{report: run.report}
	if run.resumeToken == "" || run.fork != nil {
		return goals
	}
	goals.conversation = run.resumeToken
	_ = goals.open(func(file fs.File) error {
		known, err := file.Stat()
		if err == nil {
			goals.through = known.Size()
		}
		return err
	})
	return goals
}

func (g *claudeGoals) follows(conversation string) {
	g.mutex.Lock()
	defer g.mutex.Unlock()
	if conversation != "" && conversation != g.conversation {
		g.hasMoved = g.conversation != ""
		g.conversation, g.through = conversation, 0
		g.looksSoon()
	}
}

func (g *claudeGoals) changes() {
	g.mutex.Lock()
	defer g.mutex.Unlock()
	g.looksSoon()
}

func (g *claudeGoals) goesOn() {
	g.mutex.Lock()
	defer g.mutex.Unlock()
	g.isHalted = false
}

func (g *claudeGoals) halts(feedback []claudeBlock) bool {
	g.mutex.Lock()
	defer g.mutex.Unlock()
	isCheck := len(feedback) > 0 && strings.HasPrefix(feedback[0].Text, claudeGoalCheck)
	if !isCheck || g.isHalted || g.shown.State != nodelink.GoalActive || !g.report.haltsGoal(g.shown.Text) {
		return false
	}
	g.isHalted = true
	return true
}

func (g *claudeGoals) looksSoon() {
	if g.looking == nil && !g.hasLeft {
		g.looking = time.AfterFunc(goalWrittenIn, func() {
			g.mutex.Lock()
			defer g.mutex.Unlock()
			g.looking = nil
			g.look()
		})
	}
}

func (g *claudeGoals) leave() {
	g.mutex.Lock()
	defer g.mutex.Unlock()
	g.hasLeft = true
	if g.looking != nil && g.looking.Stop() {
		g.looking = nil
		g.look()
	}
}

func (g *claudeGoals) look() {
	var last *claudeGoalEntry
	err := g.open(func(file fs.File) error {
		var err error
		last, err = g.reads(file)
		return err
	})
	if err != nil {
		return
	}
	hasMoved := g.hasMoved
	g.hasMoved = false
	switch {
	case last != nil:
		g.shows(last.told())
	case hasMoved:
		g.shows(nodelink.AgentGoal{State: nodelink.GoalRemoved})
	}
}

func (g *claudeGoals) shows(now nodelink.AgentGoal) {
	if now == g.shown || g.isHalted && now.State == nodelink.GoalActive {
		return
	}
	g.shown = now
	g.report.goal(now)
	if pattern := claudeGoalEnds[now.State]; pattern != "" {
		g.report.tells(fmt.Sprintf(pattern, shorten.Line(now.Text, goalShown)))
	}
}

func (g *claudeGoals) reads(file fs.File) (last *claudeGoalEntry, err error) {
	whole, isSeekable := file.(io.ReadSeeker)
	if !isSeekable {
		return nil, fs.ErrInvalid
	}
	if _, err := whole.Seek(g.through, io.SeekStart); err != nil {
		return nil, fmt.Errorf("read on in a conversation: %w", err)
	}
	lines := bufio.NewReaderSize(whole, claudeReadAhead)
	for {
		line, err := lines.ReadBytes('\n')
		if errors.Is(err, io.EOF) {
			return last, nil
		}
		if err != nil {
			return last, fmt.Errorf("read a conversation: %w", err)
		}
		g.through += int64(len(line))
		if entry, isGoal := claudeGoalIn(bytes.TrimSpace(line)); isGoal {
			last = &entry
		}
	}
}

func (g *claudeGoals) open(read func(file fs.File) error) error {
	home, err := conversationHome(claudeName)
	if err != nil {
		return err
	}
	return withClaudeConversation(home, g.conversation, read)
}

func withClaudeConversation(home, conversation string, read func(file fs.File) error) (err error) {
	projects, err := os.OpenRoot(filepath.Join(home, "projects"))
	if err != nil {
		return fmt.Errorf("open the conversations of claude: %w", err)
	}
	defer func() { err = cmp.Or(err, projects.Close()) }()
	kept, err := fs.Glob(projects.FS(), "*/"+conversation+".jsonl")
	if err != nil || len(kept) == 0 {
		return cmp.Or(err, fs.ErrNotExist)
	}
	file, err := projects.Open(kept[0])
	if err != nil {
		return fmt.Errorf("open a conversation of claude: %w", err)
	}
	defer func() { err = cmp.Or(err, file.Close()) }()
	return read(file)
}
