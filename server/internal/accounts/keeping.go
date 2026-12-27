package accounts

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/accounts/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	nameLimit     = 200
	mostAccounts  = 10
	mostLimits    = 20
	longestWindow = 366 * 24 * 60
	idLength      = 32
)

var providerPattern = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,39}$`)

var states = []string{
	nodelink.AgentAccountRead, nodelink.AgentAccountLoggedOut, nodelink.AgentAccountHasNoLimit, nodelink.AgentAccountUnreadable,
}

func (s *Service) take(ctx context.Context, nodeID string, told nodelink.AgentAccounts) error {
	s.storing.Lock()
	defer s.storing.Unlock()
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), storeTimeout)
	defer cancel()
	now := s.now()
	providers := []string{}
	err := pgx.BeginFunc(ctx, s.database, func(transaction pgx.Tx) error {
		queries := s.queries.WithTx(transaction)
		for _, account := range told.Accounts[:min(len(told.Accounts), mostAccounts)] {
			if !providerPattern.MatchString(account.Provider) || !slices.Contains(states, account.State) || slices.Contains(providers, account.Provider) {
				continue
			}
			providers = append(providers, account.Provider)
			if err := keep(ctx, queries, nodeID, account, now); err != nil {
				return err
			}
		}
		if err := queries.ForgetPlaces(ctx, store.ForgetPlacesParams{NodeID: nodeID, Providers: providers, CheckedBefore: now.Add(-placeMemory)}); err != nil {
			return fmt.Errorf("forget where accounts were used: %w", err)
		}
		if err := queries.ForgetOldLimitUse(ctx, now.Add(-keepsUseFor)); err != nil {
			return fmt.Errorf("forget what was used of limits long ago: %w", err)
		}
		if err := queries.ForgetUnusedAccounts(ctx); err != nil {
			return fmt.Errorf("forget accounts that no computer uses: %w", err)
		}
		return nil
	})
	if err != nil {
		return err
	}
	s.events.Publish(events.AgentAccountsUpdated, nil)
	return nil
}

func keep(ctx context.Context, queries *store.Queries, nodeID string, told nodelink.AgentAccount, now time.Time) error {
	age := time.Duration(min(max(told.AgeMillis, 0), placeMemory.Milliseconds())) * time.Millisecond
	place := store.SavePlaceParams{
		NodeID: nodeID, Provider: told.Provider, State: told.State, Problem: oneLine(told.Problem),
		KeepsAccount: told.State == nodelink.AgentAccountUnreadable, CheckedAt: now.Add(-age),
	}
	if told.State == nodelink.AgentAccountRead {
		account, err := accountFrom(nodeID, told, place.CheckedAt)
		if err != nil {
			return err
		}
		if err := addUse(ctx, queries, account); err != nil {
			return err
		}
		if err := queries.SaveAccount(ctx, account); err != nil {
			return fmt.Errorf("save an account: %w", err)
		}
		place.AccountID = &account.ID
	}
	if err := queries.SavePlace(ctx, place); err != nil {
		return fmt.Errorf("save where an account is used: %w", err)
	}
	return nil
}

func accountFrom(nodeID string, told nodelink.AgentAccount, measuredAt time.Time) (store.SaveAccountParams, error) {
	name, organization := oneLine(told.Name), oneLine(told.Organization)
	account := store.SaveAccountParams{
		ID: identityOf(nodeID, told.Provider, name, organization), Provider: told.Provider,
		Name: name, Organization: organization, Plan: oneLine(told.Plan), MeasuredAt: measuredAt,
	}
	limits := []AgentAccountLimit{}
	for _, limit := range told.Limits[:min(len(told.Limits), mostLimits)] {
		if known := oneLine(limit.Name); known != "" {
			limits = append(limits, AgentAccountLimit{Name: known, Used: min(max(limit.Used, 0), 100), ResetsAt: inUTC(limit.ResetsAt), WindowMinutes: min(max(limit.WindowMinutes, 0), longestWindow)})
		}
	}
	var err error
	if account.Limits, err = json.Marshal(limits); err != nil {
		return account, fmt.Errorf("write the limits of an account: %w", err)
	}
	if told.Credits != nil {
		credits := AgentAccountCredits(*told.Credits)
		credits.Unit, credits.ResetsAt = oneLine(credits.Unit), inUTC(credits.ResetsAt)
		if account.Credits, err = json.Marshal(credits); err != nil {
			return account, fmt.Errorf("write the credits of an account: %w", err)
		}
	}
	return account, nil
}

func identityOf(nodeID, provider, name, organization string) string {
	parts := []string{provider, strings.ToLower(name), strings.ToLower(organization)}
	if name == "" {
		parts = append(parts, nodeID)
	}
	sum := sha256.Sum256([]byte(strings.Join(parts, "\x00")))
	return hex.EncodeToString(sum[:])[:idLength]
}

func inUTC(moment *time.Time) *time.Time {
	if moment == nil {
		return nil
	}
	universal := moment.UTC()
	return &universal
}

func oneLine(text string) string {
	text = strings.Map(func(character rune) rune {
		if unicode.IsSpace(character) {
			return ' '
		}
		if !unicode.IsPrint(character) {
			return -1
		}
		return character
	}, strings.ToValidUTF8(text, ""))
	return shorten.First(strings.TrimSpace(text), nameLimit)
}

func (s *Service) answer(ctx context.Context, problems []AgentAccountProblem) (*core.Output[AgentAccountList], error) {
	places, err := s.queries.ListPlaces(ctx)
	if err != nil {
		return nil, fmt.Errorf("list where accounts are used: %w", err)
	}
	accounts, err := s.queries.ListAccounts(ctx)
	if err != nil {
		return nil, fmt.Errorf("list accounts: %w", err)
	}
	list := AgentAccountList{Items: make([]AgentAccount, 0, len(accounts)), Without: []AgentAccountPlace{}, Problems: append([]AgentAccountProblem{}, problems...)}
	usedBy := map[string][]AgentAccountPlace{}
	for _, row := range places {
		place := AgentAccountPlace{NodeID: row.NodeID, Provider: row.Provider, State: row.State, Problem: row.Problem, CheckedAt: row.CheckedAt.UTC()}
		if row.AccountID == nil {
			list.Without = append(list.Without, place)
			continue
		}
		usedBy[*row.AccountID] = append(usedBy[*row.AccountID], place)
	}
	for _, row := range accounts {
		if len(usedBy[row.ID]) == 0 {
			continue
		}
		account, err := toAccount(row)
		if err != nil {
			return nil, err
		}
		account.Places = usedBy[row.ID]
		list.Items = append(list.Items, account)
	}
	return &core.Output[AgentAccountList]{Body: list}, nil
}

func toAccount(row store.AgentAccount) (AgentAccount, error) {
	account := AgentAccount{
		ID: row.ID, Provider: row.Provider, Name: row.Name, Organization: row.Organization, Plan: row.Plan, MeasuredAt: row.MeasuredAt.UTC(),
	}
	if err := json.Unmarshal(row.Limits, &account.Limits); err != nil {
		return account, fmt.Errorf("read the limits of an account: %w", err)
	}
	if row.Credits != nil {
		if err := json.Unmarshal(row.Credits, &account.Credits); err != nil {
			return account, fmt.Errorf("read the credits of an account: %w", err)
		}
	}
	return account, nil
}
