package news

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
)

type chatDesk struct {
	*desktop
	desk  *desk
	shown []Message
	items []string
}

func openChats(t *testing.T) *chatDesk {
	t.Helper()
	c := &chatDesk{desktop: newDesktop(t)}
	c.desk = newDesk(func(context.Context, []topic) ([]piece, []topic) { return nil, nil }, func(message Message) error {
		c.shown = append(c.shown, message)
		return nil
	})
	c.reads()
	return c
}

func (c *chatDesk) arrive(chatID, sender string, texts ...string) {
	for _, text := range texts {
		id := fmt.Sprintf("%02d", len(c.items)+1)
		c.items = append([]string{fmt.Sprintf(`{"id":%q,"deviceId":"phone","appId":"com.example.chat","appName":"Chat","title":%q,"body":%q,"chatId":%q}`, id, sender, text, chatID)}, c.items...)
	}
}

func (c *chatDesk) tells(want ...Message) {
	c.t.Helper()
	c.hub.answers["/notifications"] = `{"items":[` + strings.Join(c.items, ",") + `]}`
	pieces, failed := c.reader.read(c.t.Context(), topics)
	c.shown = nil
	if err := c.desk.tell(digest(c.t.Context(), c.desk.board.joinChats(c.desk.board.stillNew(pieces)))); err != nil || len(failed) != 0 {
		c.t.Fatal(err, failed)
	}
	if !slices.Equal(c.shown, want) {
		c.t.Fatalf("shown %+v, want %+v", c.shown, want)
	}
}

func chatMessage(chatID, notificationID, body string) Message {
	return Message{Name: "notification:" + chatID, Title: "My phone: Chat", Body: body, About: About{Category: "notification", NotificationID: notificationID}}
}

func TestTenLinesOfOneChatAreOneMessage(t *testing.T) {
	t.Parallel()
	c := openChats(t)
	var everyLine []string
	for number := range 10 {
		c.arrive("family", "Kim", fmt.Sprint("line ", number+1))
		everyLine = append(everyLine, fmt.Sprintf("notification:%02d", number+1))
	}
	c.tells(chatMessage("family", "10", "Kim: line 8 · line 9 · line 10"))
	if read := c.desk.board.read("notification:family"); !slices.Equal(read, everyLine) {
		t.Fatalf("opening the message reads %v", read)
	}
}

func TestANewLineReplacesTheMessageOfItsChat(t *testing.T) {
	t.Parallel()
	c := openChats(t)
	c.arrive("family", "Kim", "Hello")
	c.arrive("friends", "Lee", "Tonight?")
	c.tells(chatMessage("friends", "02", "Lee · Tonight?"), chatMessage("family", "01", "Kim · Hello"))

	c.arrive("family", "Kim", strings.Repeat("ө", longestEarlier+1))
	c.arrive("family", "Ann", "Yes")
	c.tells(chatMessage("family", "04", "Kim: Hello · "+strings.Repeat("ө", longestEarlier)+"… · Ann: Yes"))

	c.desk.board.withdraw([]withdrawal{{Key: "notification:01", WithdrawnAt: time.Now()}, {Key: "notification:03", WithdrawnAt: time.Now()}})
	c.arrive("family", "Ann", "Bye")
	c.tells(chatMessage("family", "05", "Ann: Yes · Bye"))

	c.desk.board.read("notification:family")
	c.arrive("family", "Kim", "Bye")
	c.tells(chatMessage("family", "06", "Kim · Bye"))
}

func TestTheCountOfAnAppHasEveryLineOfItsChats(t *testing.T) {
	t.Parallel()
	c := openChats(t)
	c.arrive("family", "Kim", "old")
	c.tells(chatMessage("family", "01", "Kim · old"))
	c.arrive("family", "Kim", "one", "two")
	for _, chatID := range []string{"a", "b", "c"} {
		c.arrive(chatID, "Lee", "hello")
	}
	c.tells(Message{Name: "with notification:06", Title: "My phone: Chat", Body: "5 new messages", About: About{Category: "notification"}})
	if read := c.desk.board.read("with notification:06"); len(read) != 5 || slices.Contains(read, "notification:01") {
		t.Fatalf("opening the count reads %v", read)
	}
}
