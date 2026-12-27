package agent

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	accountLifetime   = time.Minute
	noAccountLifetime = 20 * time.Second
	accountPatience   = 15 * time.Second
	accountsPause     = 20 * time.Second

	noAnswer = "it did not answer when it was asked for its limits"
	noLimits = "it did not tell any limit of this account"
	tooOld   = "this version does not tell its limits. Update it on that computer"
)

type accountFound struct {
	nodelink.AgentAccount
	beside []nodelink.AgentLimit
}

type accountReading struct {
	account nodelink.AgentAccount
	at      time.Time
}

type accountBoard struct {
	answers *answers[accountReading]
	pause   time.Duration
}

func newAccountBoard() *accountBoard {
	board := &accountBoard{pause: accountsPause}
	board.answers = newAnswers(func(reading accountReading, _ error) time.Duration {
		lifetime := accountLifetime
		if reading.account.State != nodelink.AgentAccountRead {
			lifetime = noAccountLifetime
		}
		if ageOf(reading.at) >= lifetime {
			return 0
		}
		return lifetime
	})
	return board
}

func ageOf(at time.Time) time.Duration {
	return clock.Since(at)
}

func (e *Executor) listAccounts(ctx context.Context, _ json.RawMessage, _ *nodelink.Stream) (any, error) {
	return e.readAccounts(ctx), nil
}

func (e *Executor) readAccounts(ctx context.Context) nodelink.AgentAccounts {
	ctx, cancel := within(ctx, accountPatience)
	defer cancel()
	found := make([]*nodelink.AgentAccount, len(e.providers))
	var group sync.WaitGroup
	for index, provider := range e.providers {
		group.Go(func() {
			program, err := e.locate(ctx, provider.name())
			if errors.Is(err, errNotInstalled) {
				return
			}
			if err != nil {
				found[index] = &nodelink.AgentAccount{Provider: provider.name(), State: nodelink.AgentAccountUnreadable, Problem: err.Error()}
				return
			}
			account := e.accountOf(ctx, provider, program)
			found[index] = &account
		})
	}
	group.Wait()
	answer := nodelink.AgentAccounts{Accounts: []nodelink.AgentAccount{}}
	for _, account := range found {
		if account != nil {
			answer.Accounts = append(answer.Accounts, *account)
		}
	}
	return answer
}

func (e *Executor) accountOf(ctx context.Context, provider provider, program string) nodelink.AgentAccount {
	reading, err := e.accounts.answers.get(ctx, provider.name()+" "+program, func(ctx context.Context) (accountReading, error) {
		return e.readAccount(ctx, provider, program), nil
	})
	if err != nil {
		return nodelink.AgentAccount{Provider: provider.name(), State: nodelink.AgentAccountUnreadable, Problem: noAnswer}
	}
	account := reading.account
	account.AgeMillis = ageOf(reading.at).Milliseconds()
	return account
}

func (e *Executor) readAccount(ctx context.Context, provider provider, program string) accountReading {
	found, err := provider.account(ctx, program)
	account := found.AgentAccount
	if err != nil {
		e.logger.Warn("an agent does not tell its limits", "provider", provider.name(), "error", withoutPath(err))
		account = nodelink.AgentAccount{State: nodelink.AgentAccountUnreadable, Problem: noAnswer}
		if errors.Is(err, errTooOld) {
			account.Problem = tooOld
		}
	}
	account.Provider = provider.name()
	account.Name = shorten.Bytes(visible(account.Name), nameLimit)
	account.Organization = shorten.Bytes(visible(account.Organization), nameLimit)
	account.Plan = shorten.Bytes(visible(account.Plan), nameLimit)
	for index, limit := range account.Limits {
		account.Limits[index] = tidyLimit(limit)
	}
	if account.State != nodelink.AgentAccountUnreadable {
		e.limits.replace(provider.name(), account.Limits)
	}
	for _, limit := range found.beside {
		account.Limits = append(account.Limits, tidyLimit(limit))
	}
	account.Limits = slices.Clone(account.Limits[:min(len(account.Limits), mostLimits)])
	return accountReading{account: account, at: clock.Now()}
}

func (e *Executor) tellAccounts(ctx context.Context, hub node.Caller) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-e.limits.news:
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(e.accounts.pause):
		}
		e.accounts.answers.forget()
		err := hub.Call(ctx, nodelink.MethodAgentAccountsTold, e.readAccounts(ctx), nil)
		if nodelink.HasCode(err, nodelink.CodeUnknownMethod) {
			return
		}
		if err != nil && ctx.Err() == nil {
			e.logger.Debug("the hub did not take the limits", "error", err)
		}
	}
}
