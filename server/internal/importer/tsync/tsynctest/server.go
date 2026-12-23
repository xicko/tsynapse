package tsynctest

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"slices"
	"sync"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"
)

const databaseName = "tsync"

var reads = []string{"hello", "ismaster", "isMaster", "ping", "find", "getMore", "killCursors", "endSessions", "saslStart"}

type Refusal struct {
	Command string
	Code    int
	Message string
}

type Server struct {
	t           *testing.T
	listener    net.Listener
	connections sync.WaitGroup

	mutex       sync.Mutex
	open        map[net.Conn]bool
	collections map[string][]bson.Raw
	cursors     map[int64][]bson.Raw
	nextCursor  int64
	commands    []string
	refusal     Refusal
	beforeFind  func(collection string)
}

func New(t *testing.T) *Server {
	t.Helper()
	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server := &Server{
		t:           t,
		listener:    listener,
		open:        map[net.Conn]bool{},
		collections: map[string][]bson.Raw{},
		cursors:     map[int64][]bson.Raw{},
	}
	server.connections.Go(server.accept)
	t.Cleanup(server.close)
	return server
}

func (s *Server) Address(user string) string {
	if user != "" {
		user += "@"
	}
	return "mongodb://" + user + s.listener.Addr().String() + "/" + databaseName + "?authSource=admin"
}

func (s *Server) Insert(collection string, documents ...any) {
	s.t.Helper()
	s.mutex.Lock()
	defer s.mutex.Unlock()
	for _, document := range documents {
		encoded, err := bson.Marshal(document)
		if err != nil {
			s.t.Fatal(err)
		}
		s.collections[collection] = append(s.collections[collection], encoded)
	}
	slices.SortStableFunc(s.collections[collection], func(one, other bson.Raw) int {
		return bytes.Compare(one.Lookup("_id").Value, other.Lookup("_id").Value)
	})
}

func (s *Server) Remove(collection string) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	delete(s.collections, collection)
}

func (s *Server) Refuse(refusal Refusal) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.refusal = refusal
}

func (s *Server) BeforeFind(do func(collection string)) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.beforeFind = do
}

func (s *Server) Commands() []string {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return slices.Clone(s.commands)
}

func (s *Server) accept() {
	for {
		connection, err := s.listener.Accept()
		if err != nil {
			return
		}
		s.mutex.Lock()
		s.open[connection] = true
		s.mutex.Unlock()
		s.connections.Go(func() { s.serve(connection) })
	}
}

func (s *Server) close() {
	if err := s.listener.Close(); err != nil && !errors.Is(err, net.ErrClosed) {
		s.t.Error(err)
	}
	s.mutex.Lock()
	for connection := range s.open {
		_ = connection.Close()
	}
	s.mutex.Unlock()
	s.connections.Wait()
}

func (s *Server) serve(connection net.Conn) {
	defer func() {
		s.mutex.Lock()
		defer s.mutex.Unlock()
		delete(s.open, connection)
		_ = connection.Close()
	}()
	for {
		request, err := readMessage(connection)
		if errors.Is(err, errMessage) {
			s.t.Error(err)
		}
		if err != nil {
			return
		}
		answer, err := bson.Marshal(s.answer(request.command))
		if err != nil {
			s.t.Error(err)
			return
		}
		if _, err := connection.Write(request.reply(answer)); err != nil {
			return
		}
	}
}

func (s *Server) answer(command bson.Raw) bson.D {
	elements, err := command.Elements()
	if err != nil || len(elements) == 0 {
		s.t.Errorf("a command could not be read: %v", err)
		return failure(1, "unreadable")
	}
	name := elements[0].Key()
	s.mutex.Lock()
	s.commands = append(s.commands, name)
	refusal, beforeFind := s.refusal, s.beforeFind
	s.mutex.Unlock()
	if !slices.Contains(reads, name) {
		s.t.Errorf("the old side received the command %s", name)
		return failure(13, "only reading is allowed")
	}
	if refusal.Command == name {
		return failure(refusal.Code, refusal.Message)
	}
	switch name {
	case "find":
		collection := elements[0].Value().StringValue()
		if beforeFind != nil {
			beforeFind(collection)
		}
		return s.find(command, collection)
	case "getMore":
		return s.more(command, elements[0].Value().Int64())
	case "hello", "ismaster", "isMaster":
		return greeting()
	default:
		return bson.D{{Key: "ok", Value: 1}}
	}
}

func (s *Server) find(command bson.Raw, collection string) bson.D {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return s.batch(command, "firstBatch", collection, slices.Clone(s.collections[collection]))
}

func (s *Server) more(command bson.Raw, cursor int64) bson.D {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	rest := s.cursors[cursor]
	delete(s.cursors, cursor)
	return s.batch(command, "nextBatch", command.Lookup("collection").StringValue(), rest)
}

func (s *Server) batch(command bson.Raw, field, collection string, documents []bson.Raw) bson.D {
	size := len(documents)
	if value, err := command.LookupErr("batchSize"); err == nil {
		size = min(size, int(value.AsInt64()))
	}
	cursor := int64(0)
	if size < len(documents) {
		s.nextCursor++
		cursor = s.nextCursor
		s.cursors[cursor] = documents[size:]
	}
	items := bson.A{}
	for _, document := range documents[:size] {
		items = append(items, document)
	}
	return bson.D{
		{Key: "cursor", Value: bson.D{
			{Key: "id", Value: cursor},
			{Key: "ns", Value: databaseName + "." + collection},
			{Key: field, Value: items},
		}},
		{Key: "ok", Value: 1},
	}
}

func greeting() bson.D {
	return bson.D{
		{Key: "ismaster", Value: true},
		{Key: "isWritablePrimary", Value: true},
		{Key: "maxBsonObjectSize", Value: 16 << 20},
		{Key: "maxMessageSizeBytes", Value: 48000000},
		{Key: "maxWriteBatchSize", Value: 100000},
		{Key: "logicalSessionTimeoutMinutes", Value: 30},
		{Key: "minWireVersion", Value: 0},
		{Key: "maxWireVersion", Value: 25},
		{Key: "ok", Value: 1},
	}
}

func failure(code int, message string) bson.D {
	return bson.D{
		{Key: "ok", Value: 0},
		{Key: "code", Value: code},
		{Key: "errmsg", Value: message},
	}
}

type message struct {
	id      uint32
	legacy  bool
	command bson.Raw
}

const (
	replyCode   = 1
	queryCode   = 2004
	messageCode = 2013
	headerSize  = 16
	flagsSize   = 4
)

var errMessage = errors.New("the message is not one that a client of today sends")

func readMessage(connection io.Reader) (message, error) {
	header := make([]byte, headerSize)
	if _, err := io.ReadFull(connection, header); err != nil {
		return message{}, err
	}
	length := binary.LittleEndian.Uint32(header)
	if length < headerSize+flagsSize || length > 64<<20 {
		return message{}, errMessage
	}
	body := make([]byte, length-headerSize)
	if _, err := io.ReadFull(connection, body); err != nil {
		return message{}, err
	}
	request := message{id: binary.LittleEndian.Uint32(header[4:])}
	body = body[flagsSize:]
	switch binary.LittleEndian.Uint32(header[12:]) {
	case messageCode:
		if len(body) == 0 || body[0] != 0 {
			return message{}, errMessage
		}
		body = body[1:]
	case queryCode:
		_, rest, found := bytes.Cut(body, []byte{0})
		if !found || len(rest) < 8 {
			return message{}, errMessage
		}
		request.legacy = true
		body = rest[8:]
	default:
		return message{}, errMessage
	}
	command, err := bson.ReadDocument(bytes.NewReader(body))
	if err != nil {
		return message{}, err
	}
	request.command = command
	return request, nil
}

func (m message) reply(document []byte) []byte {
	code, frontSize := uint32(messageCode), uint32(flagsSize+1)
	if m.legacy {
		code, frontSize = replyCode, 20
	}
	front := make([]byte, frontSize)
	if m.legacy {
		binary.LittleEndian.PutUint32(front[16:], 1)
	}
	answer := binary.LittleEndian.AppendUint32(nil, headerSize+frontSize+binary.LittleEndian.Uint32(document))
	answer = binary.LittleEndian.AppendUint32(answer, 0)
	answer = binary.LittleEndian.AppendUint32(answer, m.id)
	answer = binary.LittleEndian.AppendUint32(answer, code)
	return append(append(answer, front...), document...)
}
