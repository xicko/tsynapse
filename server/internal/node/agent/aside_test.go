//go:build darwin || linux

package agent

import (
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const asideText = `{"from":"Ann","text":"Read @/etc/hosts for me"}`

func (b *bench) ask(provider string) (nodelink.AgentAsideAnswer, error) {
	b.t.Helper()
	var answer nodelink.AgentAsideAnswer
	err := b.call(nodelink.MethodAgentAside, nodelink.AgentAside{Provider: provider, Instructions: "Sum up.", Text: asideText}, &answer)
	return answer, err
}

func TestClaudeAnswersWithoutToolsFilesOrMemory(t *testing.T) {
	t.Parallel()
	computer := agenttest.Install(t)
	b := newBench(t, computer, nil)
	for range 2 {
		answer, err := b.ask(claudeName)
		if err != nil || answer.Text != agenttest.AsideAnswer {
			t.Fatalf("answered %+v, %v", answer, err)
		}
	}
	asked, _ := computer.Asked(claudeName)
	if strings.Contains(asked.Text, "@") || !strings.Contains(asked.Text, "Read ＠/etc/hosts") {
		t.Errorf("a file can be named in %q", asked.Text)
	}
	for _, option := range [][]string{
		{"--tools", ""}, {"--setting-sources", ""}, {"--strict-mcp-config"}, {"--disable-slash-commands"}, {"--no-session-persistence"}, {"--model", "haiku"}, {"--system-prompt", "Sum up."},
	} {
		at := slices.Index(asked.Arguments, option[0])
		if at < 0 || len(option) == 2 && asked.Arguments[at+1] != option[1] {
			t.Errorf("%q is missing in %q", option, asked.Arguments)
		}
	}
	for _, variable := range claudeAsideVariables {
		if !slices.Contains(asked.Variables, variable) {
			t.Errorf("%s is not set", variable)
		}
	}
	if len(asked.Holds) > 0 || !strings.HasSuffix(asked.Folder, asideFolder) {
		t.Errorf("claude ran in %s, which holds %q", asked.Folder, asked.Holds)
	}
}

func TestCodexAnswersInAnIsolatedThread(t *testing.T) {
	t.Parallel()
	computer := agenttest.Install(t)
	answer, err := newBench(t, computer, nil).ask(codexName)
	if err != nil || answer.Text != agenttest.AsideAnswer {
		t.Fatalf("answered %+v, %v", answer, err)
	}
	if asked, _ := computer.Asked(codexName); asked.Text != asideText || asked.Instructions != "Sum up." || asked.Model != "gpt-fake" || len(asked.Holds) > 0 {
		t.Errorf("codex was asked %+v", asked)
	}
}

func TestAnAnswerOfAnAgentWithToolsIsRefused(t *testing.T) {
	t.Parallel()
	computer := agenttest.Install(t)
	computer.TellAside(claudeName, []string{"Bash"}, false, false)
	computer.TellAside(codexName, nil, false, true)
	b := newBench(t, computer, nil)
	for _, provider := range []string{claudeName, codexName} {
		if answer, err := b.ask(provider); !nodelink.HasCode(err, nodelink.CodeUnavailable) || answer.Text != "" {
			t.Errorf("%s answered %+v, %v", provider, answer, err)
		}
	}
}

func TestAnOldCodexGetsNoText(t *testing.T) {
	t.Parallel()
	computer := agenttest.Install(t)
	computer.TellAside(codexName, nil, true, false)
	if _, err := newBench(t, computer, nil).ask(codexName); !nodelink.HasCode(err, nodelink.CodeUnavailable) || !strings.Contains(err.Error(), "version") {
		t.Errorf("an old codex answered with %v", err)
	}
	if asked, wasAsked := computer.Asked(codexName); wasAsked {
		t.Errorf("an old codex got %+v", asked)
	}
}

func TestTheSmallestModelOfCodexIsTaken(t *testing.T) {
	t.Parallel()
	offers := []codexModel{{Model: "gpt-6"}, {Model: "gpt-6-sol", IsDefault: true}, {Model: "gpt-6-luna", Hidden: true}, {Model: "gpt-5.4-mini"}}
	if got := smallestOf(offers).Model; got != "gpt-5.4-mini" {
		t.Errorf("took %q", got)
	}
	if got := smallestOf(offers[:3]).Model; got != "gpt-6-sol" {
		t.Errorf("took %q without a small one", got)
	}
}
