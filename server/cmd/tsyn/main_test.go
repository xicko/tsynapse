package main

import (
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/find"
)

func useOwnFolders(t *testing.T) {
	t.Helper()
	home := t.TempDir()
	for _, name := range []string{"HOME", "USERPROFILE", "XDG_CONFIG_HOME", "XDG_CACHE_HOME", "AppData", "LocalAppData"} {
		t.Setenv(name, home)
	}
}

func start(t *testing.T, command string, input io.Reader) <-chan error {
	t.Helper()
	hub := httptest.NewServer(http.NotFoundHandler())
	t.Cleanup(hub.Close)
	useOwnFolders(t)
	t.Setenv("TSYN_HUB_URL", hub.URL)
	t.Setenv("TSYN_NODE_CAPABILITIES", "wake")
	t.Setenv("TSYN_LOG_LEVEL", "error")
	ended := make(chan error, 1)
	go func() { ended <- run(t.Context(), []string{command}, input, io.Discard) }()
	return ended
}

func TestAHelperEndsWithTheProgramThatStartedIt(t *testing.T) {
	t.Setenv("TSYN_NODE_STOP_WITH_INPUT", "true")
	for _, command := range []string{"node", "news", "deliver"} {
		t.Run(command, func(t *testing.T) {
			input, parent := io.Pipe()
			ended := start(t, command, input)
			if _, err := parent.Write([]byte("ignored")); err != nil {
				t.Fatal(err)
			}
			select {
			case err := <-ended:
				t.Fatalf("it ended while its input was open: %v", err)
			case <-time.After(200 * time.Millisecond):
			}
			if err := parent.Close(); err != nil {
				t.Fatal(err)
			}
			select {
			case err := <-ended:
				if err != nil {
					t.Fatalf("run() = %v, want a clean end", err)
				}
			case <-time.After(patience):
				t.Fatal("it outlived the program that started it")
			}
		})
	}
}

func TestANodeWithoutThatSettingIgnoresItsInput(t *testing.T) {
	input, parent := io.Pipe()
	ended := start(t, "node", input)
	if err := parent.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-ended:
		t.Fatalf("the node ended with its input: %v", err)
	case <-time.After(300 * time.Millisecond):
	}
}

func TestNewsLetNoLibraryWriteWhatTheHubSent(t *testing.T) {
	var logged strings.Builder
	before := log.Writer()
	log.SetOutput(&logged)
	defer log.SetOutput(before)
	t.Setenv("TSYN_NODE_STOP_WITH_INPUT", "true")
	ended := start(t, "news", strings.NewReader(""))
	select {
	case err := <-ended:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(patience):
		t.Fatal("it did not end")
	}
	log.Print("Unsolicited response starting with a private note")
	if logged.Len() != 0 {
		t.Fatalf("logged %s", logged.String())
	}
}

func TestTheLicensesOfTheProgramsInsideArePrinted(t *testing.T) {
	t.Parallel()
	var printed strings.Builder
	if err := run(t.Context(), []string{"licenses"}, strings.NewReader(""), &printed); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"scrcpy", "Apache License", "Copyright"} {
		if !strings.Contains(printed.String(), want) {
			t.Errorf("%q is missing", want)
		}
	}
}

func TestFoundHubsArePrintedForPeopleAndPrograms(t *testing.T) {
	t.Parallel()
	hubs := []find.Hub{{Name: "attic", Address: "http://100.64.0.1:7420"}, {Name: "tower", Address: "http://100.64.0.2:7420"}}
	for plain, want := range map[bool]string{
		true:  "http://100.64.0.1:7420 attic\nhttp://100.64.0.2:7420 tower\n",
		false: `[{"name":"attic","address":"http://100.64.0.1:7420"},{"name":"tower","address":"http://100.64.0.2:7420"}]` + "\n",
	} {
		var printed strings.Builder
		if err := printHubs(&printed, hubs, plain); err != nil {
			t.Fatal(err)
		}
		if printed.String() != want {
			t.Errorf("plain %t: %q", plain, printed.String())
		}
	}
}
