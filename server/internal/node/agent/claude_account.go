package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"os"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const noToken = "none"

type claudeAccount struct {
	Email        string `json:"email"`
	Organization string `json:"organization"`
	Subscription string `json:"subscriptionType"`
	Token        string `json:"tokenSource"`
}

type claudeExtra struct {
	IsEnabled bool     `json:"is_enabled"`
	Limit     *float64 `json:"monthly_limit"`
	Used      *float64 `json:"used_credits"`
	Currency  string   `json:"currency"`
	Decimals  *int     `json:"decimal_places"`
}

func (claude) account(ctx context.Context, program string) (accountFound, error) {
	var begun struct {
		Account *claudeAccount `json:"account"`
	}
	var usage struct {
		claudeAllowance
		IsAvailable  bool   `json:"rate_limits_available"`
		Subscription string `json:"subscription_type"`
	}
	err := lookInto(ctx, program, os.TempDir(), claudeProbe, func(asked probe) error {
		if err := asked.control(map[string]any{"subtype": "initialize"}, &begun); err != nil {
			return fmt.Errorf("begin with claude: %w", err)
		}
		if begun.Account.isMissing() {
			return nil
		}
		return asked.control(map[string]any{"subtype": "get_usage", "skip_behaviors": true}, &usage)
	})
	if err != nil {
		return accountFound{}, err
	}
	if begun.Account.isMissing() {
		return accountFound{AgentAccount: nodelink.AgentAccount{State: nodelink.AgentAccountLoggedOut}}, nil
	}
	known := *begun.Account
	account := nodelink.AgentAccount{
		State: nodelink.AgentAccountRead, Name: known.Email, Organization: known.Organization, Plan: known.Subscription,
		Limits: usage.known(), Credits: claudeCredits(usage.Limits["extra_usage"]),
	}
	beside := usage.beside()
	switch {
	case len(account.Limits)+len(beside) > 0:
	case known.Subscription == "" && usage.Subscription == "" && !usage.IsAvailable:
		account.State = nodelink.AgentAccountHasNoLimit
	default:
		account.State, account.Problem = nodelink.AgentAccountUnreadable, noLimits
	}
	return accountFound{AgentAccount: account, beside: beside}, nil
}

func (a *claudeAccount) isMissing() bool {
	return a == nil || a.Email == "" && (a.Token == "" || a.Token == noToken)
}

func claudeCredits(told json.RawMessage) *nodelink.AgentCredits {
	var extra claudeExtra
	if json.Unmarshal(told, &extra) != nil || !extra.IsEnabled || extra.Used == nil || extra.Decimals == nil {
		return nil
	}
	scale := math.Pow10(-min(max(*extra.Decimals, 0), 6))
	credits := &nodelink.AgentCredits{Used: new(*extra.Used * scale), Unit: shorten.Bytes(visible(extra.Currency), nameLimit)}
	if extra.Limit != nil {
		credits.Limit = new(*extra.Limit * scale)
	}
	return credits
}
