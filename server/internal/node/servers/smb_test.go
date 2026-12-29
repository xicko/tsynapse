package servers

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"io/fs"
	"net"
	"testing"

	"github.com/cloudsoda/go-smb2"

	"github.com/xicko/tsynapse/server/internal/node/servers/serverstest"
)

type said struct {
	net.Conn
	io.Reader
}

func (s said) Read(into []byte) (int, error) { return s.Reader.Read(into) }

func smbPacket(command uint16, status uint32, flags uint16) []byte {
	packet := make([]byte, 72)
	copy(packet, "\xfeSMB")
	binary.LittleEndian.PutUint32(packet[smbStatusAt:], status)
	binary.LittleEndian.PutUint16(packet[smbCommandAt:], command)
	binary.LittleEndian.PutUint16(packet[smbFlagsAt:], flags)
	return append(binary.BigEndian.AppendUint32(nil, uint32(len(packet))), packet...)
}

func TestAGuestBehindAPasswordIsNoLogin(t *testing.T) {
	t.Parallel()
	const moreToDo, encrypted = 0xC0000016, 4
	first := smbPacket(smbLoginCommand, moreToDo, 0)
	for name, step := range map[string]struct {
		packets [][]byte
		want    bool
	}{
		"a person":              {[][]byte{smbPacket(0, 0, 1), first, smbPacket(smbLoginCommand, 0, 0)}, true},
		"with encryption":       {[][]byte{first, smbPacket(smbLoginCommand, 0, encrypted)}, true},
		"a guest":               {[][]byte{first, smbPacket(smbLoginCommand, 0, 1)}, false},
		"nobody":                {[][]byte{first, smbPacket(smbLoginCommand, 0, 2)}, false},
		"nothing at the end":    {[][]byte{first}, false},
		"half of a packet":      {[][]byte{first, smbPacket(smbLoginCommand, 0, 0)[:40]}, false},
		"a size without an end": {[][]byte{{0, 0xff, 0xff, 0xff}, smbPacket(smbLoginCommand, 0, 0)}, false},
	} {
		connection := &watched{Conn: said{Reader: bytes.NewReader(bytes.Join(step.packets, nil))}, ended: make(chan struct{})}
		if _, err := io.ReadAll(connection); err != nil {
			t.Fatal(err)
		}
		if got := connection.isLoggedIn(); got != step.want {
			t.Errorf("%s is a login: %v", name, got)
		}
		connection.wantEnded(t)
	}
}

func (w *watched) wantEnded(t *testing.T) {
	t.Helper()
	select {
	case <-w.ended:
	default:
		t.Error("the end of the connection is not noticed")
	}
}

func TestWhatKeepsAnSMBServerAwayIsTold(t *testing.T) {
	t.Parallel()
	for problem, want := range map[error]error{
		&smb2.ResponseError{Code: 0xC000006D}: ErrLogin,
		fs.ErrPermission:                      ErrLogin,
		&smb2.InvalidResponseError{Message: "guest account doesn't support signing"}: ErrLogin,
		&smb2.InvalidResponseError{Message: "broken negotiate response format"}:      ErrNoFiles,
		&smb2.TransportError{Err: net.ErrClosed}:                                     ErrUnreachable,
	} {
		if got := smbLoginProblem(problem); !errors.Is(got, want) {
			t.Errorf("%v is told as %v, want %v", problem, got, want)
		}
	}
	other := serverstest.ServeSFTP(t, t.TempDir())
	if _, err := Connect(t.Context(), Server{Kind: SMB, Host: other.Host, Port: other.Port, Login: "ada", Password: "made-up"}); err == nil || len(other.Passwords()) != 0 {
		t.Errorf("a server of another kind is %v", err)
	}
}

func TestANameThatLeadsOutOfAShareIsNotThere(t *testing.T) {
	t.Parallel()
	for _, full := range []string{"/C:/x", `/a\b/x`} {
		if _, _, err := (&smbSession{}).at(full); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("%s is %v", full, err)
		}
	}
}
