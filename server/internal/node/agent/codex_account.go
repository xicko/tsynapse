package agent

import (
	"cmp"
	"context"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	codexSubscription = "chatgpt"
	codexCredits      = "credit"
	codexUnlimited    = "unlimited"
)

type codexAccount struct {
	Type      string  `json:"type"`
	Email     string  `json:"email"`
	Plan      string  `json:"planType"`
	Workspace *string `json:"workspaceName"`
}

type codexBucket struct {
	codexLimit
	ID      string `json:"limitId"`
	Credits *struct {
		HasCredits bool    `json:"hasCredits"`
		Unlimited  bool    `json:"unlimited"`
		Balance    *string `json:"balance"`
	} `json:"credits"`
	Own *struct {
		Unit     string `json:"unit"`
		Limit    string `json:"limit"`
		Used     string `json:"used"`
		ResetsAt int64  `json:"resetsAt"`
	} `json:"individualLimit"`
}

type codexRates struct {
	Main    codexBucket            `json:"rateLimits"`
	Buckets map[string]codexBucket `json:"rateLimitsByLimitId"`
}

func (codex) account(ctx context.Context, program string) (accountFound, error) {
	var known struct {
		Account *codexAccount `json:"account"`
	}
	var rates codexRates
	err := consultCodex(ctx, program, os.TempDir(), func(asked probe) error {
		if err := asked.call(2, "account/read", map[string]any{"refreshToken": false}, &known); err != nil {
			return fmt.Errorf("read the account of codex: %w", err)
		}
		if known.Account == nil || known.Account.Type != codexSubscription {
			return nil
		}
		return asked.call(3, "account/rateLimits/read", nil, &rates)
	})
	switch {
	case err != nil:
		return accountFound{}, err
	case known.Account == nil:
		return accountFound{AgentAccount: nodelink.AgentAccount{State: nodelink.AgentAccountLoggedOut}}, nil
	case known.Account.Type != codexSubscription:
		return accountFound{AgentAccount: nodelink.AgentAccount{State: nodelink.AgentAccountHasNoLimit}}, nil
	}
	account := nodelink.AgentAccount{
		State: nodelink.AgentAccountRead, Name: known.Account.Email, Plan: known.Account.Plan,
		Limits: rates.limits(), Credits: rates.Main.credits(),
	}
	if known.Account.Workspace != nil {
		account.Organization = *known.Account.Workspace
	}
	if len(account.Limits) == 0 && account.Credits == nil {
		account.State, account.Problem = nodelink.AgentAccountUnreadable, noLimits
	}
	return accountFound{AgentAccount: account}, nil
}

func (r codexRates) limits() []nodelink.AgentLimit {
	limits := r.Main.spans("")
	for _, id := range slices.Sorted(maps.Keys(r.Buckets)) {
		bucket := r.Buckets[id]
		if id != r.Main.ID && r.Main.ID != "" {
			limits = append(limits, bucket.spans(cmp.Or(bucket.Name, id))...)
		}
	}
	return limits
}

func (b codexBucket) spans(of string) []nodelink.AgentLimit {
	var limits []nodelink.AgentLimit
	for _, window := range []*codexWindow{b.Primary, b.Secondary} {
		if window == nil {
			continue
		}
		name := "Limit"
		if window.Minutes > 0 {
			name = spanOf(time.Duration(window.Minutes) * time.Minute)
		}
		if of != "" {
			name += ", " + of
		}
		limits = append(limits, nodelink.AgentLimit{Name: name, Used: window.Used, ResetsAt: momentOf(window.ResetsAt), WindowMinutes: window.Minutes})
	}
	return limits
}

func (b codexBucket) credits() *nodelink.AgentCredits {
	if own := b.Own; own != nil {
		used, limit := amountOf(own.Used), amountOf(own.Limit)
		if used != nil {
			return &nodelink.AgentCredits{
				Used: used, Limit: limit, Unlimited: own.Limit == codexUnlimited,
				Unit: shorten.Bytes(visible(cmp.Or(own.Unit, codexCredits)), nameLimit), ResetsAt: momentOf(own.ResetsAt),
			}
		}
	}
	if b.Credits == nil || !b.Credits.HasCredits {
		return nil
	}
	credits := &nodelink.AgentCredits{Unlimited: b.Credits.Unlimited, Unit: codexCredits}
	if b.Credits.Balance != nil {
		credits.Balance = amountOf(*b.Credits.Balance)
	}
	if credits.Balance == nil && !credits.Unlimited {
		return nil
	}
	return credits
}

func amountOf(text string) *float64 {
	amount, err := strconv.ParseFloat(text, 64)
	if err != nil || amount != amount || amount > 1e15 || amount < -1e15 {
		return nil
	}
	return &amount
}

func momentOf(seconds int64) *time.Time {
	if seconds <= 0 {
		return nil
	}
	moment := time.Unix(seconds, 0).UTC()
	return &moment
}
