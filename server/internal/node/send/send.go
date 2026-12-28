package send

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"path/filepath"
	"sync"
	"time"

	"github.com/google/uuid"
	"golang.org/x/sync/semaphore"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/node"
)

const (
	largestChunk  = 16 << 20
	mostRestarts  = 3
	usualMedia    = "application/octet-stream"
	uploadsPath   = "/uploads"
	introducePath = "/upload-introductions"
	keyHeader     = "Idempotency-Key"
)

type Way string

const (
	Direct  Way = "direct"
	Through Way = "hub"
	Earlier Way = "earlier"
)

type Progress struct {
	Name     string
	Reading  bool
	Way      Way
	UploadID string
	Done     int64
	Size     int64
}

type Options struct {
	Settings config.Node
	Patience time.Duration
	Report   func(Progress)
	Wait     func(cause error)
	Logger   *slog.Logger
}

type Parcel struct {
	Path      string
	Name      string
	Recipient Recipient
	Keep      time.Duration
	Again     bool
	Request   string
	Group     *Group
	Folder    string
	Root      string

	seen *seen
}

type Sender struct {
	hub     peer
	options Options
	pause   func(ctx context.Context, delay time.Duration) error
	ready   *readyFiles
	waits   waits
	reading *semaphore.Weighted
	toHub   *semaphore.Weighted

	mutex          sync.Mutex
	straightPhones map[string]bool
	computers      map[string]reachedComputer
	notTaken       map[string]string
}

type reachedComputer struct {
	address  string
	requests *node.HubRequests
}

func New(options Options) (*Sender, error) {
	requests, err := node.NewHubRequests(options.Settings)
	if err != nil {
		return nil, err
	}
	var telling sync.Mutex
	options.Report = oneAtATime(&telling, options.Report)
	options.Wait = oneAtATime(&telling, options.Wait)
	logger := options.Logger
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	return &Sender{
		hub:     peer{requests: requests},
		options: options,
		pause:   sleep,
		ready:   newReadyFiles(node.NewTailnet(options.Settings), options.Settings.ReceivePort, logger),
		waits:   usualWaits,
		reading: semaphore.NewWeighted(1),
		toHub:   semaphore.NewWeighted(1),

		straightPhones: map[string]bool{},
		computers:      map[string]reachedComputer{},
		notTaken:       map[string]string{},
	}, nil
}

func (s *Sender) WhyNotTaken(deviceID string) string {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return s.notTaken[deviceID]
}

func (s *Sender) noteAnswerOf(deviceID string, err error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.notTaken[deviceID] = reasonNotToTake(err)
}

func (s *Sender) computerAt(address, deviceID string) (*node.HubRequests, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if known, found := s.computers[deviceID]; found && known.address == address {
		return known.requests, nil
	}
	settings := s.options.Settings
	settings.HubURL, settings.HubDevice, settings.StateDir = address, deviceID, ""
	requests, err := node.NewHubRequests(settings)
	if err != nil {
		return nil, fmt.Errorf("the address of the computer: %w", err)
	}
	s.computers[deviceID] = reachedComputer{address: address, requests: requests}
	return requests, nil
}

func oneAtATime[News any](telling *sync.Mutex, tell func(News)) func(News) {
	return func(news News) {
		telling.Lock()
		defer telling.Unlock()
		tell(news)
	}
}

func (s *Sender) Send(ctx context.Context, parcel Parcel) (Way, error) {
	return s.SendTelling(ctx, parcel, s.options.Report)
}

func (s *Sender) SendTelling(ctx context.Context, parcel Parcel, report func(Progress)) (_ Way, err error) {
	source, err := s.read(ctx, parcel, report)
	if err != nil {
		return "", err
	}
	defer func() { err = errors.Join(err, source.file.Close()) }()
	delivery := delivery{sender: s, source: source, parcel: parcel, key: source.keyFor(parcel), tell: report}
	if parcel.Recipient.ID != "" && source.size > 0 {
		way, err := delivery.withoutHub(ctx)
		if way != "" || err != nil {
			return way, err
		}
	}
	return delivery.throughHub(ctx)
}

func (s *Sender) read(ctx context.Context, parcel Parcel, report func(Progress)) (*source, error) {
	if err := s.reading.Acquire(ctx, 1); err != nil {
		return nil, err
	}
	defer s.reading.Release(1)
	return openSource(ctx, parcel, func(done, size int64) {
		report(Progress{Name: nameOf(parcel), Reading: true, Done: done, Size: size})
	})
}

type delivery struct {
	sender *Sender
	source *source
	parcel Parcel
	key    string
	tell   func(Progress)
}

func (d delivery) withoutHub(ctx context.Context) (Way, error) {
	if d.sender.fetchesStraight(ctx, d.parcel.Recipient.ID) {
		return d.toPhone(ctx)
	}
	return d.straight(ctx)
}

func (d delivery) throughHub(ctx context.Context) (Way, error) {
	if err := d.sender.toHub.Acquire(ctx, 1); err != nil {
		return "", err
	}
	defer d.sender.toHub.Release(1)
	for restarts := 0; ; restarts++ {
		begun, err := d.begin(ctx)
		if err != nil {
			return "", err
		}
		if begun.isComplete() && begun.SizeBytes > 0 {
			return Earlier, nil
		}
		_, err = d.moveTo(ctx, d.sender.hub, Through, begun, d.sender.newPatience())
		if isRefusal(err, http.StatusNotFound) && restarts < mostRestarts {
			continue
		}
		return Through, err
	}
}

func (d delivery) begin(ctx context.Context) (upload, error) {
	body := struct {
		Name        string `json:"name"`
		MediaType   string `json:"mediaType"`
		SizeBytes   int64  `json:"sizeBytes"`
		SHA256      string `json:"sha256"`
		RecipientID string `json:"recipientId,omitempty"`
		KeepSeconds int64  `json:"keepSeconds,omitempty"`

		Group *membership `json:"group,omitempty"`
	}{
		Name:        d.source.name,
		MediaType:   mediaTypeOf(d.source.name),
		SizeBytes:   d.source.size,
		SHA256:      d.source.sum,
		RecipientID: d.parcel.Recipient.ID,
		KeepSeconds: int64(d.parcel.Keep / time.Second),
		Group:       d.parcel.membership(),
	}
	var begun upload
	ask := func() error {
		return d.sender.hub.ask(ctx, http.MethodPost, uploadsPath, http.Header{keyHeader: {d.key}}, body, &begun)
	}
	err := d.sender.untilAnswered(ctx, ask)
	if body.Group != nil && isRefusal(err, http.StatusUnprocessableEntity) {
		body.Group = nil
		err = d.sender.untilAnswered(ctx, ask)
	}
	if isRefusal(err, http.StatusGone) {
		return begun, fmt.Errorf("%s was sent before and deleted on the hub. --again sends it once more", d.parcel.Group.Name)
	}
	return begun, err
}

func mediaTypeOf(name string) string {
	mediaType, _, err := mime.ParseMediaType(mime.TypeByExtension(filepath.Ext(name)))
	if err != nil {
		return usualMedia
	}
	return mediaType
}

func (d delivery) moveTo(ctx context.Context, target peer, way Way, from upload, patience *patience) (int64, error) {
	offset, limit := from.ReceivedBytes, int64(largestChunk)
	if from.MaxChunkBytes > 0 {
		limit = min(limit, from.MaxChunkBytes)
	}
	report := func(done int64) {
		progress := Progress{Name: d.source.name, Way: way, Done: done, Size: d.source.size}
		if way == Through {
			progress.UploadID = from.ID.String()
		}
		d.tell(progress)
	}
	report(offset)
	for offset < d.source.size {
		length := min(d.source.size-offset, limit)
		err := target.append(ctx, from.ID, offset, io.NewSectionReader(d.source.file, offset, length), length)
		if err == nil {
			offset += length
			patience.progressed()
			report(offset)
			continue
		}
		if err := errors.Join(ctx.Err(), d.source.check()); err != nil {
			return offset, err
		}
		if !isWorthRepeating(err) {
			return offset, err
		}
		reached, askErr := target.upload(ctx, from.ID)
		if askErr == nil && reached.ReceivedBytes > offset {
			patience.progressed()
			offset = reached.ReceivedBytes
			report(offset)
			continue
		}
		if askErr != nil && !isWorthRepeating(askErr) {
			return offset, askErr
		}
		if err := patience.waitAfter(ctx, err); err != nil {
			return offset, err
		}
	}
	return offset, nil
}

type introduction struct {
	ComputerURL string    `json:"computerUrl"`
	UploadID    uuid.UUID `json:"uploadId"`
	SenderKey   string    `json:"senderKey"`
	ReceiverKey string    `json:"receiverKey"`
}

func (d delivery) straight(ctx context.Context) (Way, error) {
	for before := int64(-1); ; {
		start, reached, err := d.tryStraight(ctx)
		if err == nil && before < 0 && start == d.source.size {
			return Earlier, nil
		}
		if err == nil {
			return Direct, nil
		}
		if err := errors.Join(ctx.Err(), d.source.check()); err != nil {
			return "", err
		}
		if reached <= before {
			return "", nil
		}
		before = reached
	}
}

func (d delivery) tryStraight(ctx context.Context) (start, reached int64, err error) {
	body := struct {
		RecipientID string `json:"recipientId"`
		Name        string `json:"name"`
		SizeBytes   int64  `json:"sizeBytes"`
		SHA256      string `json:"sha256"`

		Group *membership `json:"group,omitempty"`
	}{RecipientID: d.parcel.Recipient.ID, Name: d.source.name, SizeBytes: d.source.size, SHA256: d.source.sum, Group: d.parcel.membership()}
	var introduced introduction
	ask := func() error {
		return d.sender.hub.ask(ctx, http.MethodPost, introducePath, http.Header{keyHeader: {d.key}}, body, &introduced)
	}
	err = ask()
	if body.Group != nil && isRefusal(err, http.StatusUnprocessableEntity) {
		body.Group = nil
		err = ask()
	}
	d.sender.noteAnswerOf(d.parcel.Recipient.ID, err)
	if err != nil {
		return -1, -1, err
	}
	requests, err := d.sender.computerAt(introduced.ComputerURL, d.parcel.Recipient.ID)
	if err != nil {
		return -1, -1, err
	}
	computer := peer{requests: requests, key: introduced.SenderKey, proof: introduced.ReceiverKey}
	from, err := computer.upload(ctx, introduced.UploadID)
	if err != nil {
		return -1, -1, err
	}
	reached, err = d.moveTo(ctx, computer, Direct, from, d.sender.newShortPatience())
	return from.ReceivedBytes, reached, err
}
