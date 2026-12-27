//go:build unix

package folders

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

const (
	fakeWord = "fake-engine"
	ownID    = "AAAAAAA-AAAAAAA-AAAAAAA-AAAAAAA-AAAAAAA-AAAAAAA-AAAAAAA-AAAAAAA"
	otherID  = "BBBBBBB-BBBBBBB-BBBBBBB-BBBBBBB-BBBBBBB-BBBBBBB-BBBBBBB-BBBBBBB"

	appliedName = "applied.json"
	startsName  = "starts"
	saysName    = "says.json"
)

func TestMain(m *testing.M) {
	if len(os.Args) > 2 && os.Args[1] == fakeWord {
		if err := runFake(os.Args[2], os.Args[4]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}

type applied struct {
	Options options  `json:"options"`
	Devices []device `json:"devices"`
	Folders []folder `json:"folders"`
	Process int      `json:"process"`
	IsReady bool     `json:"isReady"`
}

type fakeEngine struct {
	home  string
	mutex sync.Mutex
	now   applied
}

func runFake(command, home string) error {
	settings, err := os.ReadFile(filepath.Join(home, settingsName))
	if err != nil || !strings.Contains(string(settings), "<globalAnnounceEnabled>false") {
		return fmt.Errorf("the engine would begin with its own settings: %w", err)
	}
	if command == "generate" {
		password, err := io.ReadAll(os.Stdin)
		if err != nil || len(password) < 20 || os.Args[5] != "--gui-user" || os.Args[7] != "--gui-password=-" {
			return fmt.Errorf("the page of the engine has no password: %w", err)
		}
		return nil
	}
	if os.Getenv("STNOUPGRADE") != "1" || os.Getenv("STPAUSED") != "1" || os.Getenv("TSYN_HUB_URL") != "" {
		return fmt.Errorf("the environment of the engine is wrong")
	}
	var before applied
	if content, err := os.ReadFile(filepath.Join(home, appliedName)); err == nil {
		_ = json.Unmarshal(content, &before)
	}
	fake := &fakeEngine{home: home, now: applied{Process: os.Getpid(), Devices: before.Devices, Folders: before.Folders}}
	starts, _ := os.ReadFile(filepath.Join(home, startsName))
	if err := os.WriteFile(filepath.Join(home, startsName), append(starts, '+'), 0o600); err != nil {
		return err
	}
	listener, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", os.Getenv("STGUIADDRESS"))
	if err != nil {
		return err
	}
	fmt.Printf("2026-12-25 12:00:00 INF GUI and API listening (address=%s log.pkg=api)\n", listener.Addr())
	return http.Serve(listener, fake)
}

func (f *fakeEngine) ServeHTTP(answer http.ResponseWriter, request *http.Request) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	if request.Header.Get("X-Api-Key") != os.Getenv("STGUIAPIKEY") {
		answer.WriteHeader(http.StatusForbidden)
		return
	}
	var err error
	asked := strings.TrimPrefix(request.URL.Path, "/rest/")
	gone := asked[strings.LastIndex(asked, "/")+1:]
	switch request.Method + " " + asked {
	case "GET system/status":
		_, _ = fmt.Fprintf(answer, `{"myID":%q,"lastDialStatus":%s}`, ownID, f.says("calls"))
		return
	case "GET system/connections", "GET stats/device", "GET folder/errors":
		_, _ = io.WriteString(answer, f.says(asked))
		return
	case "GET db/status":
		_, _ = io.WriteString(answer, f.says(request.URL.Query().Get("folder")))
		return
	case "POST system/shutdown":
		time.AfterFunc(10*time.Millisecond, func() { os.Exit(0) })
	case "PATCH config/options":
		f.now.IsReady = false
		err = json.NewDecoder(request.Body).Decode(&f.now.Options)
	case "GET config/devices":
		_ = json.NewEncoder(answer).Encode(f.now.Devices)
		return
	case "GET config/folders":
		_ = json.NewEncoder(answer).Encode(f.now.Folders)
		return
	case "PUT config/devices":
		f.now.Devices, err = joined(f.now.Devices, request.Body, func(one device) string { return one.ID })
	case "PUT config/folders":
		f.now.Folders, err = joined(f.now.Folders, request.Body, func(one folder) string { return one.ID })
		f.now.IsReady = true
	case "DELETE config/devices/" + gone:
		f.now.Devices = slices.DeleteFunc(f.now.Devices, func(one device) bool { return one.ID == gone })
	case "DELETE config/folders/" + gone:
		f.now.Folders = slices.DeleteFunc(f.now.Folders, func(one folder) bool { return one.ID == gone })
	default:
		answer.WriteHeader(http.StatusNotFound)
	}
	if err != nil {
		answer.WriteHeader(http.StatusBadRequest)
		return
	}
	content, _ := json.Marshal(f.now)
	path := filepath.Join(f.home, appliedName)
	if os.WriteFile(path+".half", content, 0o600) == nil {
		_ = os.Rename(path+".half", path)
	}
}

func (f *fakeEngine) says(what string) string {
	var says map[string]json.RawMessage
	content, _ := os.ReadFile(filepath.Join(f.home, saysName))
	if json.Unmarshal(content, &says) != nil || says[what] == nil {
		return "{}"
	}
	return string(says[what])
}

func joined[T any](held []T, body io.Reader, idOf func(one T) string) ([]T, error) {
	var sent []T
	if err := json.NewDecoder(body).Decode(&sent); err != nil {
		return held, err
	}
	for _, one := range sent {
		if index := slices.IndexFunc(held, func(other T) bool { return idOf(other) == idOf(one) }); index >= 0 {
			held[index] = one
		} else {
			held = append(held, one)
		}
	}
	return held, nil
}
