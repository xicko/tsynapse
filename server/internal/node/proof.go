package node

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"github.com/xicko/tsynapse/server/internal/hubproof"
	"github.com/xicko/tsynapse/server/internal/node/succession"
)

const largestProof = 4 << 10

var errNoProof = errors.New("it does not prove that it is the hub")

func (n *Node) follow(ctx context.Context, hub dialer) error {
	known := succession.Read(hub.folder, hub.device)
	if len(known.PublicKey) == 0 {
		return errAnotherDevice
	}
	proof, err := n.askForProof(ctx, hub)
	if err != nil {
		return fmt.Errorf("%w, and %w: %w", errAnotherDevice, errNoProof, err)
	}
	if !bytes.Equal(proof.PublicKey, known.PublicKey) {
		return fmt.Errorf("%w, and %w", errAnotherDevice, errNoProof)
	}
	known.MovedTo = proof.Device
	if err := succession.Write(hub.folder, known); err != nil {
		return err
	}
	n.logger.Warn("the hub moved to another computer and proved that it is the same hub", "from", known.Device, "to", proof.Device)
	return nil
}

func (n *Node) remember(ctx context.Context, hub dialer, device string) {
	if hub.device == "" || hub.folder == "" || device == thisComputer {
		return
	}
	proof, err := n.askForProof(ctx, hub)
	if err != nil {
		n.logger.Debug("ask the hub for its key", "error", err)
		return
	}
	known := succession.Read(hub.folder, hub.device)
	if !known.IsAt(proof.Device) || bytes.Equal(known.PublicKey, proof.PublicKey) {
		return
	}
	known.PublicKey = proof.PublicKey
	if err := succession.Write(hub.folder, known); err != nil {
		n.logger.Warn("this computer cannot follow the hub to a new server", "error", err)
	}
}

func (n *Node) askForProof(ctx context.Context, hub dialer) (proof hubproof.Proof, err error) {
	address, err := url.Parse(n.address)
	if err != nil {
		return proof, fmt.Errorf("TSYN_HUB_URL: %w", err)
	}
	challenge := hubproof.NewChallenge()
	address = address.JoinPath("/api/v1", hubproof.Path)
	address.RawQuery = url.Values{"challenge": {hex.EncodeToString(challenge)}}.Encode()
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address.String(), nil)
	if err != nil {
		return proof, fmt.Errorf("ask for a proof: %w", err)
	}
	hub.device = ""
	var device string
	response, err := hub.client(0, func(recognized string) { device = recognized }).Do(request)
	if err != nil {
		return proof, fmt.Errorf("ask for a proof: %w", err)
	}
	defer func() { err = errors.Join(err, response.Body.Close()) }()
	if response.StatusCode != http.StatusOK {
		return proof, fmt.Errorf("the answer is %d", response.StatusCode)
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, largestProof)).Decode(&proof); err != nil {
		return proof, fmt.Errorf("read the proof: %w", err)
	}
	return proof, proof.Check(challenge, device)
}
