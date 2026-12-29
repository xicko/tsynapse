package core

import (
	"context"

	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/wording"
)

type Approvers interface {
	WhyNotApprover(ctx context.Context, caller identity.Caller) (string, error)
}

type Consent struct {
	Kind    string
	Subject any
	Says    wording.Text
	Detail  string
	Quiet   bool
}

type Consents interface {
	Need(ctx context.Context, wanted Consent) error
}
