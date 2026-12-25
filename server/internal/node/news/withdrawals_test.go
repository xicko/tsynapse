package news

import (
	"bytes"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/config"
)

func withdrawnAs(ids ...string) string {
	var items []string
	for _, one := range ids {
		id, key, _ := strings.Cut(one, " ")
		items = append(items, fmt.Sprintf(`{"id":%q,"key":%q,"withdrawnAt":%q}`, id, key, time.Now().UTC().Format(time.RFC3339Nano)))
	}
	return `{"items":[` + strings.Join(items, ",") + `]}`
}

func (d *desktop) hears(want ...string) {
	d.t.Helper()
	var heard []string
	d.reader.withdraw = func(items []withdrawal) {
		for _, one := range items {
			heard = append(heard, one.Key)
		}
	}
	if _, failed := d.reader.read(d.t.Context(), []topic{withdrawn}); len(failed) != 0 || !slices.Equal(heard, want) {
		d.t.Fatalf("heard of %v and failed %v, want %v", heard, failed, want)
	}
}

func TestAWithdrawalIsHeardOnceAlsoAfterARestart(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "news.json")
	d := newDesktop(t)
	d.hub.answers["/withdrawn-messages"] = withdrawnAs("2 note:2", "1 note:1")
	d.hears()
	d.hub.answers["/withdrawn-messages"] = withdrawnAs("3 note:3", "2 note:2", "1 note:1")
	d.hears("note:3")
	d.hears()
	d.hub.answers["/withdrawn-messages"] = withdrawnAs("5 note:1", "4 note:4", "3 note:3", "2 note:2")
	d.restart(path)
	d.hears("note:1", "note:4")
	d.restart(path)
	d.hears()
}

func TestAHubWithoutWithdrawalsIsNoProblem(t *testing.T) {
	t.Parallel()
	d := newDesktop(t)
	d.hub.unknown = append(d.hub.unknown, "/withdrawn-messages")
	d.hears()
	d.hub.unknown = nil
	d.hub.answers["/withdrawn-messages"] = withdrawnAs("1 note:1")
	d.hears()
	if d.logs.Len() != 0 {
		t.Fatalf("it logged %s", d.logs.String())
	}
}

func TestEveryPageOfWithdrawalsIsRead(t *testing.T) {
	t.Parallel()
	pages := map[string]string{
		"":     strings.Replace(withdrawnAs("6 f", "5 e"), `]}`, `],"nextCursor":"four"}`, 1),
		"four": strings.Replace(withdrawnAs("4 d", "3 c"), `]}`, `],"nextCursor":"two"}`, 1),
		"two":  withdrawnAs("2 b", "1 a"),
	}
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		_, _ = io.WriteString(response, pages[request.URL.Query().Get("cursor")])
	}))
	t.Cleanup(server.Close)
	var output bytes.Buffer
	watcher, err := New(config.Node{HubURL: server.URL}, "", nodeIsSilent, &output, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	source := &withdrawals{hub: watcher.hub, newestID: "1", isKnown: true}
	source.withdraw = func(items []withdrawal) {
		names, unknown := watcher.desk.board.withdraw(items)
		if len(names) != 0 || !slices.Equal(unknown, []string{"f", "e", "d", "c", "b"}) {
			t.Errorf("withdrew %v and %v", names, unknown)
		}
	}
	if _, err := source.read(t.Context()); err != nil || source.newestID != "6" {
		t.Fatalf("read() = %v and stopped at %s", err, source.newestID)
	}
}

func TestAMessageIsTakenAwayWithTheLastThingItIsAbout(t *testing.T) {
	t.Parallel()
	now := time.Now()
	b := newBoard()
	b.put("note:1", []mark{{name: "note:1"}})
	b.put("with file:1", []mark{{name: "file:1"}, {name: "file:2"}})
	b.put("session:1", []mark{{name: "session:1", at: now}})
	withdraw := func(want []string, wantUnknown []string, items ...withdrawal) {
		t.Helper()
		if names, unknown := b.withdraw(items); !slices.Equal(names, want) || !slices.Equal(unknown, wantUnknown) {
			t.Fatalf("withdrew %v and does not know %v, want %v and %v", names, unknown, want, wantUnknown)
		}
	}
	withdraw([]string{"note:1"}, []string{"note:0"}, withdrawal{Key: "note:1", WithdrawnAt: now}, withdrawal{Key: "note:0", WithdrawnAt: now})
	withdraw(nil, nil, withdrawal{Key: "file:2", WithdrawnAt: now})
	withdraw(nil, nil, withdrawal{Key: "session:1", WithdrawnAt: now.Add(-time.Second)})
	withdraw([]string{"with file:1", "session:1"}, nil, withdrawal{Key: "file:1", WithdrawnAt: now}, withdrawal{Key: "session:1", WithdrawnAt: now})

	left := b.stillNew([]piece{
		{mark: mark{name: "note:1"}},
		{mark: mark{name: "note:2"}},
		{mark: mark{name: "session:1", at: now}},
		{mark: mark{name: "session:1", at: now.Add(time.Second)}},
	})
	if len(left) != 2 || left[0].name != "note:2" || !left[1].at.After(now) {
		t.Fatalf("still new: %v", left)
	}
	for number := range mostShown + 5 {
		b.put(fmt.Sprint(number), nil)
	}
	b.put("7", nil)
	if len(b.shown) != mostShown || b.shown[len(b.shown)-1].name != "7" || b.shown[0].name != "5" {
		t.Fatalf("remembers %d messages from %s on", len(b.shown), b.shown[0].name)
	}
}

func TestWhatWasOpenedOnItsPhoneIsNotShownLater(t *testing.T) {
	t.Parallel()
	d := newDesktop(t)
	b := newBoard()
	d.reader.dismiss = func(items []withdrawal) { b.withdraw(items) }
	d.reads()
	d.hub.answers["/notifications"] = `{"items":[
		{"id":"2","deviceId":"phone","appId":"chat","title":"Kim","body":"Again"},
		{"id":"1","deviceId":"phone","appId":"chat","title":"Kim","body":"Hello","dismissedAt":"2026-01-02T03:04:05Z"}]}`
	pieces, failed := d.reader.read(t.Context(), topics)
	if got := texts(b.stillNew(pieces)); len(failed) != 0 || !slices.Equal(got, []Message{{Title: "My phone: chat", Body: "Kim · Again"}}) {
		t.Fatalf("shown %v and failed %v", got, failed)
	}
}

func TestAMessageOnSeveralPhonesIsShownOnce(t *testing.T) {
	t.Parallel()
	d := newDesktop(t)
	d.reads()
	d.hub.answers["/notifications"] = `{"items":[
		{"id":"4","deviceId":"tablet","appId":"chat","title":"Ben","body":"Loud","copyOf":"3","alsoOn":[{"id":"3","deviceId":"phone","silent":true}]},
		{"id":"3","deviceId":"phone","appId":"chat","title":"Ben","body":"Loud","silent":true,"alsoOn":[{"id":"4","deviceId":"tablet"}]},
		{"id":"2","deviceId":"tablet","appId":"chat","title":"Kim","body":"Hello","copyOf":"1","alsoOn":[{"id":"1","deviceId":"phone"}]},
		{"id":"1","deviceId":"phone","appId":"chat","title":"Kim","body":"Hello","alsoOn":[{"id":"2","deviceId":"tablet"}]}]}`
	pieces, failed := d.reader.read(t.Context(), topics)
	var bodies []string
	for _, message := range texts(pieces) {
		bodies = append(bodies, message.Body)
	}
	slices.Sort(bodies)
	if len(failed) != 0 || !slices.Equal(bodies, []string{"Ben · Loud", "Kim · Hello"}) {
		t.Fatalf("shown %q and failed %v", bodies, failed)
	}
}
