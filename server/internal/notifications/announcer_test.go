package notifications

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/printed/printedtest"
	"github.com/xicko/tsynapse/server/internal/until"
	"github.com/xicko/tsynapse/server/internal/wording"
)

type announced struct {
	*announcer
	sent *coretest.Push
}

func inBubble(t *testing.T, check func(t *testing.T, a announced)) {
	t.Helper()
	synctest.Test(t, func(t *testing.T) {
		sent := &coretest.Push{}
		check(t, announced{sent: sent, announcer: newAnnouncer(sent, &coretest.Devices{}, appAliases{}, newEchoes("", time.Now), slog.New(slog.DiscardHandler), time.Now)})
	})
}

func arrived(app string, age time.Duration) arrival {
	content := NotificationContent{Platform: "android", AppID: "com.example." + strings.ToLower(app), AppName: app, Title: "Ann", Body: "See you at six in " + app}
	content.PostedAt = time.Now().Add(-age)
	return arrival{id: uuid.New(), content: content}
}

func arrivedOften(app string, count int, age time.Duration) []arrival {
	made := make([]arrival, 0, count)
	for range count {
		made = append(made, arrived(app, age))
	}
	return made
}

func (a announced) announce(ctx context.Context, arrived arrivals) {
	news, _ := a.recognise(ctx, arrived)
	a.tell(ctx, arrived, news)
}

func (a announced) arrive(t *testing.T, remaining int, items ...arrival) {
	t.Helper()
	a.announce(t.Context(), arrivals{sender: phone, sentAt: time.Now(), remaining: remaining, items: items})
}

func (a announced) after(t *testing.T, pause time.Duration, want int) []core.Message {
	t.Helper()
	until.StillAfter(pause)
	sent := a.sent.Sent()
	if len(sent) != want {
		t.Fatalf("%d messages were pushed after %v, want %d: %+v", len(sent), pause, want, sent)
	}
	return sent
}

func TestACatchUpGivesOneQuietMessage(t *testing.T) {
	inBubble(t, func(t *testing.T, a announced) {
		newest := arrived("Slack", time.Hour)
		oldest := arrived("Chat", 9*time.Hour)
		a.arrive(t, 63, append(arrivedOften("Chat", 79, 8*time.Hour), oldest)...)
		until.StillAfter(20 * time.Second)
		a.arrive(t, 5, append(arrivedOften("Mail", 21, 5*time.Hour), arrivedOften("Slack", 11, 2*time.Hour)...)...)
		until.StillAfter(20 * time.Second)
		for _, app := range []string{"Bank", "Post", "Maps", "News", "Clock"} {
			a.arrive(t, 0, arrived(app, 3*time.Hour))
		}
		a.arrive(t, 0, newest)
		a.after(t, settleAfterLast-time.Millisecond, 0)
		sent := a.after(t, time.Millisecond, 1)
		want := core.Message{
			Title: wording.AsIs("phone: 118 earlier notifications"), Body: wording.AsIs("Chat 80, Mail 21, Slack 12 and 5 more apps\nChat: Ann\nMail: Ann\nSlack: Ann"), Category: "notification",
			Key: "catch-up:phone1", Quiet: true, GivesWay: true, HappenedAt: newest.content.PostedAt,
			Data: map[string]string{
				"deviceId": "phone1", "since": inMilliseconds(oldest.content.PostedAt), "until": inMilliseconds(newest.content.PostedAt),
			},
			ExcludeDeviceID: "phone1", AlreadyShownOn: []string{"phone1"},
		}
		if got := fmt.Sprintf("%+v", sent[0]); got != fmt.Sprintf("%+v", want) {
			t.Fatalf("pushed %s, want %+v", got, want)
		}

		a.arrive(t, 0, arrivedOften("Mail", 2, time.Hour)...)
		sent = a.after(t, settleAfterLast, 2)
		if sent[1].Title.String() != "phone: 120 earlier notifications" || sent[1].Key != sent[0].Key {
			t.Fatalf("the next part is announced as %+v", sent[1])
		}

		until.StillAfter(catchUpPace.Keep + time.Millisecond)
		a.arrive(t, 0, arrivedOften("Mail", 4, time.Hour)...)
		if sent = a.after(t, settleAfterLast, 3); sent[2].Title.String() != "phone: 4 earlier notifications" || sent[2].Body.String() != "Mail 4\nMail: Ann" {
			t.Fatalf("another catch-up is announced as %+v", sent[2])
		}
	})
}

func TestAFewLateOnesComeOneByOneAndQuietly(t *testing.T) {
	inBubble(t, func(t *testing.T, a announced) {
		late := arrivedOften("Chat", 3, 9*time.Hour)
		a.arrive(t, 0, late...)
		sent := a.after(t, settleAfterLast, 3)
		for index, message := range sent {
			if !message.Quiet || message.Urgent || message.Key != "notification:"+late[index].id.String() || !message.HappenedAt.Equal(late[index].content.PostedAt) {
				t.Errorf("pushed %+v", message)
			}
		}
		a.arrive(t, 0, arrived("Chat", time.Hour))
		if sent = a.after(t, settleAfterLast, 4); sent[3].Title.String() != "phone: 1 earlier notification" || sent[3].Body.String() != "Chat 1\nChat: Ann" {
			t.Fatalf("one more is announced as %+v", sent[3])
		}
	})
}

func TestAFewLateOnesNameTheirDeviceAndDoNotComeBackToIt(t *testing.T) {
	inBubble(t, func(t *testing.T, a announced) {
		a.arrive(t, 0, arrivedOften("Chat", mostAlone, time.Hour)...)
		for _, message := range a.after(t, settleAfterLast, mostAlone) {
			if message.Title.String() != "phone: Chat" || message.ExcludeDeviceID != phone.DeviceID || message.Data["deviceId"] != phone.DeviceID {
				t.Fatalf("pushed %+v", message)
			}
		}
	})
}

func TestFreshOnesRingAlsoDuringACatchUp(t *testing.T) {
	inBubble(t, func(t *testing.T, a announced) {
		a.arrive(t, 4000, arrivedOften("Mail", 100, 9*time.Hour)...)
		fresh := arrived("Chat", hadToWait)
		a.arrive(t, 0, append(arrivedOften("Mail", 10, tooLateToRing+time.Second), fresh)...)
		sent := a.after(t, 0, 1)
		if !sent[0].Urgent || sent[0].Quiet || sent[0].Key != "notification:"+fresh.id.String() || !sent[0].ExpiresAt.Equal(time.Now().Add(copyUsefulFor)) {
			t.Fatalf("pushed %+v", sent[0])
		}
		if sent = a.after(t, settleAfterLast, 2); sent[1].Title.String() != "phone: 110 earlier notifications" {
			t.Fatalf("the rest is announced as %+v", sent[1])
		}
	})
}

func TestAShortTimeAwayRingsOnce(t *testing.T) {
	inBubble(t, func(t *testing.T, a announced) {
		a.arrive(t, 0, append(arrivedOften("Chat", 4, 3*time.Minute), arrivedOften("Mail", 2, time.Minute)...)...)
		a.after(t, 0, 0)
		sent := a.after(t, settleAfterLast, 1)
		if sent[0].Quiet || sent[0].Urgent || sent[0].Title.String() != "phone: 6 more notifications" {
			t.Fatalf("pushed %+v", sent[0])
		}
		a.arrive(t, 0, arrived("Chat", 2*time.Minute))
		if sent = a.after(t, settleAfterLast, 2); !sent[1].Quiet || sent[1].Key != sent[0].Key || sent[1].Title.String() != "phone: 7 more notifications" {
			t.Fatalf("a straggler is pushed as %+v", sent[1])
		}
	})
}

func TestTwoThatWaitedRingOnce(t *testing.T) {
	inBubble(t, func(t *testing.T, a announced) {
		a.arrive(t, 0, arrivedOften("Chat", 2, time.Minute)...)
		sent := a.after(t, settleAfterLast, 2)
		if sent[0].Quiet || !sent[1].Quiet {
			t.Fatalf("pushed %+v", sent)
		}
	})
}

func TestOneThatWaitedAloneRingsAtOnce(t *testing.T) {
	inBubble(t, func(t *testing.T, a announced) {
		a.arrive(t, 0, arrived("Chat", 5*time.Minute))
		if sent := a.after(t, 0, 1); !sent[0].Urgent {
			t.Fatalf("pushed %+v", sent[0])
		}
	})
}

func TestTheSummaryNamesWhoWrote(t *testing.T) {
	inBubble(t, func(t *testing.T, a announced) {
		var items []arrival
		for _, name := range []string{"Ann", "Ben", "Ann", "Cleo", "Dan", "", "Chat"} {
			item := arrived("Chat", time.Hour)
			item.content.Title = name
			items = append(items, item)
		}
		items = append(items, arrived("Mail", time.Hour))
		a.arrive(t, 0, items...)
		if sent := a.after(t, settleAfterLast, 1); sent[0].Body.String() != "Chat 7 and Mail 1\nChat: Dan, Cleo, Ann and 1 more\nMail: Ann" {
			t.Fatalf("the text is %q", sent[0].Body)
		}
	})
}

func TestABurstRingsAFewTimesOnly(t *testing.T) {
	inBubble(t, func(t *testing.T, a announced) {
		for range 50 {
			a.arrive(t, 0, arrived("Chat", 0))
			until.StillAfter(100 * time.Millisecond)
		}
		sent := a.after(t, time.Minute, mostLiveAtOnce+1)
		for _, message := range sent[:mostLiveAtOnce] {
			if !message.Urgent {
				t.Errorf("a live message is pushed as %+v", message)
			}
		}
		if last := sent[len(sent)-1]; last.Title.String() != "phone: 47 more notifications" || last.Urgent {
			t.Fatalf("the rest is announced as %+v", last)
		}
		a.arrive(t, 0, arrived("Chat", 0))
		a.after(t, 0, len(sent)+1)
	})
}

func TestDevicesDoNotShareAMessage(t *testing.T) {
	inBubble(t, func(t *testing.T, a announced) {
		a.arrive(t, 0, arrivedOften("Chat", 10, time.Hour)...)
		a.announce(t.Context(), arrivals{sender: tablet, items: arrivedOften("Mail", 20, time.Hour)})
		a.announce(t.Context(), arrivals{sender: tablet, items: arrivedOften("Mail", 5, 0)})
		sent := a.after(t, settleAfterLast, 2+mostLiveAtOnce)
		found := map[string]string{}
		for _, message := range sent {
			found[message.Key] = message.Title.String() + " " + message.ExcludeDeviceID
		}
		if found["catch-up:phone1"] != "phone: 10 earlier notifications phone1" || found["catch-up:tablet1"] != "tablet: 22 earlier notifications tablet1" {
			t.Fatalf("pushed %v", found)
		}
	})
}

func TestWhatWasDismissedIsNotPushed(t *testing.T) {
	inBubble(t, func(t *testing.T, a announced) {
		gone := append(arrivedOften("Chat", 1, 0), arrivedOften("Mail", 9, time.Hour)...)
		for index := range gone {
			gone[index].dismissed = true
		}
		a.arrive(t, 0, append(gone, arrivedOften("Mail", 4, time.Hour)...)...)
		if sent := a.after(t, settleAfterLast, 1); sent[0].Title.String() != "phone: 4 earlier notifications" {
			t.Fatalf("pushed %+v", sent[0])
		}
		a.arrive(t, 0, gone...)
		a.after(t, time.Hour, 1)
	})
}

func TestWhatWasNotPushedCannotBeAnEcho(t *testing.T) {
	inBubble(t, func(t *testing.T, a announced) {
		a.arrive(t, 0, arrivedOften("Chat", mostEchoes, time.Hour)...)
		a.arrive(t, 0, arrived("Mail", 0))
		a.after(t, settleAfterLast, 2)
		if len(a.echoes.sent) != 2 {
			t.Fatalf("%d echoes are expected after two pushes", len(a.echoes.sent))
		}
	})
}

func TestMessagesSayTheNameThatTheOwnerChose(t *testing.T) {
	inBubble(t, func(t *testing.T, a announced) {
		a.devices = &coretest.Devices{Items: []core.Device{{ID: phone.DeviceID, Name: phone.DeviceName, OwnName: "Dr. Pocket"}}}
		a.arrive(t, 0, arrived("Chat", 0))
		a.arrive(t, 0, arrivedOften("Mail", 10, time.Hour)...)
		sent := a.after(t, settleAfterLast, 2)
		if sent[0].Title.String() != "Dr. Pocket: Chat" || sent[1].Title.String() != "Dr. Pocket: 10 earlier notifications" {
			t.Fatalf("sent %+v", sent)
		}
	})
}

func TestTheHubSendsTheSummaryBeforeItStops(t *testing.T) {
	inBubble(t, func(t *testing.T, a announced) {
		a.arrive(t, 100, arrivedOften("Chat", 10, time.Hour)...)
		a.end()
		a.after(t, 0, 1)
	})
}

func TestAFailedSummaryIsLoggedWithoutItsText(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		logs := &printedtest.Buffer{}
		a := announced{announcer: newAnnouncer(refusingPush{}, &coretest.Devices{}, appAliases{}, newEchoes("", time.Now), slog.New(slog.NewJSONHandler(logs, nil)), time.Now)}
		a.announce(t.Context(), arrivals{sender: phone, items: arrivedOften("Chat", 4, time.Hour)})
		a.end()
		if logged := logs.String(); !strings.Contains(logged, "the queue is full") || strings.Contains(logged, "Chat") {
			t.Fatalf("logged %s", logged)
		}
	})
}
