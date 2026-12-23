package files

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/files/store"
	"github.com/xicko/tsynapse/server/internal/gathering"
	"github.com/xicko/tsynapse/server/internal/identity"
)

const (
	pushCategory  = "files"
	namedInPush   = 3
	settleFiles   = 5 * time.Second
	tellTimeout   = 10 * time.Second
	fileKeyPrefix = "files:"
)

var filesPace = gathering.Pace{Longest: time.Minute, Keep: 10 * time.Minute}

type arrivedFiles struct {
	sender string
	count  int
	names  []string
	first  string
}

func (s *Service) tellAbout(ctx context.Context, sender identity.Caller, file store.File) {
	name := core.CallerName(ctx, s.dependencies.Devices, sender)
	s.arrived.Add(file.DeviceID, func(tally *arrivedFiles) time.Duration {
		tally.sender = name
		tally.count++
		if len(tally.names) < namedInPush {
			tally.names = append(tally.names, file.Name)
		}
		if tally.count == 1 {
			tally.first = file.ID.String()
			return 0
		}
		return settleFiles
	})
}

func (s *Service) sendArrived(deviceID string, tally *arrivedFiles) {
	ctx, cancel := context.WithTimeout(context.Background(), tellTimeout)
	defer cancel()
	message := tally.message()
	message.Key = fileKeyPrefix + deviceID
	message.ExcludeDeviceID = deviceID
	message.OnComputers = true
	if err := s.dependencies.Push.Send(ctx, message); err != nil {
		s.dependencies.Logger.Error("announce files", "device", deviceID, "files", tally.count, "error", err)
	}
}

func (a *arrivedFiles) message() core.Message {
	if a.count == 1 {
		return core.Message{
			Title:    "New file from " + a.sender,
			Body:     a.names[0],
			Category: pushCategory,
			Data:     map[string]string{"fileId": a.first},
		}
	}
	return core.Message{
		Title:    fmt.Sprintf("%d new files from %s", a.count, a.sender),
		Body:     listed(a.names, a.count),
		Category: pushCategory,
		Quiet:    true,
	}
}

func listed(names []string, count int) string {
	text := strings.Join(names, ", ")
	if more := count - len(names); more > 0 {
		text += fmt.Sprintf(" and %d more", more)
	}
	return text
}
