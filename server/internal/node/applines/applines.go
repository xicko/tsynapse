package applines

import (
	"bufio"
	"encoding/json"
	"io"
	"log/slog"
	"sync"
)

func Hear[Line any](input io.Reader, logger *slog.Logger, hear func(line Line)) {
	lines := bufio.NewReader(input)
	for {
		text, err := lines.ReadBytes('\n')
		if err != nil {
			return
		}
		var line Line
		if err := json.Unmarshal(text, &line); err != nil {
			logger.Warn("the app said something unreadable")
			continue
		}
		hear(line)
	}
}

type Speaker struct {
	mutex   sync.Mutex
	encoder *json.Encoder
	broken  error
}

func NewSpeaker(output io.Writer) *Speaker {
	encoder := json.NewEncoder(output)
	encoder.SetEscapeHTML(false)
	return &Speaker{encoder: encoder}
}

func (s *Speaker) Say(line any) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if err := s.encoder.Encode(line); err != nil {
		s.broken = err
	}
	return s.broken
}

func (s *Speaker) Failure() error {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return s.broken
}
