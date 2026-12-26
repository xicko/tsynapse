package push

import (
	"cmp"
	"context"
	"slices"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
)

const mostUnread = 40

type UnreadMessagesInput struct {
	DeviceID string `path:"deviceId" maxLength:"64"`
}

type UnreadMessage struct {
	SentAt time.Time         `json:"sentAt"`
	Data   map[string]string `json:"data" doc:"The same as in the data message of Firebase"`
}

type UnreadMessages struct {
	Items      []UnreadMessage `json:"items" nullable:"false" doc:"At most 40, because a phone shows no more: the requests of agents, then the others, then the copies of notifications, each newest first"`
	KnownSince time.Time       `json:"knownSince" doc:"When the hub started. It does not know what it sent before"`
}

func (s *Service) listUnread(ctx context.Context, input *UnreadMessagesInput) (*core.Output[UnreadMessages], error) {
	if _, err := core.RequireSelf(ctx, input.DeviceID); err != nil {
		return nil, err
	}
	now := s.dependencies.Now()
	unread := UnreadMessages{Items: []UnreadMessage{}, KnownSince: s.ledger.startedAt}
	for _, held := range s.ledger.unreadOn(input.DeviceID) {
		unread.Items = append(unread.Items, UnreadMessage{SentAt: held.sentAt, Data: newFCMDataMessage("", held.message, now).Data})
	}
	return &core.Output[UnreadMessages]{Body: unread}, nil
}

func (l *ledger) unreadOn(deviceID string) []heldMessage {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	now := l.now()
	var unread []heldMessage
	for key, one := range l.sent {
		held, isHeld := one.holders[phone(deviceID)]
		if _, isWithdrawn := l.withdrawn[key]; isHeld && !isWithdrawn && held.isUseful(now) {
			unread = append(unread, held)
		}
	}
	slices.SortFunc(unread, func(one, other heldMessage) int {
		return cmp.Or(cmp.Compare(one.rank(), other.rank()), other.sentAt.Compare(one.sentAt))
	})
	return unread[:min(len(unread), mostUnread)]
}

func (s *sentMessage) forgetEnded(now time.Time) {
	for holder, held := range s.holders {
		if !held.isUseful(now) {
			s.holders[holder] = heldMessage{}
		}
	}
}

func (h heldMessage) isUseful(now time.Time) bool {
	return now.Before(h.ExpiresAt) && (h.EndsAt.IsZero() || now.Before(h.EndsAt))
}

func (h heldMessage) rank() int {
	switch {
	case h.Data[approvalData] != "":
		return 0
	case !h.GivesWay:
		return 1
	default:
		return 2
	}
}
