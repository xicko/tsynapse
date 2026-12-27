package news

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func chats(source string, count int) []piece {
	made := make([]piece, 0, count)
	for number := range count {
		made = append(made, piece{Message: Message{Title: source, Body: fmt.Sprint(number)}, source: source})
	}
	return made
}

func shown(messages []told) []Message {
	return each(messages, func(one told) Message { return one.Message })
}

func TestARequestIsNeverHiddenInACount(t *testing.T) {
	t.Parallel()
	ask := piece{Message: Message{Title: "An agent asks for your permission", Body: "It wants to use Bash"}, urgent: true}
	note := piece{Message: Message{Title: "phone", Body: "Buy milk"}}
	got := shown(digest(t.Context(), slices.Concat([]piece{ask, note}, chats("phone: WhatsApp", 6))))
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
	got = shown(digest(t.Context(), requests))
	asked := 0
	for _, message := range got {
		if message == ask.Message {
			asked++
		}
	}
	if last := got[len(got)-1]; asked != mostAlone+5 || last.Title != "5 more messages" {
		t.Fatalf("%d requests are shown and the last message is %v", asked, last)
	}
}

func TestWhatIsTooMuchLeadsToItsChat(t *testing.T) {
	t.Parallel()
	of := func(chatWith, body string) piece {
		return piece{Message: Message{Title: "phone", Body: body, About: About{Category: "note", ChatWith: chatWith, NoteID: body}}, mark: mark{name: noteMark + body}}
	}
	var pieces []piece
	for number := range mostAlone {
		pieces = append(pieces, of("", fmt.Sprint(number)))
	}
	pieces = append(pieces, of("phone", "a"), of("", "b"), of("phone", "c"), of("", "d"))
	all := digest(t.Context(), pieces)
	want := []Message{
		{Name: "with note:a", Title: "2 more messages in Chat", Body: "phone: a · phone: c", About: About{Category: "note", ChatWith: "phone"}},
		{Name: "with note:b", Title: "2 more messages in Chat", Body: "phone: b · phone: d", About: About{Category: "note"}},
	}
	if got := shown(all[mostAlone:]); !slices.Equal(got, want) {
		t.Fatalf("shown %+v", got)
	}
	var arrived []received
	for _, one := range all {
		arrived = append(arrived, one.received()...)
	}
	if len(arrived) != 1 || arrived[0].chatWith != "phone" || !slices.Equal(arrived[0].NoteIDs, []string{"a", "c"}) {
		t.Fatalf("arrived %+v", arrived)
	}
}

func TestWhatIsTooMuchIsQuotedAndLeadsToItsPage(t *testing.T) {
	t.Parallel()
	about := func(category, title, body string) piece {
		return piece{Message: Message{Title: title, Body: body, About: About{Category: category, NoteID: body}}, mark: mark{name: category + ":" + body}}
	}
	pieces := []piece{}
	for number := range mostAlone {
		pieces = append(pieces, about("note", "phone", fmt.Sprint(number)))
	}
	long := strings.Repeat("ө", longestQuote)
	pieces = append(pieces, about("note", "phone", "Buy milk"), about("jobs", "Rent", "in 3 days"), about("note", "", long+"!"))
	for number := range mostQuoted {
		pieces = append(pieces, about("note", "tablet", fmt.Sprint(number)))
	}
	got := digest(t.Context(), pieces)[mostAlone:]
	want := []Message{
		{
			Name: "with note:Buy milk", Title: "7 more messages in Chat", About: About{Category: "note"},
			Body: "phone: Buy milk · " + long + "… · tablet: 0 · tablet: 1 · tablet: 2 and 2 more",
		},
		{Name: "jobs:in 3 days", Title: "Rent", Body: "in 3 days", About: About{Category: "jobs", NoteID: "in 3 days"}},
	}
	if !slices.Equal(shown(got), want) || len(got[0].marks) != 7 {
		t.Fatalf("shown %+v", got)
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
			if got := shown(digest(t.Context(), test.pieces)); !slices.Equal(got, test.want) {
				t.Fatalf("shown %v, want %v", got, test.want)
			}
		})
	}
}
