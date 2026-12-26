//go:build unix

package folders

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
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
	fake := &fakeEngine{home: home, now: applied{Process: os.Getpid()}}
	starts, _ := os.ReadFile(filepath.Join(home, startsName))
	if err := os.WriteFile(filepath.Join(home, startsName), append(starts, '+'), 0o600); err != nil {
		return err
	}
	listener, err := net.Listen("tcp", os.Getenv("STGUIADDRESS"))
	if err != nil {
		return err
	}
	fmt.Printf("2026-12-25 12:00:00 INF GUI and API listening (address=%s log.pkg=api)\n", listener.Addr())
	return http.Serve(listener, fake)
}

func (f *fakeEngine) ServeHTTP(answer http.ResponseWriter, request *http.Request) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	if request.Header.Get("X-API-Key") != os.Getenv("STGUIAPIKEY") {
		answer.WriteHeader(http.StatusForbidden)
		return
	}
	var err error
	switch request.Method + " " + strings.TrimPrefix(request.URL.Path, "/rest/") {
	case "GET system/status":
		_ = json.NewEncoder(answer).Encode(status{ID: ownID})
	case "POST system/shutdown":
		time.AfterFunc(10*time.Millisecond, func() { os.Exit(0) })
	case "PATCH config/options":
		f.now.IsReady = false
		err = json.NewDecoder(request.Body).Decode(&f.now.Options)
	case "PUT config/devices":
		f.now.Devices = nil
		err = json.NewDecoder(request.Body).Decode(&f.now.Devices)
	case "PUT config/folders":
		f.now.Folders = nil
		err = json.NewDecoder(request.Body).Decode(&f.now.Folders)
		f.now.IsReady = true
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
