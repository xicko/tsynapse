package ownerkey

import (
	"crypto/rand"
	"encoding/binary"
	"math"
	"slices"
	"strconv"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock"
)

const (
	Lifetime   = 2 * time.Minute
	numberSize = 32
	purpose    = "tsynapse: the owner agrees to this action, version 1"
)

type Statement struct {
	Action       string `json:"action" doc:"What the owner agrees to, such as a policy for a session"`
	Subject      string `json:"subject" doc:"The id of what it happens to"`
	About        string `json:"about" doc:"The same in words that the phone shows"`
	Computer     string `json:"computer" doc:"The Tailscale id of the computer that asks"`
	ComputerName string `json:"computerName"`
	Number       []byte `json:"number" doc:"Counts once"`
	Until        int64  `json:"until" doc:"Seconds since 1970 by the clock of the computer that asks"`
}

func (s Statement) signedBytes() []byte {
	var signed []byte
	for _, part := range [][]byte{
		[]byte(purpose), []byte(s.Action), []byte(s.Subject), []byte(s.About), []byte(s.Computer),
		[]byte(s.ComputerName), s.Number, strconv.AppendInt(nil, s.Until, 10),
	} {
		signed = binary.BigEndian.AppendUint32(signed, uint32(min(len(part), math.MaxInt32)))
		signed = append(signed, part...)
	}
	return signed
}

type Asker struct {
	computer string
	name     string
	mu       sync.Mutex
	open     []Statement
}

func NewAsker(computer, name string) *Asker { return &Asker{computer: computer, name: name} }

func (a *Asker) Ask(action, subject, about string) Statement {
	number := make([]byte, numberSize)
	_, _ = rand.Read(number)
	asked := Statement{
		Action: action, Subject: subject, About: about, Computer: a.computer, ComputerName: a.name,
		Number: number, Until: clock.Now().Add(Lifetime).Unix(),
	}
	a.take(action, subject)
	a.mu.Lock()
	defer a.mu.Unlock()
	a.open = append(a.open, asked)
	return asked
}

func (a *Asker) Agreed(action, subject string, signature []byte, keys []PublicKey) error {
	asked, isOpen := a.take(action, subject)
	if !isOpen {
		return ErrNotAsked
	}
	if !slices.ContainsFunc(keys, func(key PublicKey) bool { return key.signed(asked, signature) }) {
		return ErrNotSigned
	}
	return nil
}

func (a *Asker) take(action, subject string) (Statement, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.dropLate()
	at := slices.IndexFunc(a.open, func(asked Statement) bool { return asked.Action == action && asked.Subject == subject })
	if at < 0 {
		return Statement{}, false
	}
	asked := a.open[at]
	a.open = slices.Delete(a.open, at, at+1)
	return asked, true
}

func (a *Asker) dropLate() {
	now := clock.Now().Unix()
	a.open = slices.DeleteFunc(a.open, func(asked Statement) bool { return asked.Until <= now })
}
