package agents

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"golang.org/x/text/unicode/norm"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	searchedWordsMax = 10
	excerptBefore    = 40
	excerptAfter     = 140
)

var literalPattern = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

type SearchInput struct {
	core.PageInput
	Search    string    `query:"search" maxLength:"200" doc:"Words that the title, the folder, the branch, the computer or one message of a session holds, all of them, in any case. May be missing when something else is chosen"`
	ProjectID string    `query:"projectId" format:"uuid" doc:"Only sessions of this project"`
	Provider  string    `query:"provider" maxLength:"64" doc:"Only sessions of this agent"`
	NodeID    string    `query:"nodeId" maxLength:"64" doc:"Only sessions on this computer"`
	Since     time.Time `query:"since" doc:"Only sessions that went on after this, and only what was said after it"`
	Until     time.Time `query:"until" doc:"Only sessions that began before this, and only what was said before it"`
}

func (i *SearchInput) choosesNothing() bool {
	return i.ProjectID == "" && i.Provider == "" && i.NodeID == "" && i.Since.IsZero() && i.Until.IsZero()
}

type AgentSearchHit struct {
	Session AgentSession  `json:"session"`
	Excerpt *AgentExcerpt `json:"excerpt,omitempty" doc:"Missing when the title, the folder, the branch and the computer already hold all the words"`
}

type AgentExcerpt struct {
	Sequence int64  `json:"sequence" minimum:"0" doc:"The last event that holds the words, or 0 for the first prompt of the session"`
	Kind     string `json:"kind" enum:"prompt,message"`
	Before   string `json:"before"`
	Match    string `json:"match"`
	After    string `json:"after"`
}

func (s *Service) registerSearch(api huma.API) {
	huma.Register(api, core.Operation("search-agent-sessions", http.MethodGet, "/agent-search", tag, "Find agent sessions by their title, folder, branch and computer, and by what was said in them, the last changed first", http.StatusOK), s.search)
}

func (s *Service) search(ctx context.Context, input *SearchInput) (*PrivateOutput[core.Page[AgentSearchHit]], error) {
	before, err := core.DecodeCursor(input.Cursor)
	if err != nil {
		return nil, err
	}
	words := searchedWords(input.Search)
	if len(words) == 0 && input.choosesNothing() {
		return nil, blank("query.search")
	}
	query := store.FindAgentSessionsParams{
		Before: before, RowLimit: int64(input.Limit) + 1, Patterns: []string{},
		Provider: input.Provider, NodeID: input.NodeID, Since: momentOf(input.Since), Until: momentOf(input.Until),
	}
	if input.ProjectID != "" {
		projectID, err := projectIDFrom(input.ProjectID)
		if err != nil {
			return nil, err
		}
		query.ProjectID = &projectID
	}
	for _, word := range words {
		query.Patterns = append(query.Patterns, "%"+literalPattern.Replace(word)+"%")
	}
	devices, err := s.devices.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("read the names of the computers: %w", err)
	}
	for _, device := range devices {
		query.NodeIds = append(query.NodeIds, device.ID)
		query.Computers = append(query.Computers, device.DisplayName())
	}
	rows, err := s.queries.FindAgentSessions(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("search agent sessions: %w", err)
	}
	found := make([]store.AgentSession, 0, len(rows))
	for _, row := range rows {
		found = append(found, row.AgentSession)
	}
	known, err := s.describeSessions(ctx, found...)
	if err != nil {
		return nil, err
	}
	page := core.NewPage(rows, input.Limit, func(row store.FindAgentSessionsRow) AgentSearchHit {
		return AgentSearchHit{Session: known.listed(row.AgentSession), Excerpt: toExcerpt(row, words)}
	}, func(row store.FindAgentSessionsRow) uuid.UUID { return row.AgentSession.ID })
	return &PrivateOutput[core.Page[AgentSearchHit]]{CacheControl: privateAnswer, Body: page}, nil
}

func momentOf(at time.Time) *time.Time {
	if at.IsZero() {
		return nil
	}
	return &at
}

func searchedWords(text string) []string {
	words := strings.Fields(norm.NFC.String(storable(text)))
	return words[:min(len(words), searchedWordsMax)]
}

func toExcerpt(row store.FindAgentSessionsRow, words []string) *AgentExcerpt {
	if row.HitKind == "" {
		return nil
	}
	excerpt := excerptOf(row.HitBody, words)
	excerpt.Sequence, excerpt.Kind = row.HitSequence, row.HitKind
	return &excerpt
}

func excerptOf(text string, words []string) AgentExcerpt {
	characters := []rune(strings.Join(strings.Fields(text), " "))
	start, end := firstMatch(characters, words)
	return AgentExcerpt{
		Before: endOf(characters[:start], excerptBefore),
		Match:  string(characters[start:end]),
		After:  shorten.To(string(characters[end:]), excerptAfter),
	}
}

func firstMatch(characters []rune, words []string) (start, end int) {
	folded := lowered(characters)
	for _, wanted := range append([]string{strings.Join(words, " ")}, words...) {
		sought := lowered([]rune(wanted))
		for at := range len(folded) - len(sought) + 1 {
			if slices.Equal(folded[at:at+len(sought)], sought) {
				return at, at + len(sought)
			}
		}
	}
	return 0, 0
}

func lowered(characters []rune) []rune {
	folded := make([]rune, len(characters))
	for index, character := range characters {
		folded[index] = unicode.ToLower(character)
	}
	return folded
}

func endOf(characters []rune, limit int) string {
	if len(characters) <= limit {
		return string(characters)
	}
	end := characters[len(characters)-limit:]
	if space := slices.Index(end, ' '); space >= 0 && space < len(end)-1 {
		end = end[space+1:]
	}
	return "…" + string(end)
}
