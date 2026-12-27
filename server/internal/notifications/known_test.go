package notifications

import (
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2/humatest"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
)

type follower struct {
	api   humatest.TestAPI
	query url.Values
	page  NotificationPage
}

func ask(t *testing.T, api humatest.TestAPI, query url.Values, known string) NotificationPage {
	t.Helper()
	asked := url.Values{"known": {known}}
	for name, values := range query {
		asked[name] = values
	}
	response := api.Get("/notifications?" + asked.Encode())
	coretest.WantStatus(t, response.Code, http.StatusOK)
	return coretest.Decode[NotificationPage](t, response.Body.Bytes())
}

func (f *follower) wantNews(t *testing.T, want string) {
	t.Helper()
	answer, whole := ask(t, f.api, f.query, f.page.Known), ask(t, f.api, f.query, "")
	if got := bodies(answer.Page); got != want {
		t.Errorf("sent %q again, want %q", got, want)
	}
	found := map[string]Notification{}
	for _, item := range append(f.page.Items, answer.Items...) {
		found[item.ID] = item
	}
	joined := NotificationPage{Known: answer.Known}
	joined.NextCursor, joined.Items = answer.NextCursor, []Notification{}
	for _, id := range answer.Order {
		joined.Items = append(joined.Items, found[id])
	}
	if !reflect.DeepEqual(joined, whole) {
		t.Errorf("joined to %+v, but the page is %+v", joined, whole)
	}
	f.page = whole
}

func TestAPageThatIsAskedForAgainHoldsOnlyWhatIsNewOrChanged(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	fromPhone, fromTablet := h.serve(t, phone), h.serve(t, tablet)
	for _, body := range []string{"1", "2", "3"} {
		mirror(t, fromPhone, phone, map[string]any{"body": body, "appId": "com.example.app" + body})
	}
	all := &follower{api: fromPhone, query: url.Values{"limit": {"3"}}}
	open := &follower{api: fromPhone, query: url.Values{"limit": {"3"}, "open": {"true"}}}
	for _, one := range []*follower{all, open} {
		one.page = ask(t, one.api, one.query, "")
		if one.page.Order != nil || len(one.page.Items) != 3 {
			t.Fatalf("the first answer is %+v", one.page)
		}
		one.wantNews(t, "")
	}

	mirror(t, fromPhone, phone, map[string]any{"body": "4"})
	all.wantNews(t, "4")
	h.execute(t, "UPDATE notifications SET dismissed_at = now() WHERE body = '3'")
	all.wantNews(t, "3")
	open.wantNews(t, "4")
	mirror(t, fromTablet, tablet, map[string]any{"body": "4"})
	all.wantNews(t, "4,4")
	h.execute(t, "INSERT INTO app_icons (app_id, app_name, recheck_at) VALUES ('com.example.app3', 'Learned', now() + interval '1 day') ON CONFLICT (app_id) DO UPDATE SET app_name = excluded.app_name")
	all.wantNews(t, "3")
	coretest.WantStatus(t, fromPhone.Delete("/notifications/"+all.page.Items[0].ID).Code, http.StatusNoContent)
	all.wantNews(t, "4,2")
	h.execute(t, "DELETE FROM notifications")
	all.wantNews(t, "")
}

func TestWhateverComesAsKnownThePageIsWhole(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	api := h.serve(t, phone)
	mirror(t, api, phone, map[string]any{"body": "1"})
	for _, known := range []string{"*", "AAAA", strings.Repeat("A", 1000)} {
		if page := ask(t, api, nil, known); bodies(page.Page) != "1" || len(page.Order) != 1 {
			t.Errorf("%.10s is answered with %+v", known, page)
		}
	}
}
