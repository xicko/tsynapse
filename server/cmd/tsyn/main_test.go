package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func startNode(t *testing.T, input io.Reader) <-chan error {
	t.Helper()
	hub := httptest.NewServer(http.NotFoundHandler())
	t.Cleanup(hub.Close)
	t.Setenv("TSYN_HUB_URL", hub.URL)
	t.Setenv("TSYN_NODE_CAPABILITIES", "wake")
	t.Setenv("TSYN_LOG_LEVEL", "error")
	ended := make(chan error, 1)
	go func() { ended <- run(t.Context(), []string{"node"}, input, io.Discard) }()
	return ended
}

func TestANodeEndsWithTheProgramThatStartedIt(t *testing.T) {
	t.Setenv("TSYN_NODE_STOP_WITH_INPUT", "true")
	input, parent := io.Pipe()
	ended := startNode(t, input)
	if _, err := parent.Write([]byte("ignored")); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-ended:
		t.Fatalf("the node ended while its input was open: %v", err)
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
	case <-time.After(5 * time.Second):
		t.Fatal("the node outlived the program that started it")
	}
}

func TestANodeWithoutThatSettingIgnoresItsInput(t *testing.T) {
	input, parent := io.Pipe()
	ended := startNode(t, input)
	if err := parent.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-ended:
		t.Fatalf("the node ended with its input: %v", err)
	case <-time.After(300 * time.Millisecond):
	}
}
