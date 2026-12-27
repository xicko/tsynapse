package notifications

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

const (
	readerSwitch = "TEST_NOTIFICATION_READER"
	readyLine    = `{"ready":true}`
	earlierLines = `{"earlier":true,"appId":"Example.Mail_abc!App","texts":["Bob","Seen"],"postedAt":1700000000000}
{"earlier":true,"appId":"Example.Mail_abc!App","texts":["Eve","Missed"],"postedAt":1700000060000}
{"earlier":true,"appId":"Example.Mail_abc!App","texts":["Dan","From tomorrow"],"postedAt":1700100000000}`
	chatLine = `{"appId":"Example.Chat_abc!App","appName":"Chat","texts":["Ann","Hello","there"],"postedAt":1903867200000}`
)

func TestMain(m *testing.M) {
	script := os.Getenv(readerSwitch)
	if script == "" {
		os.Exit(m.Run())
	}
	os.Exit(standInReader(script))
}

func standInReader(script string) int {
	if len(os.Args) != 2 || os.Args[1] != readCommand {
		fmt.Fprintln(os.Stderr, "started in another way")
		return 1
	}
	switch script {
	case "works":
		fmt.Println(readyLine)
		fmt.Println(earlierLines)
		fmt.Println(chatLine)
	case "is not allowed":
		fmt.Fprintln(os.Stderr, "a first line\nWindows does not let this app read notifications")
		return 1
	case "crashes":
		fmt.Println(readyLine)
		return 7
	case "ends":
		return 0
	case "sends something else":
		fmt.Println("hello")
	case "sends too much":
		fmt.Println(strings.Repeat("a", longestReport+1))
	case "ignores its input":
		fmt.Println(readyLine)
		<-time.After(time.Hour)
	}
	_, _ = io.Copy(io.Discard, os.Stdin)
	return 0
}

func handledIn(folder string, now time.Time) *handled {
	return &handled{
		folder: func() (string, error) { return folder, nil },
		now:    func() time.Time { return now },
		logger: slog.New(slog.DiscardHandler),
	}
}

func watchReader(t *testing.T, script string, grace time.Duration) (posts []posted, readied int, err error) {
	t.Helper()
	return watchWith(t, script, grace, handledIn(t.TempDir(), time.UnixMilli(1700000090000)))
}

func watchWith(t *testing.T, script string, grace time.Duration, handled *handled) (posts []posted, readied int, err error) {
	t.Helper()
	t.Setenv(readerSwitch, script)
	program, lookup := os.Executable()
	if lookup != nil {
		t.Fatal(lookup)
	}
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	stopSoon := func() { time.AfterFunc(100*time.Millisecond, stop) }
	err = reader{path: program, grace: grace, handled: handled}.watch(ctx,
		func() {
			readied++
			if script == "ignores its input" {
				stop()
			}
		},
		func(post posted) { posts = append(posts, post); stopSoon() })
	return posts, readied, err
}

func TestReadsWhatTheReaderSays(t *testing.T) {
	posts, readied, _ := watchReader(t, "works", time.Minute)
	want := posted{appID: "Example.Chat_abc!App", appName: "Chat", title: "Ann", body: "Hello\nthere", at: time.UnixMilli(1903867200000)}
	if readied != 1 || !slices.Equal(posts, []posted{want}) {
		t.Fatalf("ready %d times with %+v, want %+v", readied, posts, want)
	}
}

func TestSaysWhyTheReaderEnded(t *testing.T) {
	for script, want := range map[string]string{
		"is not allowed":       "Windows does not let this app read notifications",
		"crashes":              "the program that reads notifications ended: exit status 7",
		"ends":                 "the program that reads notifications ended",
		"sends something else": errReaderGarbled.Error(),
		"sends too much":       errReaderGarbled.Error(),
	} {
		t.Run(script, func(t *testing.T) {
			started := time.Now()
			if _, _, err := watchReader(t, script, time.Minute); err == nil || err.Error() != want {
				t.Fatalf("watch() = %v, want %s", err, want)
			}
			if time.Since(started) >= time.Minute {
				t.Fatal("waited for a reader that had already ended or was asked to")
			}
		})
	}
}

func TestAReaderThatDoesNotStopIsKilled(t *testing.T) {
	const grace = 200 * time.Millisecond
	started := time.Now()
	if _, _, err := watchReader(t, "ignores its input", grace); err == nil {
		t.Fatal("watch() = nil")
	}
	if waited := time.Since(started); waited < grace || waited > time.Minute {
		t.Fatalf("ended after %v, want about %v", waited, grace)
	}
}

func TestAMissingReaderIsAnError(t *testing.T) {
	t.Parallel()
	err := reader{path: filepath.Join(t.TempDir(), "missing"), grace: time.Minute}.watch(t.Context(), func() {}, func(posted) {})
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("watch() = %v", err)
	}
}

func TestTheTextsOfAWindowsNotification(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		app               string
		texts             []string
		title, body, site string
	}{
		"none":                          {"MSEdge", nil, "", "", ""},
		"a title":                       {"MSEdge", []string{"Ann"}, "Ann", "", ""},
		"two lines":                     {"MSEdge", []string{"Ann", "Hello"}, "Ann", "Hello", ""},
		"a page":                        {"Chrome", []string{"Ann", "Hello", "chat.example.com"}, "Ann", "Hello", "chat.example.com"},
		"a page with a word":            {"Firefox", []string{"Ann", "Hello", "via chat.example.com"}, "Ann", "Hello\nvia chat.example.com", "chat.example.com"},
		"a page with more":              {"Chrome", []string{"Ann", "Hello", "look at chat.example.com"}, "Ann", "Hello\nlook at chat.example.com", ""},
		"a page without a site":         {"Chrome", []string{"Ann", "Hello", "there"}, "Ann", "Hello\nthere", ""},
		"a message that is only a link": {"Chrome", []string{"Ann", "chat.example.com"}, "Ann", "chat.example.com", ""},
		"an amount":                     {"Bank", []string{"Bank", "Payment received", "12.50 EUR"}, "Bank", "Payment received\n12.50 EUR", ""},
		"an amount in a browser":        {"Chrome", []string{"Bank", "Payment received", "12.50 EUR"}, "Bank", "Payment received\n12.50 EUR", ""},
		"a file":                        {"Chat", []string{"Ann", "New file", "Invoice report.pdf"}, "Ann", "New file\nInvoice report.pdf", ""},
		"a file with one word":          {"Chat", []string{"Ann", "New file", "report.pdf"}, "Ann", "New file\nreport.pdf", ""},
		"a version":                     {"Store", []string{"Store", "Updated", "Version 2.5"}, "Store", "Updated\nVersion 2.5", ""},
	} {
		got := report{AppID: test.app, Texts: test.texts, Replaces: true}.posted()
		if got.title != test.title || got.body != test.body || got.site != test.site || !got.replaces {
			t.Errorf("%s: posted() = %+v", name, got)
		}
	}
}
