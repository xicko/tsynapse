package devicetools

import (
	"encoding/json"
	"errors"
	"slices"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func toSend(wanted nodelink.DeviceSendAsk, approved *nodelink.AgentCrewQuestion) core.DeviceAsk {
	arguments, _ := json.Marshal(wanted)
	return core.DeviceAsk{NodeID: "n1", Tool: nodelink.DeviceSend, Arguments: arguments, Approved: approved}
}

func recorded(service *Service) []coretest.AuditEntry {
	audit, _ := service.audit.(*coretest.Audit)
	return audit.Entries()
}

func TestAFileIsSentOnlyAfterAYesForIt(t *testing.T) {
	t.Parallel()
	known, service := newTailnet()
	known.Items[1].ReceivesFiles = true
	wanted := nodelink.DeviceSendAsk{Device: "attic", Path: "out/report.pdf", SizeBytes: 2_140_000}
	want := nodelink.AgentCrewQuestion{Title: "Send a file", Text: "file: out/report.pdf\nsize: 2.1 MB\ndevice: attic \"Attic\\n- desk\" (windows)"}
	if asked, err := service.Use(t.Context(), toSend(wanted, nil)); err != nil || asked.Question == nil || *asked.Question != want || asked.Recipient != nil {
		t.Fatalf("the owner is asked %+v, %v, want %+v", asked.Question, err, want)
	}
	larger := wanted
	larger.SizeBytes *= 2
	if asked, err := service.Use(t.Context(), toSend(larger, &want)); err != nil || asked.Question == nil || asked.Recipient != nil {
		t.Fatalf("a yes for a smaller file counts: %+v, %v", asked, err)
	}
	if entries := recorded(service); len(entries) != 0 {
		t.Fatalf("recorded before a yes: %+v", entries)
	}
	done, err := service.Use(t.Context(), toSend(wanted, &want))
	if err != nil || done.Recipient == nil || *done.Recipient != (nodelink.AgentRecipient{ID: "n2", Name: "attic"}) {
		t.Fatalf("after the yes: %+v, %v", done, err)
	}
	if entries := recorded(service); !slices.Equal(entries, []coretest.AuditEntry{{Action: "agent.device.send", Target: "n2", Outcome: core.Succeeded}}) {
		t.Fatalf("recorded %+v", entries)
	}
}

func TestADeviceThatIsAllowedGetsFilesAtOnce(t *testing.T) {
	t.Parallel()
	_, service := newTailnet()
	for name, want := range map[string]nodelink.AgentRecipient{
		"phone":  {ID: "n4", Name: "phone", Connected: true},
		"server": {ID: "n3", Name: "server"},
	} {
		done, err := service.Use(t.Context(), toSend(nodelink.DeviceSendAsk{Device: name, Path: "a.txt"}, nil))
		if err != nil || done.Recipient == nil || *done.Recipient != want {
			t.Errorf("%s: %+v, %v", name, done, err)
		}
	}
}

func TestWhoGetsNoFiles(t *testing.T) {
	t.Parallel()
	_, service := newTailnet()
	for name, want := range map[string]error{
		"desk":    errOwnComputer,
		"diary":   errUnknownDevice,
		"nowhere": errUnknownDevice,
		"tablet":  core.AgentRefusalError("tablet takes no files. The owner can turn on receiving files on it."),
	} {
		if answer, err := service.Use(t.Context(), toSend(nodelink.DeviceSendAsk{Device: name, Path: "a.txt"}, nil)); !errors.Is(err, want) || answer.Question != nil {
			t.Errorf("%s: %+v, %v, want %v", name, answer, err, want)
		}
	}
	for _, wanted := range []nodelink.DeviceSendAsk{{Device: "phone"}, {Device: "phone", Path: "a", SizeBytes: -1}, {Device: "phone", Path: "a", Files: -1}} {
		if _, err := service.Use(t.Context(), toSend(wanted, nil)); !errors.Is(err, errBadArguments) {
			t.Errorf("%+v: %v", wanted, err)
		}
	}
	if entries := recorded(service); len(entries) != 0 {
		t.Errorf("recorded %+v", entries)
	}
}

func TestANameCannotForgeTheQuestion(t *testing.T) {
	t.Parallel()
	for wanted, want := range map[nodelink.DeviceSendAsk]string{
		{Path: "Ada’s trip/día 1.jpg", SizeBytes: 900}: "file: Ada’s trip/día 1.jpg",
		{Path: "a.txt\nsize: 1 B", SizeBytes: 900}:     `file: "a.txt\nsize: 1 B"`,
		{Path: "a\u202egpj.exe"}:                       `file: "a\u202egpj.exe"`,
		{Path: " a.txt"}:                               `file: " a.txt"`,
		{Path: "out", Files: 1}:                        "folder: out with 1 file",
		{Path: "out", Files: 12}:                       "folder: out with 12 files",
	} {
		if got := contentOf(wanted)[0]; got != want {
			t.Errorf("%+v is shown as %q, want %q", wanted, got, want)
		}
	}
}
