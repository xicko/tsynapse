package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"os"

	"github.com/xicko/tsynapse/server/internal/nodelink"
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

func (claude) account(ctx context.Context, program string) (nodelink.AgentAccount, error) {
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
		return nodelink.AgentAccount{}, err
	}
	if begun.Account.isMissing() {
		return nodelink.AgentAccount{State: nodelink.AgentAccountLoggedOut}, nil
	}
	known := *begun.Account
	account := nodelink.AgentAccount{
		State: nodelink.AgentAccountRead, Name: known.Email, Organization: known.Organization, Plan: known.Subscription,
		Limits: usage.all(), Credits: claudeCredits(usage.Limits["extra_usage"]),
	}
	switch {
	case len(account.Limits) > 0:
	case known.Subscription == "" && usage.Subscription == "" && !usage.IsAvailable:
		account.State = nodelink.AgentAccountHasNoLimit
	default:
		account.State, account.Problem = nodelink.AgentAccountUnreadable, noLimits
	}
	return account, nil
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
	credits := &nodelink.AgentCredits{Used: new(*extra.Used * scale), Unit: cut(visible(extra.Currency), nameLimit)}
	if extra.Limit != nil {
		credits.Limit = new(*extra.Limit * scale)
	}
	return credits
}
