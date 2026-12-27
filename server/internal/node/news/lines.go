package news

import (
	"bufio"
	"encoding/json"
	"io"
	"log/slog"
	"sync"
)

type said struct {
	Opened  string `json:"opened"`
	Closed  string `json:"closed"`
	Copied  string `json:"copied"`
	Picture []byte `json:"picture"`
	Share   string `json:"share"`
}

func listen(input io.Reader, logger *slog.Logger, hear func(line said)) {
	lines := bufio.NewReader(input)
	for {
		text, err := lines.ReadBytes('\n')
		if err != nil {
			return
		}
		var line said
		if err := json.Unmarshal(text, &line); err != nil {
			logger.Warn("the app said something unreadable")
			continue
		}
		hear(line)
	}
}

type spoken struct {
	mutex   sync.Mutex
	encoder *json.Encoder
	broken  error
}

func newSpoken(output io.Writer) *spoken {
	encoder := json.NewEncoder(output)
	encoder.SetEscapeHTML(false)
	return &spoken{encoder: encoder}
}

func (s *spoken) say(line any) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if err := s.encoder.Encode(line); err != nil {
		s.broken = err
	}
	return s.broken
}

func (s *spoken) failure() error {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return s.broken
}
