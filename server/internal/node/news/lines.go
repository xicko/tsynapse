package news

import (
	"bufio"
	"encoding/json"
	"io"
	"log/slog"
	"sync"
)

const longestLine = 1 << 20

type said struct {
	Opened string `json:"opened"`
	Closed string `json:"closed"`
	Copied string `json:"copied"`
	Share  string `json:"share"`
}

func listen(input io.Reader, logger *slog.Logger, hear func(line said)) {
	lines := bufio.NewScanner(input)
	lines.Buffer(nil, longestLine)
	for lines.Scan() {
		var line said
		if err := json.Unmarshal(lines.Bytes(), &line); err != nil {
			logger.Warn("the app said something unreadable")
			continue
		}
		hear(line)
	}
	_, _ = io.Copy(io.Discard, input)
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
