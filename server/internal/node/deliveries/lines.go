package deliveries

import (
	"bufio"
	"encoding/json"
	"io"
	"log/slog"
	"sync"
)

type said struct {
	Begin *wish  `json:"begin"`
	Stop  string `json:"stop"`
}

type wish struct {
	ID          string `json:"id"`
	Request     string `json:"request"`
	Path        string `json:"path"`
	Name        string `json:"name"`
	RecipientID string `json:"recipientId"`
	KeepSeconds int64  `json:"keepSeconds"`
	Folder      string `json:"folder"`
	Group       *group `json:"group"`
}

type group struct {
	Key   string `json:"key"`
	Name  string `json:"name"`
	Count int    `json:"count"`
}

type step string

const (
	reading  step = "reading"
	straight step = "direct"
	through  step = "hub"
)

type progress struct {
	Step      step   `json:"step"`
	DoneBytes int64  `json:"doneBytes"`
	UploadID  string `json:"uploadId,omitempty"`
}

type progressLine struct {
	ID       string   `json:"id"`
	Progress progress `json:"progress"`
}

type ending struct {
	Way     string `json:"way,omitempty"`
	Problem string `json:"problem,omitempty"`
}

type endLine struct {
	ID    string `json:"id"`
	Ended ending `json:"ended"`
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
	broken  func()
}

func (s *spoken) say(line any) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if err := s.encoder.Encode(line); err != nil {
		s.broken()
	}
}
