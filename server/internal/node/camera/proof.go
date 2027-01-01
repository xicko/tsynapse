package camera

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/coder/websocket"
)

const (
	statusUnproven websocket.StatusCode = 4003

	byNode, byApp   = "node", "app"
	challengeLength = 32
	longestProof    = 1 << 10
	provingLasts    = 5 * time.Second
)

var (
	errNoChallenge = errors.New("the first message is no challenge of 32 bytes in hex")
	errWrongProof  = errors.New("the proof is wrong")
)

type proving struct {
	Challenge string `json:"challenge,omitempty"`
	Proof     string `json:"proof,omitempty"`
}

func (a *App) meet(ctx context.Context, socket *websocket.Conn, address string) error {
	ctx, cancel := context.WithTimeout(ctx, provingLasts)
	defer cancel()
	socket.SetReadLimit(longestProof)
	first, err := readProving(ctx, socket)
	if err != nil {
		return err
	}
	if random, err := hex.DecodeString(first.Challenge); err != nil || len(random) != challengeLength {
		return errNoChallenge
	}
	random := make([]byte, challengeLength)
	_, _ = rand.Read(random)
	own := hex.EncodeToString(random)
	answer, err := json.Marshal(proving{Challenge: own, Proof: proofOf(a.key, byNode, address, first.Challenge, own)})
	if err != nil {
		return err
	}
	if err := socket.Write(ctx, websocket.MessageText, answer); err != nil {
		return err
	}
	last, err := readProving(ctx, socket)
	if err != nil {
		return err
	}
	if !hmac.Equal([]byte(last.Proof), []byte(proofOf(a.key, byApp, address, first.Challenge, own))) {
		return errWrongProof
	}
	return nil
}

func readProving(ctx context.Context, socket *websocket.Conn) (read proving, err error) {
	_, data, err := socket.Read(ctx)
	if err != nil {
		return proving{}, err
	}
	return read, json.Unmarshal(data, &read)
}

func proofOf(key, who, address, ofApp, ofNode string) string {
	sum := hmac.New(sha256.New, []byte(key))
	_, _ = sum.Write([]byte(strings.Join([]string{who, address, ofApp, ofNode}, "\n")))
	return hex.EncodeToString(sum.Sum(nil))
}
