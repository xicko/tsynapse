//go:build darwin || linux

package agent

import (
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

func (b *bench) accounts() []nodelink.AgentAccount {
	b.t.Helper()
	var answer nodelink.AgentAccounts
	if err := b.call(nodelink.MethodAgentAccounts, struct{}{}, &answer); err != nil {
		b.t.Fatal(err)
	}
	return answer.Accounts
}

func (b *bench) account(provider string) nodelink.AgentAccount {
	b.t.Helper()
	accounts := b.accounts()
	index := slices.IndexFunc(accounts, func(account nodelink.AgentAccount) bool { return account.Provider == provider })
	if index < 0 {
		b.t.Fatalf("%s has no account in %+v", provider, accounts)
	}
	return accounts[index]
}

func namesOfLimits(account nodelink.AgentAccount) []string {
	names := make([]string, 0, len(account.Limits))
	for _, limit := range account.Limits {
		names = append(names, limit.Name)
	}
	return names
}

func TestTheAccountOfClaudeIsReadWithItsLimits(t *testing.T) {
	t.Parallel()
	computer := agenttest.Install(t)
	resets := time.Now().Add(26 * time.Hour).UTC().Truncate(time.Second)
	computer.TellUsage(claudeName, map[string]any{"subscription_type": "max", "rate_limits_available": true, "rate_limits": map[string]any{
		"five_hour":        map[string]any{"utilization": 42, "resets_at": resets},
		"seven_day":        map[string]any{"utilization": 67, "resets_at": resets},
		"seven_day_opus":   map[string]any{"utilization": 3, "resets_at": resets},
		"seven_day_cowork": map[string]any{"utilization": 1, "resets_at": nil},
		"model_scoped":     []map[string]any{{"display_name": "Fable", "utilization": 12, "resets_at": resets}},
		"extra_usage":      map[string]any{"is_enabled": true, "monthly_limit": 2300, "used_credits": 568, "currency": "USD", "decimal_places": 2},
	}})
	b := newBench(t, computer, nil)
	account := b.account(claudeName)
	if slices.ContainsFunc(b.executor.limits.of(claudeName), func(limit nodelink.AgentLimit) bool { return limit.Name == "7 days, cowork" }) {
		t.Error("a limit that no session uses can stop a hand-over")
	}
	if account.State != nodelink.AgentAccountRead || account.Name != agenttest.AccountName || account.Organization != agenttest.Organization || account.Plan != "Claude Max" {
		t.Errorf("the account is %+v", account)
	}
	if names := namesOfLimits(account); !slices.Equal(names, []string{"5 hours", "7 days", "7 days, Opus", "7 days, Fable", "7 days, cowork"}) {
		t.Errorf("the limits are %q", names)
	}
	for place, minutes := range []int64{300, 10_080, 10_080, 10_080, 10_080} {
		if limit := account.Limits[place]; limit.WindowMinutes != minutes {
			t.Errorf("%s counts for %d minutes", limit.Name, limit.WindowMinutes)
		}
	}
	if weekly := account.Limits[1]; weekly.Used != 67 || weekly.ResetsAt == nil || !weekly.ResetsAt.Equal(resets) {
		t.Errorf("the weekly limit is %+v", weekly)
	}
	credits := account.Credits
	if credits == nil || credits.Used == nil || credits.Limit == nil || math.Abs(*credits.Used-5.68) > 1e-9 || *credits.Limit != 23 || credits.Unit != "USD" {
		t.Errorf("the extra usage is %+v", credits)
	}
}

func TestALimitThatClaudeDoesNotTellIsNotZero(t *testing.T) {
	t.Parallel()
	computer := agenttest.Install(t)
	computer.TellUsage(claudeName, map[string]any{"rate_limits_available": true, "rate_limits": map[string]any{
		"five_hour": nil, "seven_day": map[string]any{"utilization": 0, "resets_at": nil},
		"extra_usage": map[string]any{"is_enabled": false, "monthly_limit": 2300, "used_credits": 2568, "currency": "USD", "decimal_places": 2},
	}})
	account := newBench(t, computer, nil).account(claudeName)
	if names := namesOfLimits(account); !slices.Equal(names, []string{"7 days"}) || account.Limits[0].Used != 0 || account.Credits != nil {
		t.Errorf("the account is %+v", account)
	}
}

func TestTheAccountOfCodexIsReadWithItsLimits(t *testing.T) {
	t.Parallel()
	computer := agenttest.Install(t)
	resets := time.Now().Add(20 * 24 * time.Hour).Unix()
	main := map[string]any{
		"limitId": "codex", "limitName": nil,
		"primary":   map[string]any{"usedPercent": 12, "windowDurationMins": 300, "resetsAt": resets},
		"secondary": map[string]any{"usedPercent": 34, "windowDurationMins": 10_080, "resetsAt": resets},
		"credits":   map[string]any{"hasCredits": true, "unlimited": false, "balance": "12.5"},
	}
	computer.TellAccount(codexName, map[string]any{"type": "chatgpt", "email": agenttest.AccountName, "planType": "pro", "workspaceName": agenttest.Organization})
	computer.TellUsage(codexName, map[string]any{"rateLimits": main, "rateLimitsByLimitId": map[string]any{
		"codex": main,
		"other": map[string]any{"limitId": "other", "limitName": "Small", "primary": map[string]any{"usedPercent": 5, "windowDurationMins": nil, "resetsAt": nil}},
	}})
	account := newBench(t, computer, nil).account(codexName)
	if account.State != nodelink.AgentAccountRead || account.Name != agenttest.AccountName || account.Organization != agenttest.Organization || account.Plan != "pro" {
		t.Errorf("the account is %+v", account)
	}
	if names := namesOfLimits(account); !slices.Equal(names, []string{"5 hours", "7 days", "Limit, Small"}) {
		t.Fatalf("the limits are %q", names)
	}
	if monthly := account.Limits[1]; monthly.Used != 34 || monthly.ResetsAt == nil || monthly.ResetsAt.Unix() != resets || monthly.WindowMinutes != 10_080 || account.Limits[2].WindowMinutes != 0 {
		t.Errorf("a limit is %+v", monthly)
	}
	if account.Credits == nil || account.Credits.Balance == nil || *account.Credits.Balance != 12.5 {
		t.Errorf("the credits are %+v", account.Credits)
	}
}

func TestAnAccountWithoutLimitsSaysWhy(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		prepare func(computer *agenttest.Computer)
		state   string
		problem string
	}{
		"nobody logged in": {
			prepare: func(computer *agenttest.Computer) { computer.LogOut(claudeName); computer.LogOut(codexName) },
			state:   nodelink.AgentAccountLoggedOut,
		},
		"an API key": {
			prepare: func(computer *agenttest.Computer) {
				computer.TellAccount(claudeName, map[string]any{"tokenSource": "apiKeyHelper", "apiProvider": "firstParty"})
				computer.TellUsage(claudeName, map[string]any{"subscription_type": nil, "rate_limits_available": false, "rate_limits": nil})
				computer.TellAccount(codexName, map[string]any{"type": "apiKey"})
			},
			state: nodelink.AgentAccountHasNoLimit,
		},
		"nothing told": {
			prepare: func(computer *agenttest.Computer) {
				computer.TellUsage(claudeName, map[string]any{"subscription_type": "max", "rate_limits_available": true, "rate_limits": nil})
				computer.TellUsage(codexName, map[string]any{"rateLimits": map[string]any{}, "rateLimitsByLimitId": nil})
			},
			state: nodelink.AgentAccountUnreadable, problem: noLimits,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			computer := agenttest.Install(t)
			test.prepare(computer)
			accounts := newBench(t, computer, nil).accounts()
			if len(accounts) != 2 {
				t.Fatalf("the accounts are %+v", accounts)
			}
			for _, account := range accounts {
				if account.State != test.state || account.Problem != test.problem || len(account.Limits) != 0 {
					t.Errorf("the account is %+v", account)
				}
			}
		})
	}
}

func TestAProgramThatIsTooOldForLimitsSaysSo(t *testing.T) {
	t.Parallel()
	computer := agenttest.Install(t)
	computer.Outdate(claudeName)
	if account := newBench(t, computer, nil).account(claudeName); account.State != nodelink.AgentAccountUnreadable || account.Problem != tooOld {
		t.Fatalf("the account is %+v", account)
	}
}

func TestAnAccountIsNotAskedForEachTime(t *testing.T) {
	t.Parallel()
	computer := agenttest.Install(t)
	b := newBench(t, computer, nil)
	weekly := func(used int) map[string]any {
		return map[string]any{"rate_limits_available": true, "rate_limits": map[string]any{"seven_day": map[string]any{"utilization": used, "resets_at": nil}}}
	}
	computer.TellUsage(claudeName, weekly(10))
	b.account(claudeName)
	computer.TellUsage(claudeName, weekly(20))
	if account := b.account(claudeName); account.Limits[0].Used != 10 {
		t.Fatalf("the program was asked again at once: %+v", account)
	}
	b.executor.accounts.answers.mutex.Lock()
	for _, check := range b.executor.accounts.answers.checks {
		check.answer.at = check.answer.at.Add(-accountLifetime + 2*time.Second)
	}
	b.executor.accounts.answers.mutex.Unlock()
	if account := b.account(claudeName); account.Limits[0].Used != 10 || account.AgeMillis < (accountLifetime-3*time.Second).Milliseconds() {
		t.Fatalf("a kept answer does not tell its age: %+v", account)
	}
	b.executor.accounts.answers.mutex.Lock()
	for _, check := range b.executor.accounts.answers.checks {
		check.answer.at = check.answer.at.Add(-time.Hour)
	}
	b.executor.accounts.answers.mutex.Unlock()
	if account := b.account(claudeName); account.Limits[0].Used != 20 || account.AgeMillis > 10_000 {
		t.Fatalf("after a sleep of the computer the old answer is given: %+v", account)
	}
}

func TestTheHubIsToldWhenALimitChangesInASession(t *testing.T) {
	t.Parallel()
	b := newBench(t, agenttest.Install(t), func(executor *Executor) { executor.accounts.pause = 10 * time.Millisecond })
	told := make(chan nodelink.AgentAccounts, 10)
	b.hub.accounts = told
	b.link()
	b.waitForState(b.start(b.request(claudeName, b.computer.Folder("app"), "say hi")), stateIdle)
	select {
	case answer := <-told:
		if len(answer.Accounts) != 2 || answer.Accounts[0].Name != agenttest.AccountName {
			t.Fatalf("the hub was told %+v", answer)
		}
	case <-time.After(until.Patience()):
		t.Fatal("the hub was not told")
	}
}

func TestTheNameOfAnAccountIsNotLogged(t *testing.T) {
	t.Parallel()
	computer := agenttest.Install(t)
	computer.TellUsage(claudeName, map[string]any{"rate_limits": "not what was expected"})
	b := newBench(t, computer, nil)
	b.accounts()
	if logged := b.log.String(); strings.Contains(logged, agenttest.AccountName) || strings.Contains(logged, agenttest.Organization) {
		t.Fatalf("the log has the account: %s", logged)
	}
}

func TestAReadAccountReplacesWhatASessionTold(t *testing.T) {
	t.Parallel()
	computer := agenttest.Install(t)
	b := newBench(t, computer, nil)
	b.executor.limits.tell(claudeName, []nodelink.AgentLimit{{Name: "7 days, Opus", Used: 100}})
	b.accounts()
	if limits := b.executor.limits.of(claudeName); slices.ContainsFunc(limits, func(limit nodelink.AgentLimit) bool { return limit.Name == "7 days, Opus" }) {
		t.Fatalf("the limit of another account is still there: %+v", limits)
	}
}
