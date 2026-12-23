package news

import (
	"fmt"
	"slices"
	"testing"
)

func chats(source string, count int) []piece {
	made := make([]piece, 0, count)
	for number := range count {
		made = append(made, piece{Message: Message{source, fmt.Sprint(number)}, source: source, noun: "messages"})
	}
	return made
}

func TestARequestIsNeverHiddenInACount(t *testing.T) {
	t.Parallel()
	ask := piece{Message: Message{"An agent needs your approval", "It wants to use Bash"}, urgent: true}
	note := piece{Message: Message{"phone", "Buy milk"}}
	got := digest(slices.Concat([]piece{ask, note}, chats("phone: WhatsApp", 6)))
	want := []Message{ask.Message, note.Message, {"phone: WhatsApp", "6 new messages"}}
	if !slices.Equal(got, want) {
		t.Fatalf("shown %v, want %v", got, want)
	}

	var requests []piece
	for range mostAlone + 5 {
		requests = append(requests, note)
	}
	for range mostAlone + 5 {
		requests = append(requests, ask)
	}
	got = digest(requests)
	shown := 0
	for _, message := range got {
		if message == ask.Message {
			shown++
		}
	}
	if last := got[len(got)-1]; shown != mostAlone+5 || last != (Message{"tsynapse", "5 more messages from your devices"}) {
		t.Fatalf("%d requests are shown and the last message is %v", shown, last)
	}
}

func TestMirroredNotificationsAreJoinedWithTheirSource(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		pieces []piece
		want   []Message
	}{
		"three of one app": {chats("phone: Chat", 3), []Message{{"phone: Chat", "0"}, {"phone: Chat", "1"}, {"phone: Chat", "2"}}},
		"two apps":         {slices.Concat(chats("phone: Mail", 1), chats("phone: Chat", 5)), []Message{{"phone: Mail", "0"}, {"phone: Chat", "5 new messages"}}},
		"many apps": {
			slices.Concat(chats("a", 1), chats("b", 7), chats("c", 2), chats("d", 9), chats("e", 1)),
			[]Message{{"d", "9 new messages"}, {"b", "7 new messages"}, {"tsynapse", "4 more messages from your devices"}},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if got := digest(test.pieces); !slices.Equal(got, test.want) {
				t.Fatalf("shown %v, want %v", got, test.want)
			}
		})
	}
}
