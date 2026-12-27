package news

import (
	"context"
	"encoding/json"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/events"
)

type askedHub func(query url.Values) string

func (h askedHub) Read(_ context.Context, _ string, query url.Values, result any) error {
	return json.Unmarshal([]byte(h(query)), result)
}

func TestOnlyWhatIsNewOrChangedIsAskedFor(t *testing.T) {
	t.Parallel()
	var asked []string
	answers := []string{
		`{"items":[{"id":"2","title":"two"},{"id":"1","title":"one"}],"nextCursor":"more","known":"a"}`,
		`{"items":[{"id":"3","title":"three"},{"id":"1","title":"changed"}],"order":["3","2","1"],"nextCursor":"more","known":"b"}`,
		`{"items":[],"order":["3","2"],"known":"c"}`,
		`{"items":[],"order":["4","3"],"known":"d"}`,
		`{"items":[{"id":"4","title":"four"}],"known":"e"}`,
		`{"items":[]}`,
		`{"items":[{"id":"5","title":"five"}]}`,
	}
	newest := newestNotifications(askedHub(func(query url.Values) string {
		asked = append(asked, query.Get("limit")+query.Get("known"))
		return answers[len(asked)-1]
	}))
	for _, want := range []string{"2 two,1 one", "3 three,2 two,1 changed", "3 three,2 two", "4 four", "", "5 five"} {
		listed, err := newest(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		got := strings.Join(each(listed.Items, func(item notification) string { return item.ID + " " + item.Title }), ",")
		if got != want {
			t.Errorf("the page holds %q, want %q", got, want)
		}
	}
	if want := []string{"100", "100a", "100b", "100c", "100", "100e", "100"}; !slices.Equal(asked, want) {
		t.Errorf("asked %v, want %v", asked, want)
	}
}

func TestTheNamesOfTheDevicesAreAskedForWhenOneChanged(t *testing.T) {
	t.Parallel()
	d := newDesktop(t)
	d.reads()
	timesAsked := func() (times int) {
		for _, one := range d.hub.asked {
			if strings.HasPrefix(one, "/devices?") {
				times++
			}
		}
		return times
	}
	arrive := func(id string) {
		d.hub.answers["/notes"] = `{"items":[{"id":"` + id + `","deviceId":"phone","body":"Buy milk"}]}`
		d.hub.answers["/notifications"] = `{"items":[{"id":"` + id + `","deviceId":"phone","appName":"Chat","title":"Ann"}]}`
	}
	arrive("1")
	d.reads(Message{Title: "My phone", Body: "Buy milk"}, Message{Title: "My phone: Chat", Body: "Ann"})
	arrive("2")
	d.reader.names.receive(events.NotificationCreated)
	d.reads(Message{Title: "My phone", Body: "Buy milk"}, Message{Title: "My phone: Chat", Body: "Ann"})
	if timesAsked() != 1 {
		t.Errorf("asked %d times for names that did not change", timesAsked())
	}
	d.hub.answers["/devices"] = `{"items":[{"id":"phone","displayName":"New name"}]}`
	d.reader.names.receive(events.DeviceUpdated)
	arrive("3")
	d.reads(Message{Title: "New name", Body: "Buy milk"}, Message{Title: "New name: Chat", Body: "Ann"})
	if timesAsked() != 2 {
		t.Errorf("asked %d times for the names, want 2", timesAsked())
	}
}
