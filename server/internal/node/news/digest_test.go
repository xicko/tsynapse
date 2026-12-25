package news

import (
	"fmt"
	"slices"
	"testing"
)

func chats(source string, count int) []piece {
	made := make([]piece, 0, count)
	for number := range count {
		made = append(made, piece{Message: Message{Title: source, Body: fmt.Sprint(number)}, source: source, noun: "messages"})
	}
	return made
}

func shown(messages []told) []Message {
	return each(messages, func(one told) Message { return one.Message })
}

func TestARequestIsNeverHiddenInACount(t *testing.T) {
	t.Parallel()
	ask := piece{Message: Message{Title: "An agent needs your approval", Body: "It wants to use Bash"}, urgent: true}
	note := piece{Message: Message{Title: "phone", Body: "Buy milk"}}
	got := shown(digest(slices.Concat([]piece{ask, note}, chats("phone: WhatsApp", 6))))
	want := []Message{ask.Message, note.Message, {Title: "phone: WhatsApp", Body: "6 new messages"}}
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
	got = shown(digest(requests))
	asked := 0
	for _, message := range got {
		if message == ask.Message {
			asked++
		}
	}
	if last := got[len(got)-1]; asked != mostAlone+5 || last != (Message{Title: "tsynapse", Body: "5 more messages from your devices"}) {
		t.Fatalf("%d requests are shown and the last message is %v", asked, last)
	}
}

func TestMirroredNotificationsAreJoinedWithTheirSource(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		pieces []piece
		want   []Message
	}{
		"three of one app": {chats("phone: Chat", 3), []Message{{Title: "phone: Chat", Body: "0"}, {Title: "phone: Chat", Body: "1"}, {Title: "phone: Chat", Body: "2"}}},
		"two apps":         {slices.Concat(chats("phone: Mail", 1), chats("phone: Chat", 5)), []Message{{Title: "phone: Mail", Body: "0"}, {Title: "phone: Chat", Body: "5 new messages"}}},
		"many apps": {
			slices.Concat(chats("a", 1), chats("b", 7), chats("c", 2), chats("d", 9), chats("e", 1)),
			[]Message{{Title: "d", Body: "9 new messages"}, {Title: "b", Body: "7 new messages"}, {Title: "tsynapse", Body: "4 more messages from your devices"}},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if got := shown(digest(test.pieces)); !slices.Equal(got, test.want) {
				t.Fatalf("shown %v, want %v", got, test.want)
			}
		})
	}
}
