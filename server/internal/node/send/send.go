package send

import (
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"path/filepath"
	"time"

	"github.com/google/uuid"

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
	Name    string
	Reading bool
	Way     Way
	Done    int64
	Size    int64
}

type Options struct {
	Settings config.Node
	Patience time.Duration
	Report   func(Progress)
	Wait     func(cause error)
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
}

func New(options Options) (*Sender, error) {
	requests, err := node.NewHubRequests(options.Settings)
	if err != nil {
		return nil, err
	}
	return &Sender{hub: peer{requests: requests}, options: options, pause: sleep}, nil
}

func (s *Sender) Send(ctx context.Context, parcel Parcel) (_ Way, err error) {
	report := Progress{Name: parcel.Name}
	if report.Name == "" {
		report.Name = filepath.Base(parcel.Path)
	}
	source, err := openSource(ctx, parcel, func(done, size int64) {
		report.Reading, report.Done, report.Size = true, done, size
		s.options.Report(report)
	})
	if err != nil {
		return "", err
	}
	defer func() { err = errors.Join(err, source.file.Close()) }()
	delivery := delivery{sender: s, source: source, parcel: parcel, key: source.keyFor(parcel)}
	if parcel.Recipient.ID != "" && source.size > 0 {
		way, err := delivery.straight(ctx)
		if way != "" || err != nil {
			return way, err
		}
	}
	return delivery.throughHub(ctx)
}

type delivery struct {
	sender *Sender
	source *source
	parcel Parcel
	key    string
}

func (d delivery) throughHub(ctx context.Context) (Way, error) {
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
	d.report(way, offset)
	for offset < d.source.size {
		length := min(d.source.size-offset, limit)
		err := target.append(ctx, from.ID, offset, io.NewSectionReader(d.source.file, offset, length), length)
		if err == nil {
			offset += length
			patience.progressed()
			d.report(way, offset)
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
			d.report(way, offset)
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

func (d delivery) report(way Way, done int64) {
	d.sender.options.Report(Progress{Name: d.source.name, Way: way, Done: done, Size: d.source.size})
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
	if err != nil {
		return -1, -1, err
	}
	settings := d.sender.options.Settings
	settings.HubURL, settings.HubDevice, settings.StateDir = introduced.ComputerURL, d.parcel.Recipient.ID, ""
	requests, err := node.NewHubRequests(settings)
	if err != nil {
		return -1, -1, fmt.Errorf("the address of the computer: %w", err)
	}
	computer := peer{requests: requests, key: introduced.SenderKey, proof: introduced.ReceiverKey}
	from, err := computer.upload(ctx, introduced.UploadID)
	if err != nil {
		return -1, -1, err
	}
	reached, err = d.moveTo(ctx, computer, Direct, from, d.sender.newShortPatience())
	return from.ReceivedBytes, reached, err
}
