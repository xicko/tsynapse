package notifications

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/notifications/store"
	"github.com/xicko/tsynapse/server/internal/notifications/summary"
)

const (
	summaryAction   = "notifications.sum_up"
	summaryPatience = time.Minute
	patienceForOne  = 30 * time.Second
	fewestToSumUp   = 10
	mostToSumUp     = 500
	mostSummaries   = 4
	summariesPer    = 24 * time.Hour
	mostAgentsToAsk = 3
)

var (
	errNoSummaryWanted = errors.New("nothing is to be summed up")
	errNoAgentAnswered = errors.New("no agent answered")
	agentTitles        = map[string]string{"claude": "Claude Code", "codex": "Codex"}
)

type summed struct {
	text  string
	agent string
	texts int
}

type summaries interface {
	sumUp(ctx context.Context, ids []uuid.UUID) (summed, error)
}

type noSummaries struct{}

func (noSummaries) sumUp(context.Context, []uuid.UUID) (summed, error) {
	return summed{}, errNoSummaryWanted
}

type summarizer struct {
	queries  *store.Queries
	settings core.Settings
	accounts core.AgentAccounts
	nodes    core.Nodes
	audit    core.Audit
	aliases  appAliases
	logger   *slog.Logger
	now      func() time.Time
	turn     chan struct{}
}

func newSummarizer(dependencies core.Dependencies, queries *store.Queries, aliases appAliases) *summarizer {
	return &summarizer{
		queries:  queries,
		settings: dependencies.Settings,
		accounts: dependencies.Accounts,
		nodes:    dependencies.Nodes,
		audit:    dependencies.Audit,
		aliases:  aliases,
		logger:   dependencies.Logger,
		now:      dependencies.Now,
		turn:     make(chan struct{}, 1),
	}
}

func (s *summarizer) sumUp(ctx context.Context, ids []uuid.UUID) (summed, error) {
	settings, err := s.settings.Current(ctx)
	if err != nil {
		return summed{}, err
	}
	if !settings.SumUpNotifications {
		return summed{}, errNoSummaryWanted
	}
	select {
	case s.turn <- struct{}{}:
		defer func() { <-s.turn }()
	case <-ctx.Done():
		return summed{}, ctx.Err()
	}
	since := s.now().Add(-summariesPer)
	if made, err := s.queries.CountSummaries(ctx, since); err != nil || made >= mostSummaries {
		return summed{}, errors.Join(errNoSummaryWanted, err)
	}
	request, err := s.compose(ctx, ids, settings.TimeZone)
	if err != nil {
		return summed{}, err
	}
	places, err := s.accounts.WithRoom(ctx)
	if err != nil {
		return summed{}, err
	}
	if len(places) == 0 {
		return summed{}, errNoAgentAnswered
	}
	claimed, err := s.queries.ClaimSummary(ctx, store.ClaimSummaryParams{Now: s.now(), Since: since, Most: mostSummaries})
	if err != nil {
		return summed{}, fmt.Errorf("count the summaries of today: %w", err)
	}
	if claimed == 0 {
		return summed{}, errNoSummaryWanted
	}
	for _, place := range places[:min(len(places), mostAgentsToAsk)] {
		if ctx.Err() != nil {
			break
		}
		if text := s.ask(ctx, place, request); text != "" {
			return summed{text: text, agent: agentTitles[place.Provider], texts: request.Count}, nil
		}
	}
	return summed{}, errNoAgentAnswered
}

func (s *summarizer) compose(ctx context.Context, ids []uuid.UUID, timeZone string) (summary.Request, error) {
	aliases, err := json.Marshal(s.aliases)
	if err != nil {
		return summary.Request{}, fmt.Errorf("encode the app aliases: %w", err)
	}
	rows, err := s.queries.ListTextsToSumUp(ctx, store.ListTextsToSumUpParams{Aliases: aliases, Ids: ids})
	if err != nil {
		return summary.Request{}, fmt.Errorf("read what is to be summed up: %w", err)
	}
	choices, err := choicesOf(ctx, s.queries)
	if err != nil {
		return summary.Request{}, err
	}
	texts := make([]summary.Text, 0, len(rows))
	for _, row := range rows {
		app := summary.App{Platform: row.Platform, ID: row.AppID, Name: row.AppName, Category: row.Category, Publisher: row.Publisher}
		if isSent, _ := choices.about(app, s.aliases); isSent {
			texts = append(texts, summary.Text{App: app, Title: row.Title, Conversation: row.Conversation, Body: row.Body, PostedAt: row.PostedAt})
		}
	}
	zone, err := time.LoadLocation(timeZone)
	if err != nil || timeZone == "" {
		zone = nil
	}
	request, err := summary.Compose(texts, zone)
	if err == nil && request.Count < fewestToSumUp {
		err = errNoSummaryWanted
	}
	return request, err
}

func (s *summarizer) ask(ctx context.Context, place core.AgentPlace, request summary.Request) string {
	ctx, cancel := context.WithTimeout(ctx, patienceForOne)
	defer cancel()
	var answer nodelink.AgentAsideAnswer
	question := nodelink.AgentAside{Provider: place.Provider, Instructions: summary.Instructions, Text: request.Text}
	err := s.nodes.Call(ctx, place.NodeID, nodelink.MethodAgentAside, question, &answer)
	text := summary.Clean(answer.Text)
	outcome := core.Succeeded
	if err != nil || text == "" {
		outcome = core.Failed
		s.logger.Warn("an agent did not sum up the notifications", "node", place.NodeID, "provider", place.Provider, "error", err)
	}
	target := fmt.Sprintf("%d texts to %s on %s", request.Count, place.Provider, place.NodeID)
	if err := s.audit.Record(ctx, summaryAction, target, outcome); err != nil {
		s.logger.Error("record a summary of notifications", "error", err)
	}
	return text
}
