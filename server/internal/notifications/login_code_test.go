package notifications

import (
	"net/url"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/until"
)

func TestTheNumberOfTheSenderIsNoCode(t *testing.T) {
	t.Parallel()
	for _, one := range []struct{ title, body, want string }{
		{"Sample Bank", "Your code is 482913", "482913"},
		{"Verification code", "482913", "482913"},
		{"482913 is your code", "Sample Shop", "482913"},
		{"14141", "Таны баталгаажуулах код: 7291", "7291"},
		{"14141", "Your verification code was sent by mail", ""},
		{"Sample Bank", "See you at 1830", ""},
	} {
		if got := loginCodeIn(one.title, one.body); got != one.want {
			t.Errorf("read %q in %q, %q, want %q", got, one.title, one.body, one.want)
		}
	}
}

func codeFrom(sender, code string, age time.Duration) arrival {
	made := arrived("Messages", age)
	made.content.Title, made.content.Body = sender, "Your code is "+code
	return made
}

func TestACodeIsNeverHeldBack(t *testing.T) {
	inBubble(t, func(t *testing.T, a announced) {
		a.arrive(t, 4000, arrivedOften("Mail", 100, 9*time.Hour)...)
		a.arrive(t, 0, arrivedOften("Chat", mostLiveAtOnce, 0)...)
		code := codeFrom("Sample Bank", "482913", 2*time.Minute)
		code.silent = true
		a.arrive(t, 0, append(arrivedOften("Chat", 5, 0), code)...)
		sent := a.sent.Sent()
		last := sent[len(sent)-1]
		if last.Title.String() != "482 913 · Sample Bank" || last.Body.String() != "Your code is 482913\nphone: Messages" || last.Data["code"] != "482913" {
			t.Errorf("pushed %q, %q with %v", last.Title, last.Body, last.Data)
		}
		if !last.Urgent || !last.RingsAnyway || last.GivesWay || !last.EndsAt.Equal(time.Now().Add(codeUsefulFor)) || !last.ExpiresAt.Equal(last.EndsAt) {
			t.Errorf("pushed %+v", last)
		}
	})
}

func TestACodeThatARuleCollectsRingsNowhere(t *testing.T) {
	inBubble(t, func(t *testing.T, a announced) {
		code := codeFrom("Sample Bank", "482913", 0)
		code.collected = true
		a.arrive(t, 0, code)
		a.after(t, settleAfterLast, 0)
	})
}

func TestAnOldCodeIsANotificationLikeOthers(t *testing.T) {
	inBubble(t, func(t *testing.T, a announced) {
		a.arrive(t, 0, codeFrom("Sample Bank", "482913", codeUsefulFor))
		if sent := a.after(t, settleAfterLast, 1); sent[0].Data["code"] != "" || sent[0].RingsAnyway {
			t.Errorf("pushed %+v", sent[0])
		}
	})
}

func TestOneSenderCannotRingAllDayWithCodes(t *testing.T) {
	inBubble(t, func(t *testing.T, a announced) {
		codes := func() (count int) {
			for _, message := range a.sent.Sent() {
				if message.RingsAnyway {
					count++
				}
			}
			return count
		}
		for number := range 60 {
			a.arrive(t, 0, codeFrom("Deploy bot", strconv.Itoa(482900+number), 0))
			until.StillAfter(time.Minute)
		}
		if got, most := codes(), mostCodesAtOnce+int(time.Hour/betweenCodes); got > most {
			t.Errorf("one sender rang %d times in an hour, at most %d", got, most)
		}
		before := codes()
		a.arrive(t, 0, codeFrom("Sample Bank", "7291", 0))
		if codes() != before+1 {
			t.Error("the code of another sender was held back")
		}
	})
}

func TestACountdownBesideACodeRingsOnce(t *testing.T) {
	inBubble(t, func(t *testing.T, a announced) {
		for left := 5; left > 0; left-- {
			one := codeFrom("Sample Bank", "482913", 0)
			one.content.Body += ". Minutes left: " + strconv.Itoa(left)
			one.isUpdate = left < 5
			a.arrive(t, 0, one)
			until.StillAfter(time.Minute)
		}
		a.after(t, 0, 1)
	})
}

func TestACodeStaysOutOfTheLinesOfItsChat(t *testing.T) {
	t.Parallel()
	chats := newConversations(time.Now)
	code, next := codeFrom("Sample Bank", "482913", 0), codeFrom("Sample Bank", "", 0)
	next.content.Body = "Your payment is done"
	code.shownAs, next.shownAs, next.distinct = "bank", "bank", true
	chats.addCode("phone1", code)
	key, text, _ := chats.add("phone1", next)
	if key != pushKey(next.id) || strings.Contains(text, "482913") {
		t.Errorf("the next message is %q with %q", key, text)
	}
	if gone := chats.end("phone1", "bank", []uuid.UUID{next.id}); !slices.Equal(gone, pushKeys([]uuid.UUID{code.id, next.id})) {
		t.Errorf("opening the chat takes back %q", gone)
	}
}

func TestTheListAndThePushNameTheCode(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	api := h.serve(t, phone)
	h.mirrorBatch(t, api, phone, h.batch(nil,
		item(1, map[string]any{"title": "Sample Bank", "body": "Your code is 482 913", "postedAt": h.ago(time.Second)}),
		item(2, map[string]any{"title": "Ann", "body": "Dinner at 1830?", "postedAt": h.ago(time.Second)}),
	))
	found := map[string]string{}
	for _, one := range list(t, api, url.Values{}).Items {
		found[one.Title] = one.Code
	}
	if found["Sample Bank"] != "482913" || found["Ann"] != "" {
		t.Errorf("the list names the codes %v", found)
	}
	var pushed []string
	for _, message := range h.Push.Sent() {
		pushed = append(pushed, message.Data["code"])
	}
	if !slices.Equal(pushed, []string{"482913", ""}) {
		t.Errorf("the push names the codes %q", pushed)
	}
}

func TestASilentCodeCountsAsHeard(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	api := h.serve(t, phone)
	h.mirrorBatch(t, api, phone, h.batch(nil, item(1, map[string]any{
		"title": "Sample Bank", "body": "Your code is 482 913", "postedAt": h.ago(time.Second), "silent": true, "shownAs": "bank",
	})))
	if listed := list(t, api, nil).Items; len(listed) != 1 || listed[0].Silent {
		t.Errorf("computers show no message for %+v", listed)
	}
	h.removedAt(t, api, phone, 0, "bank")
	if pushed, gone := h.Push.Sent(), h.Push.Withdrawn(); len(pushed) != 1 || !slices.Contains(gone, pushed[0].Key) {
		t.Errorf("pushed %d and took back %q", len(pushed), gone)
	}
}
