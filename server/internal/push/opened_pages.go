package push

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"golang.org/x/net/idna"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/push/store"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	pageKey        = "page:"
	noteAgainAfter = 24 * time.Hour
	forgottenAfter = 90 * 24 * time.Hour
)

var errNotAPage = errors.New("only the address of a web page can be opened, one that begins with http:// or https:// and has no password in it")

type MessageComputer struct {
	DeviceID string    `json:"deviceId"`
	ReadAt   time.Time `json:"readAt" doc:"When it last asked for messages, to the day"`
}

type MessageComputerList struct {
	Items []MessageComputer `json:"items" nullable:"false"`
}

type OpenPageInput struct {
	DeviceID string `path:"deviceId" maxLength:"64"`
	Body     struct {
		URL string `json:"url" minLength:"1" maxLength:"2000" doc:"The address of a page, with http or https"`
	}
}

func (s *Service) noteComputer(ctx context.Context, deviceID string) error {
	now := s.dependencies.Now()
	if err := s.queries.NotePushComputer(ctx, store.NotePushComputerParams{DeviceID: deviceID, ReadAt: now, Before: now.Add(-noteAgainAfter)}); err != nil {
		return fmt.Errorf("remember a computer that shows messages: %w", err)
	}
	return nil
}

func (s *Service) computers(ctx context.Context) ([]MessageComputer, error) {
	rows, err := s.queries.ListPushComputers(ctx, s.dependencies.Now().Add(-forgottenAfter))
	if err != nil {
		return nil, fmt.Errorf("list the computers that show messages: %w", err)
	}
	found := make([]MessageComputer, 0, len(rows))
	for _, row := range rows {
		found = append(found, MessageComputer{DeviceID: row.DeviceID, ReadAt: row.ReadAt})
	}
	return found, nil
}

func (s *Service) listComputers(ctx context.Context, _ *core.Empty) (*core.Output[MessageComputerList], error) {
	found, err := s.computers(ctx)
	if err != nil {
		return nil, err
	}
	return &core.Output[MessageComputerList]{Body: MessageComputerList{Items: found}}, nil
}

func (s *Service) ShowMessages(ctx context.Context) ([]string, error) {
	computers, err := s.computers(ctx)
	if err != nil {
		return nil, err
	}
	barks, err := s.barks(ctx, "")
	if err != nil {
		return nil, err
	}
	deviceIDs := make([]string, 0, len(computers)+len(barks))
	for _, computer := range computers {
		deviceIDs = append(deviceIDs, computer.DeviceID)
	}
	for _, bark := range barks {
		deviceIDs = append(deviceIDs, bark.DeviceID)
	}
	return deviceIDs, nil
}

func (s *Service) openPage(ctx context.Context, input *OpenPageInput) (*core.Empty, error) {
	caller, _ := identity.FromContext(ctx)
	return nil, s.SendPage(ctx, input.DeviceID, input.Body.URL, wording.AsIs(core.CallerName(ctx, s.dependencies.Devices, caller)))
}

func (s *Service) PageAt(address string) (string, error) {
	return pageAt(address)
}

func (s *Service) TakesPages(ctx context.Context, deviceID string) error {
	found, err := s.computers(ctx)
	if err != nil {
		return err
	}
	if !slices.ContainsFunc(found, func(computer MessageComputer) bool { return computer.DeviceID == deviceID }) {
		return huma.Error409Conflict("this computer shows no messages. Open the tsynapse app there once")
	}
	return nil
}

func (s *Service) SendPage(ctx context.Context, deviceID, address string, from wording.Text) error {
	page, err := pageAt(address)
	if err != nil {
		return huma.Error422UnprocessableEntity(err.Error())
	}
	if err := s.TakesPages(ctx, deviceID); err != nil {
		return err
	}
	err = s.Send(ctx, core.Message{
		Title:        wording.Say("A page from %s", from),
		Body:         wording.AsIs(page),
		Category:     core.CategoryPage,
		Key:          pageKey + uuid.NewString(),
		Data:         map[string]string{"url": page},
		OnlyDeviceID: deviceID,
		OnlyPushed:   true,
	})
	if errors.Is(err, errQueueFull) || errors.Is(err, errStopped) {
		return huma.Error503ServiceUnavailable(err.Error())
	}
	return err
}

func pageAt(text string) (string, error) {
	page, err := url.Parse(strings.TrimSpace(text))
	if err != nil || page.Scheme != "http" && page.Scheme != "https" || page.Hostname() == "" || page.User != nil {
		return "", errNotAPage
	}
	if isPlain(page.Host) {
		return page.String(), nil
	}
	host, err := idna.Lookup.ToASCII(page.Hostname())
	if err != nil {
		return "", errNotAPage
	}
	if port := page.Port(); port != "" {
		host += ":" + port
	}
	page.Host = host
	return page.String(), nil
}

func isPlain(host string) bool {
	return !strings.ContainsFunc(host, func(character rune) bool { return character > unicode.MaxASCII })
}
