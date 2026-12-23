package nodes

import (
	"context"
	"encoding/hex"
	"fmt"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/hubproof"
)

type ProofInput struct {
	Challenge string `query:"challenge" required:"true" pattern:"^[0-9a-f]{64}$" doc:"32 bytes by chance, that the hub signs together with the id of its computer"`
}

func (s *Service) prove(ctx context.Context, input *ProofInput) (*core.Output[hubproof.Proof], error) {
	challenge, err := hex.DecodeString(input.Challenge)
	if err != nil {
		return nil, huma.Error422UnprocessableEntity("the challenge is not valid")
	}
	status, err := s.dependencies.Tailnet.Status(ctx)
	if err != nil {
		return nil, huma.Error503ServiceUnavailable("Tailscale does not answer", err)
	}
	if status.Self == nil || status.Self.ID == "" {
		return nil, huma.Error503ServiceUnavailable("Tailscale does not know this computer yet")
	}
	seed, err := s.queries.KeepHubKey(ctx, hubproof.NewSeed())
	if err != nil {
		return nil, fmt.Errorf("read the key of the hub: %w", err)
	}
	proof, err := hubproof.Make(seed, challenge, string(status.Self.ID))
	if err != nil {
		return nil, fmt.Errorf("prove that this is the hub: %w", err)
	}
	return &core.Output[hubproof.Proof]{Body: proof}, nil
}
