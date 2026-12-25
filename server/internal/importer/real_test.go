package importer

import (
	"context"
	"maps"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/xicko/tsynapse/server/internal/importer/tsync"
)

const (
	reader         = "reader"
	readerPassword = "p@ss/w:rd%"
)

type realServer struct {
	t       *testing.T
	address *url.URL
	client  *mongo.Client
	name    string
}

func newRealServer(t *testing.T) *realServer {
	t.Helper()
	given := os.Getenv("TSYN_TEST_MONGO_URI")
	if given == "" {
		t.Skip("TSYN_TEST_MONGO_URI names no MongoDB for this test")
	}
	address, err := url.Parse(given)
	if err != nil {
		t.Fatal("TSYN_TEST_MONGO_URI is not an address")
	}
	client, err := mongo.Connect(options.Client().ApplyURI(given))
	if err != nil {
		t.Fatal(err)
	}
	server := &realServer{t: t, address: address, client: client, name: "tsync_" + strings.ReplaceAll(uuid.NewString(), "-", "")[:12]}
	t.Cleanup(func() {
		if err := client.Database(server.name).RunCommand(context.Background(), bson.M{"dropAllUsersFromDatabase": 1}).Err(); err != nil {
			t.Error(err)
		}
		if err := client.Database(server.name).Drop(context.Background()); err != nil {
			t.Error(err)
		}
		if err := client.Disconnect(context.Background()); err != nil {
			t.Error(err)
		}
	})
	server.command(bson.D{
		{Key: "createUser", Value: reader},
		{Key: "pwd", Value: readerPassword},
		{Key: "roles", Value: bson.A{bson.M{"role": "read", "db": server.name}}},
	})
	return server
}

func (r *realServer) command(command any) bson.M {
	r.t.Helper()
	answer := bson.M{}
	if err := r.client.Database(r.name).RunCommand(r.t.Context(), command).Decode(&answer); err != nil {
		r.t.Fatal(err)
	}
	return answer
}

func (r *realServer) Insert(collection string, documents ...any) {
	r.t.Helper()
	if _, err := r.client.Database(r.name).Collection(collection).InsertMany(r.t.Context(), documents); err != nil {
		r.t.Fatal(err)
	}
}

func (r *realServer) Address(user string) string {
	address := *r.address
	address.User = url.UserPassword(user, readerPassword)
	address.Path = "/" + r.name
	address.RawQuery = url.Values{"authSource": {r.name}}.Encode()
	return address.String()
}

func (r *realServer) state() any {
	return r.command(bson.M{"dbHash": 1})["md5"]
}

func TestAgainstARealServer(t *testing.T) {
	t.Parallel()
	server := newRealServer(t)
	w := newWorldWith(t, server, reader)
	w.fill()
	at := time.Now().Add(-time.Hour)
	const more = 2500
	many := make([]any, 0, more)
	for index := range more {
		document := notification(at.Add(time.Duration(index)*time.Millisecond), "a title", "a text")
		document["_id"] = bson.NewObjectID()
		many = append(many, document)
	}
	server.Insert(string(tsync.Notifications), many...)
	want := maps.Clone(filled)
	want[kindNotifications] = counts{found: more + 3, imported: more + 2, skipped: 1}

	before := server.state()
	if got := countsOf(w.dry().run()); !maps.Equal(got, want) {
		t.Errorf("planned %v, want %v", got, want)
	}
	if got := countsOf(w.run()); !maps.Equal(got, want) {
		t.Errorf("counted %v, want %v", got, want)
	}
	stored := w.snapshot()
	w.run()
	if w.snapshot() != stored {
		t.Error("the second run changed something")
	}
	if after := server.state(); after != before || before == nil {
		t.Errorf("tsync was changed: %v became %v", before, after)
	}
}

func TestARealServerThatRefusesTheLogin(t *testing.T) {
	t.Parallel()
	server := newRealServer(t)
	source, err := tsync.Open(server.Address("nobody"), "")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = source.Close(t.Context()) }()
	err = source.Each(t.Context(), tsync.Jobs, func(tsync.Document) error { return nil })
	if err == nil || !strings.Contains(err.Error(), "Authentication failed") {
		t.Fatalf("a wrong login gave %v", err)
	}
	encoded := url.UserPassword("", readerPassword).String()[1:]
	if strings.Contains(err.Error(), readerPassword) || strings.Contains(err.Error(), encoded) {
		t.Fatalf("the error shows the password: %v", err)
	}
}
