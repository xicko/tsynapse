package tsync

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/event"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type Collection string

const (
	Settings      Collection = "settings"
	DeviceConfigs Collection = "deviceconfigs"
	BlockRules    Collection = "notificationssyncdenylists"
	Jobs          Collection = "cronconfigs"
	Files         Collection = "storagefiles"
	Notifications Collection = "notificationssynclogs"
)

const (
	batchSize       = 500
	connectTimeout  = 10 * time.Second
	closeTimeout    = 5 * time.Second
	defaultDatabase = "test"
)

var (
	errAddress = errors.New("the MongoDB address is not valid or its name cannot be looked up. Characters such as @ : / % in the password have to be percent-encoded")

	readCommands = []string{
		"find", "getMore", "killCursors", "endSessions",
		"hello", "isMaster", "ismaster", "ping",
		"saslStart", "saslContinue", "authenticate",
	}
)

type Database struct {
	client  *mongo.Client
	name    string
	secrets []string
}

func Open(address, name string) (*Database, error) {
	address = strings.TrimSpace(address)
	if hasLooseAt(address) {
		return nil, errAddress
	}
	if name == "" {
		name = databaseIn(address)
	}
	settings := options.Client().
		ApplyURI(address).
		SetAppName("tsynapse import").
		SetServerSelectionTimeout(connectTimeout).
		SetConnectTimeout(connectTimeout).
		SetRetryWrites(false).
		SetMonitor(&event.CommandMonitor{Started: refuseWrites}).
		SetLoggerOptions(options.Logger().SetSink(silence{}))
	if settings.Validate() != nil {
		return nil, errAddress
	}
	client, err := mongo.Connect(settings)
	if err != nil {
		return nil, errAddress
	}
	return &Database{client: client, name: name, secrets: secretsIn(address)}, nil
}

func (d *Database) Close(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), closeTimeout)
	defer cancel()
	if err := d.client.Disconnect(ctx); err != nil {
		return d.explain(err)
	}
	return nil
}

func (d *Database) Each(ctx context.Context, collection Collection, visit func(Document) error, fields ...string) error {
	order := bson.D{{Key: "_id", Value: 1}}
	reading := options.Find().SetSort(order).SetBatchSize(batchSize)
	if len(fields) > 0 {
		wanted := bson.D{}
		for _, field := range fields {
			wanted = append(wanted, bson.E{Key: field, Value: 1})
		}
		reading.SetProjection(wanted)
	}
	cursor, err := d.client.Database(d.name).Collection(string(collection)).Find(ctx, bson.D{}, reading)
	if err != nil {
		return d.explain(err)
	}
	for cursor.Next(ctx) {
		if err := visit(Document{raw: cursor.Current}); err != nil {
			return errors.Join(err, d.close(ctx, cursor))
		}
	}
	if err := cursor.Err(); err != nil {
		return errors.Join(d.explain(err), d.close(ctx, cursor))
	}
	return d.close(ctx, cursor)
}

func (d *Database) close(ctx context.Context, cursor *mongo.Cursor) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), closeTimeout)
	defer cancel()
	if err := cursor.Close(ctx); err != nil {
		return d.explain(err)
	}
	return nil
}

func (d *Database) explain(err error) error {
	return fmt.Errorf("read tsync: %w", concealed{cause: err, secrets: d.secrets})
}

func refuseWrites(_ context.Context, started *event.CommandStartedEvent) {
	if !slices.Contains(readCommands, started.CommandName) {
		panic("tsync is only read, so the command " + started.CommandName + " was not sent")
	}
}

type concealed struct {
	cause   error
	secrets []string
}

func (c concealed) Error() string {
	text := c.cause.Error()
	for _, secret := range c.secrets {
		text = strings.ReplaceAll(text, secret, "***")
	}
	return text
}

func (c concealed) Unwrap() error {
	return c.cause
}

type silence struct{}

func (silence) Info(int, string, ...any) {}

func (silence) Error(error, string, ...any) {}

func hasLooseAt(address string) bool {
	_, rest, _ := strings.Cut(address, "://")
	end := strings.IndexAny(rest, "/?")
	if end < 0 {
		return false
	}
	path, _, _ := strings.Cut(rest[end:], "?")
	return strings.Contains(path, "@") || !strings.Contains(rest[:end], "@") && strings.Contains(rest[end:], "@")
}

func databaseIn(address string) string {
	_, rest, _ := strings.Cut(address, "://")
	rest, _, _ = strings.Cut(rest, "?")
	_, path, _ := strings.Cut(rest, "/")
	name, err := url.PathUnescape(path)
	if err != nil || name == "" {
		return defaultDatabase
	}
	return name
}

func secretsIn(address string) []string {
	_, rest, _ := strings.Cut(address, "://")
	end := strings.LastIndex(rest, "@")
	if end < 0 {
		return nil
	}
	secrets := []string{}
	_, password, _ := strings.Cut(rest[:end], ":")
	for _, secret := range []string{rest[:end], password} {
		plain, err := url.PathUnescape(secret)
		if err == nil && plain != "" {
			secrets = append(secrets, plain)
		}
		if secret != "" {
			secrets = append(secrets, secret)
		}
	}
	return secrets
}
