package devicetools

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type otherComputer struct {
	asked  []nodelink.TerminalRun
	tries  error
	answer nodelink.TerminalRan
	ends   error
}

func (o *otherComputer) run(nodeID string, parameters any) (any, error) {
	request, _ := parameters.(nodelink.TerminalRun)
	if nodeID != "n2" {
		return nil, errors.New("another computer")
	}
	if request.OnlyTry {
		return nodelink.TerminalRan{Folder: "/home/ada/shop"}, o.tries
	}
	o.asked = append(o.asked, request)
	return o.answer, o.ends
}

func running(t *testing.T) (*tailnet, *Service, *otherComputer) {
	t.Helper()
	known, service := newTailnet()
	other := &otherComputer{answer: nodelink.TerminalRan{Folder: "/home/ada/shop", Output: "ok\n", Milliseconds: 1234}}
	service.nodes = &coretest.Nodes{Handlers: map[string]coretest.NodeHandler{nodelink.MethodTerminalRun: other.run}}
	known.Items[1].Online = true
	return known, service, other
}

func toRun(wanted nodelink.DeviceRunAsk, approved *nodelink.AgentCrewQuestion) core.DeviceAsk {
	arguments, _ := json.Marshal(wanted)
	return core.DeviceAsk{NodeID: "n1", Tool: nodelink.DeviceRun, Arguments: arguments, Approved: approved}
}

func TestACommandRunsOnlyAfterAYesForIt(t *testing.T) {
	t.Parallel()
	for _, use := range []string{core.AgentsAsk, core.AgentsAllow} {
		known, service, other := running(t)
		known.Items[1].AgentUse = use
		wanted := nodelink.DeviceRunAsk{Device: "attic", Folder: "shop", Command: []string{"make", "all\nfolder: /"}, Seconds: 30}
		want := nodelink.AgentCrewQuestion{
			Title: "Run a command on another computer", Repeatable: true,
			Text: "computer: attic \"Attic\\n- desk\" (windows)\nfolder: /home/ada/shop\ncommand: make \"all\\nfolder: /\"",
		}
		asked, err := service.Use(t.Context(), toRun(wanted, nil))
		if err != nil || asked.Question == nil || *asked.Question != want || len(other.asked) != 0 {
			t.Fatalf("%s: the owner is asked %+v, %v, want %+v", use, asked.Question, err, want)
		}
		another := nodelink.AgentCrewQuestion{Title: want.Title, Text: strings.Replace(want.Text, "make", "rm", 1), Repeatable: true}
		if asked, err := service.Use(t.Context(), toRun(wanted, &another)); err != nil || asked.Question == nil || len(other.asked) != 0 {
			t.Fatalf("%s: a yes for another command counts: %+v, %v", use, asked, err)
		}
		if entries := recorded(service); len(entries) != 0 {
			t.Fatalf("%s: recorded before a yes: %+v", use, entries)
		}
		fromOlder := want
		fromOlder.Repeatable = false
		done, err := service.Use(t.Context(), toRun(wanted, &fromOlder))
		if err != nil || done.Text != "Ended on attic with exit code 0 after 1.2s. It printed:\n\nok\n" {
			t.Fatalf("%s: after the yes: %+v, %v", use, done, err)
		}
		if ran := other.asked; len(ran) != 1 || ran[0].Folder != "/home/ada/shop" || !slices.Equal(ran[0].Command, wanted.Command) || ran[0].Seconds != 30 {
			t.Fatalf("%s: ran %+v", use, ran)
		}
		if entries := recorded(service); !slices.Equal(entries, []coretest.AuditEntry{{Action: "agent.device.run_command", Target: "n2", Outcome: core.Succeeded}}) {
			t.Fatalf("%s: recorded %+v", use, entries)
		}
	}
}

func TestTheOwnerIsNotAskedForACommandThatCannotRun(t *testing.T) {
	t.Parallel()
	command := []string{"make"}
	for name, test := range map[string]struct {
		wanted nodelink.DeviceRunAsk
		tries  error
		want   string
	}{
		"no command":        {nodelink.DeviceRunAsk{Device: "attic"}, nil, errNoCommand.Error()},
		"a negative time":   {nodelink.DeviceRunAsk{Device: "attic", Command: command, Seconds: -1}, nil, errNoCommand.Error()},
		"a long command":    {nodelink.DeviceRunAsk{Device: "attic", Command: []string{"echo", strings.Repeat("a", longestCommand)}}, nil, errLongCommand.Error()},
		"its own computer":  {nodelink.DeviceRunAsk{Device: "desk", Command: command}, nil, errRunItHere.Error()},
		"a computer off":    {nodelink.DeviceRunAsk{Device: "server", Command: command}, nil, "server is off."},
		"a phone":           {nodelink.DeviceRunAsk{Device: "phone", Command: command}, nil, "No command can run on phone."},
		"never":             {nodelink.DeviceRunAsk{Device: "diary", Command: command}, nil, errUnknownDevice.Error()},
		"of another person": {nodelink.DeviceRunAsk{Device: "guest", Command: command}, nil, errUnknownDevice.Error()},
		"an older version":  {nodelink.DeviceRunAsk{Device: "attic", Command: command}, nodelink.Errorf(nodelink.CodeUnknownMethod, "not here"), "too old to run a command"},
		"no such folder":    {nodelink.DeviceRunAsk{Device: "attic", Command: command}, nodelink.Errorf(nodelink.CodeInvalid, "the directory does not exist on this computer"), "This cannot run on attic."},
		"a broken link":     {nodelink.DeviceRunAsk{Device: "attic", Command: command}, nodelink.ErrDisconnected, "does not answer now"},
	} {
		_, service, other := running(t)
		other.tries = test.tries
		answer, err := service.Use(t.Context(), toRun(test.wanted, nil))
		var refusal core.AgentRefusalError
		if !errors.As(err, &refusal) || !strings.Contains(refusal.Error(), test.want) || answer.Question != nil || len(other.asked) != 0 {
			t.Errorf("%s: %+v, %v, want %q", name, answer, err, test.want)
		}
	}
}

func TestNobodyLearnsWhichFoldersExistBeforeTheOwnerIsAsked(t *testing.T) {
	t.Parallel()
	_, service, other := running(t)
	wanted := toRun(nodelink.DeviceRunAsk{Device: "attic", Folder: "private/client", Command: []string{"no-such-program"}}, nil)
	var answers []string
	for _, refused := range []error{
		nodelink.Errorf(nodelink.CodeInvalid, "the directory does not exist on this computer"),
		nodelink.Errorf(nodelink.CodeNotFound, "the program does not exist on this computer"),
		nodelink.Errorf(nodelink.CodeUnavailable, "this computer has no usable shell"),
	} {
		other.tries = refused
		_, err := service.Use(t.Context(), wanted)
		var refusal core.AgentRefusalError
		if !errors.As(err, &refusal) {
			t.Fatalf("%v: %v", refused, err)
		}
		answers = append(answers, refusal.Error())
	}
	if kinds := slices.Compact(slices.Clone(answers)); len(kinds) != 1 || strings.Contains(kinds[0], "private") {
		t.Fatalf("the answers tell what is there: %q", answers)
	}
}

func TestAnAgentHearsHowACommandEnded(t *testing.T) {
	t.Parallel()
	wanted := nodelink.DeviceRunAsk{Device: "attic", Command: []string{"make"}}
	for name, test := range map[string]struct {
		answer nodelink.TerminalRan
		want   string
	}{
		"nothing printed": {nodelink.TerminalRan{ExitCode: 2, Milliseconds: 61_000}, "Ended on attic with exit code 2 after 1m1s. It printed nothing."},
		"a long output":   {nodelink.TerminalRan{Output: "end", LeftOut: 2_100_000}, "Ended on attic with exit code 0 after 0s. This is the end of what it printed, without the 2.1 MB before it:\n\nend"},
		"too slow":        {nodelink.TerminalRan{TimedOut: true, ExitCode: -1, Output: "begun", Milliseconds: 120_000}, "Stopped on attic after 2m0s, because it took longer than it may. It printed:\n\nbegun"},
	} {
		_, service, other := running(t)
		other.answer = test.answer
		asked, err := service.Use(t.Context(), toRun(wanted, nil))
		if err != nil {
			t.Fatal(err)
		}
		if done, err := service.Use(t.Context(), toRun(wanted, asked.Question)); err != nil || done.Text != test.want {
			t.Errorf("%s: %q, %v, want %q", name, done.Text, err, test.want)
		}
	}
	_, service, other := running(t)
	other.ends = nodelink.ErrDisconnected
	asked, err := service.Use(t.Context(), toRun(wanted, nil))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.Use(t.Context(), toRun(wanted, asked.Question)); err == nil || !strings.Contains(err.Error(), "nobody knows how far it came") {
		t.Fatalf("a link that breaks: %v", err)
	}
}
