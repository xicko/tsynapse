package applines

import (
	"bytes"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"testing"
)

type line struct {
	Name string `json:"name"`
}

func TestHearsEachLineAndGoesOnAfterAnUnreadableOne(t *testing.T) {
	t.Parallel()
	var log bytes.Buffer
	var heard []string
	input := strings.NewReader("{\"name\":\"one\"}\nnothing\n{\"name\":\"two\"}\n{\"name\":\"cut")
	Hear(input, slog.New(slog.NewTextHandler(&log, nil)), func(said line) { heard = append(heard, said.Name) })
	if !slices.Equal(heard, []string{"one", "two"}) || strings.Count(log.String(), "unreadable") != 1 {
		t.Fatalf("heard %q and logged %q", heard, log.String())
	}
}

type closed struct{ writes int }

func (c *closed) Write([]byte) (int, error) {
	c.writes++
	return 0, errors.New("closed")
}

func TestRemembersThatNobodyListensAnyMore(t *testing.T) {
	t.Parallel()
	var output bytes.Buffer
	speaker := NewSpeaker(&output)
	if err := speaker.Say(line{Name: "a & b"}); err != nil || output.String() != "{\"name\":\"a & b\"}\n" || speaker.Failure() != nil {
		t.Fatalf("Say() = %v, wrote %q", err, output.String())
	}
	speaker = NewSpeaker(&closed{})
	if err := speaker.Say(line{}); err == nil || speaker.Failure() == nil {
		t.Fatalf("Say() = %v, Failure() = %v, want an error in both", err, speaker.Failure())
	}
}
