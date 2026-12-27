package agents

import (
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (b *bench) saves(body map[string]any, status int) (saved SavedArtifact) {
	b.t.Helper()
	response := b.phone.Post("/agent-artifacts/files", body)
	if response.Code != status {
		b.t.Fatalf("saving %v answered with %d, want %d: %s", body, response.Code, status, response.Body)
	}
	if status == http.StatusOK {
		saved = coretest.Decode[SavedArtifact](b.t, response.Body.Bytes())
	}
	return saved
}

func (b *bench) wantAudited(target string, outcomes ...core.Outcome) {
	b.t.Helper()
	var got []core.Outcome
	for _, entry := range b.fixture.Audit.Entries() {
		if entry.Action == saveAction && entry.Target == target {
			got = append(got, entry.Outcome)
		}
	}
	if len(got) != len(outcomes) {
		b.t.Fatalf("the audit log has %v, want %v", got, outcomes)
	}
	for index, outcome := range outcomes {
		if got[index] != outcome {
			b.t.Fatalf("the audit log has %v, want %v", got, outcomes)
		}
	}
}

func TestWhatTheHubHasGoesToFilesWithoutTheComputer(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	session := b.startAt(workshop, "/work/shop")
	b.deliver(session.ID, state(1, 1, stateWorking))
	page, picture := b.sentBy(workshop, []byte(planPage)), b.sentBy(workshop, pictureOf(t, 2, 2))
	b.shows(workshop, session, nodelink.AgentPageShown{AttachmentID: page})
	b.showsPicture(session, nodelink.AgentPictureShown{Text: "The cart in the dark.", AttachmentID: picture})
	left := b.wantLeft(session.ID, "picture The cart in the dark. new", "page The plan new")

	if saved := b.saves(map[string]any{"id": left[1].ID}, http.StatusOK); saved != (SavedArtifact{State: savedState, Name: "The plan.html", FileID: page}) {
		t.Fatalf("the page was saved as %+v", saved)
	}
	if again := b.saves(map[string]any{"contentId": page}, http.StatusOK); again != (SavedArtifact{State: existingState, Name: "The plan.html", FileID: page}) {
		t.Fatalf("the second time it is %+v", again)
	}
	if saved := b.saves(map[string]any{"contentId": picture}, http.StatusOK); saved.Name != "The cart in the dark.png" {
		t.Fatalf("the picture was saved as %+v", saved)
	}
	copies := b.fixture.Files.Copies()
	if len(copies) != 2 || copies[0].DeviceID != workshop || copies[0].ProjectName != "shop" || !strings.HasPrefix(copies[0].MediaType, "text/html") || copies[1].MediaType != "image/png" {
		t.Fatalf("Files got %+v", copies)
	}
	b.wantLeft(session.ID, "picture The cart in the dark. new", "page The plan new")
	b.wantAudited(session.ID, core.Succeeded, core.Succeeded, core.Succeeded)

	for _, unknown := range []map[string]any{{"id": uuid.NewString()}, {"contentId": uuid.NewString()}} {
		b.saves(unknown, http.StatusNotFound)
	}
	for _, unclear := range []map[string]any{{}, {"id": left[0].ID, "contentId": picture}} {
		b.saves(unclear, http.StatusUnprocessableEntity)
	}
}

func TestWhatIsOnlyNamedComesFromItsComputerOnce(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	session := b.startOne()
	b.deliver(session.ID, state(1, 1, stateWorking), naming(2, named(notesPath, "The plan", "first")))
	left := b.wantLeft(session.ID, "document The plan new")[0]
	b.answerWith(nodelink.MethodAgentPage, nil, nodelink.ErrDisconnected)
	b.saves(map[string]any{"id": left.ID}, http.StatusServiceUnavailable)
	if copies := b.fixture.Files.Copies(); len(copies) != 0 {
		t.Fatalf("a computer that is away left %+v in Files", copies)
	}
	first := b.sentBy(workshop, []byte("first"))
	asked := b.answerWith(nodelink.MethodAgentPage, nodelink.AgentPageFound{AttachmentID: first, Path: notesPath}, nil)
	for range 2 {
		if saved := b.saves(map[string]any{"id": left.ID}, http.StatusOK); saved.FileID != first || saved.Name != "The plan.md" || saved.Kept {
			t.Fatalf("the document was saved as %+v", saved)
		}
	}
	if len(*asked) != 1 {
		t.Fatalf("the computer was asked %d times", len(*asked))
	}
	b.wantAudited(session.ID, core.Failed, core.Succeeded, core.Succeeded)

	b.stars(left.ID, true)
	b.deliver(session.ID, naming(3, named(notesPath, "The plan", "second")))
	newer := b.wantLeft(session.ID, "document The plan new")[0]
	b.answerWith(nodelink.MethodAgentPage, nil, nodelink.ErrDisconnected)
	if saved := b.saves(map[string]any{"id": newer.ID}, http.StatusOK); saved.FileID != first || !saved.Kept {
		t.Fatalf("the older version was saved as %+v", saved)
	}
}

func TestASentFileIsFoundInFilesOrComesFromItsComputer(t *testing.T) {
	t.Parallel()
	b, _ := newDeviceBench(t)
	b.use(workshop, b.manager, nodelink.DeviceSend, nodelink.DeviceSendAsk{Device: "phone", Path: "out/report.pdf", SizeBytes: 10})
	left := map[string]any{"id": b.wantLeft(b.manager.ID, "file report.pdf new")[0].ID}
	asked := b.answerWith(nodelink.MethodAgentFile, nodelink.AgentFileGiven{Name: "report.pdf", SizeBytes: 10}, nil)
	if saved := b.saves(left, http.StatusOK); saved != (SavedArtifact{State: comingState, Name: "report.pdf"}) {
		t.Fatalf("the file was saved as %+v", saved)
	}
	if want := (nodelink.AgentFileWanted{Directory: b.manager.Directory, Path: "out/report.pdf", KnownBytes: 10}); len(*asked) != 1 || !reflect.DeepEqual((*asked)[0], want) {
		t.Fatalf("the computer was asked for %+v, want %+v", *asked, want)
	}
	b.answerWith(nodelink.MethodAgentFile, nodelink.AgentFileGiven{Name: "report.pdf", SizeBytes: 11}, nil)
	if saved := b.saves(left, http.StatusOK); saved != (SavedArtifact{State: comingState, Name: "report.pdf", Changed: true}) {
		t.Fatalf("a file that changed since was saved as %+v", saved)
	}
	for failure, status := range map[error]int{
		nodelink.Errorf(nodelink.CodeUnknownMethod, "agent.file is not supported here"):            http.StatusConflict,
		nodelink.Errorf(nodelink.CodeNotFound, "the file is no longer in the folder of the agent"): http.StatusNotFound,
		nodelink.ErrDisconnected: http.StatusServiceUnavailable,
	} {
		b.answerWith(nodelink.MethodAgentFile, nil, failure)
		b.saves(left, status)
	}
}

func TestAFileInFilesCountsOnlyWithTheSameContent(t *testing.T) {
	t.Parallel()
	b, _ := newDeviceBench(t)
	b.use(workshop, b.manager, nodelink.DeviceSend, nodelink.DeviceSendAsk{Device: "phone", Path: "status.txt", SizeBytes: 10})
	left := map[string]any{"id": b.wantLeft(b.manager.ID, "file status.txt new")[0].ID}
	newer, older := core.StoredFile{ID: uuid.New(), Name: "status.txt", SHA256: "bb", WasThere: true}, core.StoredFile{ID: uuid.New(), Name: "status.txt", SHA256: "aa", WasThere: true}
	sent := core.SentFile{DeviceID: workshop, Name: "status.txt", SizeBytes: 10}
	b.fixture.Files.Sent = map[core.SentFile][]core.StoredFile{sent: {newer, older}}

	asked := b.answerWith(nodelink.MethodAgentFile, nodelink.AgentFileGiven{Name: "status.txt", SizeBytes: 10}, nil)
	if saved := b.saves(left, http.StatusOK); saved != (SavedArtifact{State: comingState, Name: "status.txt"}) {
		t.Fatalf("other content of the same size was saved as %+v", saved)
	}
	if want := (nodelink.AgentFileWanted{Directory: b.manager.Directory, Path: "status.txt", KnownBytes: 10, KnownSha256: []string{"bb", "aa"}}); len(*asked) != 1 || !reflect.DeepEqual((*asked)[0], want) {
		t.Fatalf("the computer was asked for %+v, want %+v", *asked, want)
	}
	b.answerWith(nodelink.MethodAgentFile, nodelink.AgentFileGiven{Name: "status.txt", SizeBytes: 10, KnownSha256: "aa"}, nil)
	if saved := b.saves(left, http.StatusOK); saved != (SavedArtifact{State: existingState, Name: "status.txt", FileID: older.ID.String()}) {
		t.Fatalf("the same content was saved as %+v", saved)
	}
	for _, failure := range []error{nodelink.ErrDisconnected, nodelink.Errorf(nodelink.CodeNotFound, "gone"), nodelink.Errorf(nodelink.CodeUnknownMethod, "older")} {
		b.answerWith(nodelink.MethodAgentFile, nil, failure)
		if saved := b.saves(left, http.StatusOK); saved != (SavedArtifact{State: existingState, Name: "status.txt", FileID: newer.ID.String(), Kept: true}) {
			t.Fatalf("after %v the file was saved as %+v", failure, saved)
		}
	}
}

func TestAFolderInFilesDoesNotPassForAFile(t *testing.T) {
	t.Parallel()
	b, _ := newDeviceBench(t)
	b.use(workshop, b.manager, nodelink.DeviceSend, nodelink.DeviceSendAsk{Device: "phone", Path: "status", SizeBytes: 10})
	left := map[string]any{"id": b.wantLeft(b.manager.ID, "file status new")[0].ID}
	folder, file := core.StoredFile{ID: uuid.New(), Name: "status", WasThere: true, IsGroup: true}, core.StoredFile{ID: uuid.New(), Name: "status", SHA256: "aa", WasThere: true}
	coming := SavedArtifact{State: comingState, Name: "status"}
	theFile := SavedArtifact{State: existingState, Name: "status", FileID: file.ID.String()}
	fileUnseen, folderUnseen := theFile, SavedArtifact{State: existingState, Name: "status", GroupID: folder.ID.String(), Kept: true}
	fileUnseen.Kept = true
	other, same := nodelink.AgentFileGiven{Name: "status", SizeBytes: 10}, nodelink.AgentFileGiven{Name: "status", SizeBytes: 10, KnownSha256: "aa"}
	noFile := nodelink.Errorf(nodelink.CodeInvalid, "status was not sent, because it is a folder")

	for name, one := range map[string]struct {
		inFiles []core.StoredFile
		given   any
		failure error
		want    SavedArtifact
	}{
		"a file beside a folder that Files has":     {[]core.StoredFile{folder}, other, nil, coming},
		"a file that Files has behind the folder":   {[]core.StoredFile{folder, file}, same, nil, theFile},
		"a folder that Files has":                   {[]core.StoredFile{folder}, nil, noFile, folderUnseen},
		"a folder that Files has behind a file":     {[]core.StoredFile{file, folder}, nil, noFile, folderUnseen},
		"a folder of a computer that is away":       {[]core.StoredFile{folder}, nil, nodelink.ErrDisconnected, folderUnseen},
		"a file or a folder of a computer far away": {[]core.StoredFile{folder, file}, nil, nodelink.ErrDisconnected, fileUnseen},
	} {
		b.fixture.Files.Sent = map[core.SentFile][]core.StoredFile{{DeviceID: workshop, Name: "status", SizeBytes: 10}: one.inFiles}
		b.answerWith(nodelink.MethodAgentFile, one.given, one.failure)
		if saved := b.saves(left, http.StatusOK); saved != one.want {
			t.Errorf("%s was saved as %+v, want %+v", name, saved, one.want)
		}
	}
}

func TestAFileThatWindowsSentIsFoundInFiles(t *testing.T) {
	t.Parallel()
	b, _ := newDeviceBench(t)
	b.use(workshop, b.manager, nodelink.DeviceSend, nodelink.DeviceSendAsk{Device: "phone", Path: `out\report.pdf`, SizeBytes: 10})
	left := map[string]any{"id": b.wantLeft(b.manager.ID, "file report.pdf new")[0].ID}
	file := core.StoredFile{ID: uuid.New(), Name: "report.pdf", SHA256: "aa", WasThere: true}
	b.fixture.Files.Sent = map[core.SentFile][]core.StoredFile{{DeviceID: workshop, Name: "report.pdf", SizeBytes: 10}: {file}}
	b.answerWith(nodelink.MethodAgentFile, nodelink.AgentFileGiven{Name: "report.pdf", SizeBytes: 10, KnownSha256: "aa"}, nil)
	if saved := b.saves(left, http.StatusOK); saved.State != existingState || saved.FileID != file.ID.String() {
		t.Fatalf("a file that Files has was saved as %+v", saved)
	}
}

func TestANameInFilesIsShortAndHasOneEnding(t *testing.T) {
	t.Parallel()
	long := strings.TrimSpace(strings.Repeat("word ", 40))
	for _, one := range []struct{ title, name, mediaType, want string }{
		{"The plan", "The plan.html", "text/html; charset=utf-8", "The plan.html"},
		{"Version 1.2", "Version 1.2.md", "text/markdown", "Version 1.2.md"},
		{"chart.PNG", "chart.PNG", "image/png", "chart.png"},
		{"photo.jpeg", "photo.jpeg", "image/jpeg", "photo.jpg"},
		{"It is done…", "shot", "image/webp", "It is done.webp"},
		{"...", "page.html", "text/html", "page.html"},
		{long, "x.md", "text/markdown", strings.TrimSpace(strings.Repeat("word ", 16)) + ".md"},
	} {
		if got := nameInFiles(one.title, store.AgentAttachment{Name: one.name, MediaType: one.mediaType}); got != one.want {
			t.Errorf("%q becomes %q, want %q", one.title, got, one.want)
		}
	}
}
