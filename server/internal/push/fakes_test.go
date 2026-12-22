package push

import (
	"bytes"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
)

const (
	fakeProject = "example-project"
	fakeAccess  = "access-secret"
	fakeTopic   = "topic-secret"
)

var fakeKey = sync.OnceValues(func() (string, error) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return "", err
	}
	encoded, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		return "", err
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: encoded})), nil
})

type reply struct {
	status     int
	retryAfter string
	body       string
}

func (r reply) write(response http.ResponseWriter) {
	response.Header().Set("Content-Type", "application/json")
	if r.retryAfter != "" {
		response.Header().Set("Retry-After", r.retryAfter)
	}
	response.WriteHeader(r.status)
	_, _ = response.Write([]byte(r.body))
}

func refusal(status int, code string) reply {
	body := `{"error":{"code":` + strconv.Itoa(status) + `,"status":"NOT_FOUND"}}`
	if code != "" {
		body = `{"error":{"status":"NOT_FOUND","message":"about the token","details":[` +
			`{"@type":"type.googleapis.com/google.rpc.BadRequest"},` +
			`{"@type":"type.googleapis.com/google.firebase.fcm.v1.FcmError","errorCode":"` + code + `"}]}}`
	}
	return reply{status: status, body: body}
}

type fakeFCM struct {
	server      *httptest.Server
	answer      func(sent fcmMessage, attempt int) reply
	signIn      func(attempt int) reply
	mutex       sync.Mutex
	received    []fcmMessage
	attempts    map[string]int
	bearers     []string
	assertions  []string
	unknownPath []string
}

func newFakeFCM(t *testing.T) *fakeFCM {
	t.Helper()
	fake := &fakeFCM{
		attempts: map[string]int{},
		answer:   func(fcmMessage, int) reply { return reply{status: http.StatusOK, body: `{"name":"sent"}`} },
		signIn: func(int) reply {
			return reply{status: http.StatusOK, body: `{"access_token":"` + fakeAccess + `","token_type":"Bearer","expires_in":3600}`}
		},
	}
	fake.server = httptest.NewServer(fake)
	t.Cleanup(fake.server.Close)
	return fake
}

func (f *fakeFCM) ServeHTTP(response http.ResponseWriter, request *http.Request) {
	switch request.URL.Path {
	case "/token":
		f.mutex.Lock()
		f.assertions = append(f.assertions, request.FormValue("assertion"))
		attempt := len(f.assertions)
		f.mutex.Unlock()
		f.signIn(attempt).write(response)
	case "/v1/projects/" + fakeProject + "/messages:send":
		var body fcmRequest
		if err := json.NewDecoder(request.Body).Decode(&body); err != nil {
			response.WriteHeader(http.StatusBadRequest)
			return
		}
		f.mutex.Lock()
		f.received = append(f.received, body.Message)
		f.bearers = append(f.bearers, request.Header.Get("Authorization"))
		f.attempts[body.Message.Token]++
		attempt := f.attempts[body.Message.Token]
		f.mutex.Unlock()
		f.answer(body.Message, attempt).write(response)
	default:
		f.mutex.Lock()
		f.unknownPath = append(f.unknownPath, request.URL.Path)
		f.mutex.Unlock()
		response.WriteHeader(http.StatusNotFound)
	}
}

func (f *fakeFCM) sent() []fcmMessage {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	return slices.Clone(f.received)
}

func (f *fakeFCM) tokens() []string {
	tokens := []string{}
	for _, message := range f.sent() {
		tokens = append(tokens, message.Token)
	}
	slices.Sort(tokens)
	return tokens
}

func (f *fakeFCM) scopes(t *testing.T) []string {
	t.Helper()
	f.mutex.Lock()
	defer f.mutex.Unlock()
	scopes := []string{}
	for _, assertion := range f.assertions {
		parts := strings.Split(assertion, ".")
		if len(parts) != 3 {
			t.Fatalf("the sign-in has %d parts", len(parts))
		}
		decoded, err := base64.RawURLEncoding.DecodeString(parts[1])
		if err != nil {
			t.Fatal(err)
		}
		var claims struct {
			Scope string `json:"scope"`
		}
		if err := json.Unmarshal(decoded, &claims); err != nil {
			t.Fatal(err)
		}
		scopes = append(scopes, claims.Scope)
	}
	return scopes
}

func (f *fakeFCM) credentials(t *testing.T, changes map[string]string) string {
	t.Helper()
	key, err := fakeKey()
	if err != nil {
		t.Fatal(err)
	}
	account := map[string]string{
		"type":         "service_account",
		"project_id":   fakeProject,
		"private_key":  key,
		"client_email": "hub@example.com",
		"token_uri":    f.server.URL + "/token",
	}
	for name, value := range changes {
		account[name] = value
	}
	encoded, err := json.Marshal(account)
	if err != nil {
		t.Fatal(err)
	}
	return writeFile(t, string(encoded))
}

func writeFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "credentials.json")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

type fakeNtfy struct {
	server   *httptest.Server
	answer   func(attempt int) reply
	mutex    sync.Mutex
	received []ntfyMessage
	requests []*http.Request
}

func newFakeNtfy(t *testing.T) *fakeNtfy {
	t.Helper()
	fake := &fakeNtfy{answer: func(int) reply { return reply{status: http.StatusOK, body: `{}`} }}
	fake.server = httptest.NewServer(fake)
	t.Cleanup(fake.server.Close)
	return fake
}

func (f *fakeNtfy) ServeHTTP(response http.ResponseWriter, request *http.Request) {
	var body ntfyMessage
	_ = json.NewDecoder(request.Body).Decode(&body)
	f.mutex.Lock()
	f.received = append(f.received, body)
	f.requests = append(f.requests, request)
	attempt := len(f.received)
	f.mutex.Unlock()
	f.answer(attempt).write(response)
}

func (f *fakeNtfy) sent() []ntfyMessage {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	return slices.Clone(f.received)
}

type logBuffer struct {
	mutex  sync.Mutex
	buffer bytes.Buffer
}

func (l *logBuffer) Write(line []byte) (int, error) {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	return l.buffer.Write(line)
}

func (l *logBuffer) String() string {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	return l.buffer.String()
}
