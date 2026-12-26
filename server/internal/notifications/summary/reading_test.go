package summary

import (
	"strings"
	"testing"
)

func TestWhatLooksLikeASecretIsNotRead(t *testing.T) {
	for body, want := range map[string]bool{
		"See you at 18:30":                    false,
		"The table is booked for four people": false,
		"Your code is 482913":                 true,
		"482913":                              true,
		"Here it is:\n482 913":                true,
		"Sent from the shop\nhunter2!Xy":      true,
		"tskey-auth-kSampleSample":            true,
		"take sk-samplesamplesample1 for the demo of tomorrow, it works until Friday": true,
		"The password is blue": true,
		"Your balance is 120":  true,
	} {
		if got := (Text{App: App{Name: "Chat"}, Title: "Ann", Body: body}).HoldsSecret(); got != want {
			t.Errorf("%q holds a secret: %t, want %t", body, got, want)
		}
	}
}

func TestATextIsFoundByWhatAnAgentSees(t *testing.T) {
	read, isUseful := Text{App: App{Name: "Chat"}, Title: "Ann", Conversation: "Family", Body: "Table 48291377 at Café Ünal\nhttps://example.com/table " + strings.Repeat("a", 2*longestReading)}.Reading()
	if !isUseful || !strings.HasPrefix(read.Text, "Table [number] at Café Ünal [link] aaa") || len([]rune(read.Text)) != longestReading {
		t.Fatalf("read as %+v", read)
	}
	for words, want := range map[string]bool{"": true, "  ": true, "cafe unal": true, "FAMILY": true, "ann": true, "48291377": false, "example.com": false, "Chat": false, "🙂": false} {
		if got := read.Has(words); got != want {
			t.Errorf("found by %q: %t, want %t", words, got, want)
		}
	}
}
