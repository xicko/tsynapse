package httpx

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	silentPhone  = "the device did not answer"
	silentInText = "төхөөрөмж хариулсангүй"
)

type toldPart struct {
	Name    string     `json:"name"`
	Problem string     `json:"problem" translate:"yes"`
	Parts   []toldPart `json:"parts,omitempty"`
}

type toldChoice struct {
	Kind string `json:"kind"`
	Text string `json:"text"`
}

func (c toldChoice) ToldIn(reader wording.Language) any {
	if c.Kind == "ours" {
		c.Text = wording.Known(c.Text).In(reader)
	}
	return c
}

type toldBody struct {
	toldBase
	Name    string       `json:"name"`
	Refusal *string      `json:"refusal" translate:"yes"`
	Missing *string      `json:"missing" translate:"yes"`
	Last    *toldPart    `json:"last"`
	None    *toldPart    `json:"none"`
	Items   []toldPart   `json:"items"`
	Empty   []toldPart   `json:"empty"`
	Choices []toldChoice `json:"choices"`
	hidden  string
}

type toldBase struct {
	Reason string `json:"reason" translate:"yes"`
}

type telling struct {
	probe

	body *toldBody
}

func (t telling) Register(api huma.API, _ chi.Router) {
	huma.Register(api, core.Operation("tell", http.MethodGet, "/tell", "test", "Tell", http.StatusOK),
		func(context.Context, *core.Empty) (*core.Output[*toldBody], error) {
			return &core.Output[*toldBody]{Body: t.body}, nil
		})
}

func bodyWith(words string) *toldBody {
	return &toldBody{
		toldBase: toldBase{Reason: words},
		Name:     silentPhone,
		Refusal:  &words,
		Last:     &toldPart{Name: silentPhone, Problem: words, Parts: []toldPart{{Name: silentPhone, Problem: words}}},
		Items:    []toldPart{{Name: silentPhone, Problem: words}, {Problem: "something that nobody translated"}},
		Empty:    []toldPart{},
		Choices:  []toldChoice{{Kind: "ours", Text: words}, {Kind: "theirs", Text: silentPhone}},
		hidden:   silentPhone,
	}
}

func TestAnAnswerIsToldInTheLanguageOfTheReader(t *testing.T) {
	t.Parallel()
	body := bodyWith(silentPhone)
	handler, _ := NewRouter(Options{
		Version:      "test",
		Logger:       slog.New(slog.DiscardHandler),
		Resolver:     identity.Fixed{Caller: identity.Caller{Login: "me@example.com"}},
		Policy:       identity.Policy{Logins: []string{"me@example.com"}},
		AllowedHosts: []string{"hub"},
		Modules:      []core.Module{telling{body: body}},
	})
	for wanted, words := range map[string]string{"": silentPhone, "en": silentPhone, "mn": silentInText} {
		request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/v1/tell", nil)
		request.Host = "hub"
		request.Header.Set("Accept-Language", wanted)
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, request)
		if got, want := recorder.Body.String(), encoded(t, bodyWith(words)); recorder.Code != http.StatusOK || got != want {
			t.Errorf("%q reads %d %s, want %s", wanted, recorder.Code, got, want)
		}
	}
	if got, want := encoded(t, body), encoded(t, bodyWith(silentPhone)); got != want {
		t.Errorf("what the hub holds became %s", got)
	}
}

func encoded(t *testing.T, value any) string {
	t.Helper()
	text, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return string(text) + "\n"
}
