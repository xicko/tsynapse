package notifications

import (
	"net/url"
	"slices"
	"testing"
	"time"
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
