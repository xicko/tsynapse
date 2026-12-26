package coretest

import (
	"testing"
	"unicode/utf8"
)

const (
	longestTitle = 50
	longestBody  = 140
)

func WantOnALockScreen(t *testing.T, where, title, body string) {
	t.Helper()
	if length := utf8.RuneCountInString(title); length > longestTitle {
		t.Errorf("%s: a lock screen shows about %d letters of a title, this one has %d: %q", where, longestTitle, length, title)
	}
	if length := utf8.RuneCountInString(body); length > longestBody {
		t.Errorf("%s: a lock screen shows about %d letters of a text, this one has %d: %q. Say what to do, the page in the app has the rest", where, longestBody, length, body)
	}
}
