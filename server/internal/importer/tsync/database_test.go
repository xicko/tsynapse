package tsync

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/xicko/tsynapse/server/internal/importer/tsync/tsynctest"
)

func open(t *testing.T, address string) *Database {
	t.Helper()
	database, err := Open(address, "")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := database.Close(context.Background()); err != nil {
			t.Error(err)
		}
	})
	return database
}

func TestEveryDocumentIsReadAndNothingIsWritten(t *testing.T) {
	server := tsynctest.New(t)
	const count = 2*batchSize + 7
	for index := range count {
		server.Insert(string(Jobs), bson.M{"_id": bson.NewObjectID(), "name": "job", "sequence": index})
	}
	database := open(t, server.Address(""))
	seen := 0
	err := database.Each(t.Context(), Jobs, func(document Document) error {
		if document.text("name") != "job" {
			t.Errorf("read %v", document.raw)
		}
		seen++
		return nil
	})
	if err != nil || seen != count {
		t.Fatalf("read %d documents, %v, want %d", seen, err, count)
	}
	if commands := server.Commands(); !slices.Contains(commands, "find") || !slices.Contains(commands, "getMore") {
		t.Fatalf("the server saw %v", commands)
	}
}

func TestReadingStopsWithTheVisitorAndWithTheCaller(t *testing.T) {
	server := tsynctest.New(t)
	for range 2 * batchSize {
		server.Insert(string(Jobs), bson.M{"_id": bson.NewObjectID()})
	}
	database := open(t, server.Address(""))
	stop := errors.New("stop")
	if err := database.Each(t.Context(), Jobs, func(Document) error { return stop }); !errors.Is(err, stop) {
		t.Fatalf("Each() = %v, want the error of the visitor", err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	err := database.Each(ctx, Jobs, func(Document) error {
		cancel()
		return nil
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Each() = %v, want context.Canceled", err)
	}
	if !slices.Contains(server.Commands(), "killCursors") {
		t.Fatal("the cursor stayed open on the server")
	}
}

func TestAWriteNeverLeavesTheComputer(t *testing.T) {
	server := tsynctest.New(t)
	database := open(t, server.Address(""))
	collection := database.client.Database("tsync").Collection(string(Jobs))
	for name, write := range map[string]func(ctx context.Context) error{
		"insert": func(ctx context.Context) error {
			_, err := collection.InsertOne(ctx, bson.M{"name": "x"})
			return err
		},
		"update": func(ctx context.Context) error {
			_, err := collection.UpdateMany(ctx, bson.M{}, bson.M{"$set": bson.M{"name": "x"}})
			return err
		},
		"delete": func(ctx context.Context) error {
			_, err := collection.DeleteMany(ctx, bson.M{})
			return err
		},
		"find and change": func(ctx context.Context) error {
			return collection.FindOneAndDelete(ctx, bson.M{}).Err()
		},
		"aggregate with $out": func(ctx context.Context) error {
			_, err := collection.Aggregate(ctx, mongo.Pipeline{{{Key: "$out", Value: "copy"}}})
			return err
		},
		"index": func(ctx context.Context) error {
			_, err := collection.Indexes().CreateOne(ctx, mongo.IndexModel{Keys: bson.D{{Key: "name", Value: 1}}})
			return err
		},
		"drop": func(ctx context.Context) error {
			return collection.Drop(ctx)
		},
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("nothing stopped the command")
				}
			}()
			t.Errorf("the write ended with %v", write(t.Context()))
		})
	}
	for _, command := range server.Commands() {
		if !slices.Contains(readCommands, command) {
			t.Errorf("the server received %s", command)
		}
	}
}

func TestTheAddressIsNeverPartOfAnError(t *testing.T) {
	server := tsynctest.New(t)
	server.Refuse(tsynctest.Refusal{Command: "saslStart", Code: 18, Message: "no login for owner with pa:ss"})
	const user, password = "owner", "pa:ss"
	err := open(t, server.Address(user+":pa%3Ass")).Each(t.Context(), Jobs, func(Document) error { return nil })
	if err == nil {
		t.Fatal("a refused login was no problem")
	}
	for _, secret := range []string{password, "pa%3Ass"} {
		if strings.Contains(err.Error(), secret) {
			t.Fatalf("the error shows the password: %v", err)
		}
	}
	for name, address := range map[string]string{
		"a password that is not encoded":  "mongodb://owner:hidden@word/x@127.0.0.1/tsync",
		"a question mark in the password": "mongodb://owner:12?hidden@127.0.0.1/tsync",
		"an odd port":                     "mongodb://owner:hidden@127.0.0.1:notaport/tsync",
		"an unknown scheme":               "https://owner:hidden@127.0.0.1/tsync",
		"bad percent encoding":            "mongodb://owner:hidden%zz@127.0.0.1/tsync",
		"no address":                      "",
	} {
		t.Run(name, func(t *testing.T) {
			_, err := Open(address, "")
			if err == nil {
				t.Fatal("the address was accepted")
			}
			if strings.Contains(err.Error(), "hidden") || strings.Contains(err.Error(), "owner") {
				t.Fatalf("the error shows the address: %v", err)
			}
		})
	}
}

func TestTheDriverLogsNothing(t *testing.T) {
	t.Setenv("MONGODB_LOG_ALL", "debug")
	path := t.TempDir() + "/driver.log"
	t.Setenv("MONGODB_LOG_PATH", path)
	server := tsynctest.New(t)
	server.Insert(string(Notifications), bson.M{"_id": bson.NewObjectID(), "text": "private"})
	database := open(t, server.Address(""))
	if err := database.Each(t.Context(), Notifications, func(Document) error { return nil }); err != nil {
		t.Fatal(err)
	}
	if exists(path) {
		t.Fatal("the driver wrote its own log")
	}
}

func TestTheNameOfTheDatabase(t *testing.T) {
	for address, want := range map[string]string{
		"mongodb://127.0.0.1/tsync?authSource=admin":  "tsync",
		"mongodb://me:pw@127.0.0.1:27017/my%20tsync":  "my tsync",
		"mongodb://127.0.0.1":                         defaultDatabase,
		"mongodb://127.0.0.1/?replicaSet=rs0":         defaultDatabase,
		"mongodb+srv://me:pw@cluster.example/a?tls=1": "a",
	} {
		if got := databaseIn(address); got != want {
			t.Errorf("databaseIn(%q) = %q, want %q", address, got, want)
		}
	}
}
