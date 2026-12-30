package agent

import (
	"context"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	modelsPatience = 3 * time.Second
	modelsLifetime = time.Hour
	modelLimit     = 50
	effortLimit    = 10

	claudeWithFable = "2.1.170"
)

type offered struct {
	models  []nodelink.AgentModel
	efforts []string
	auto    bool
	forks   forkAbility
	rewinds bool

	suggests bool
}

func (o offered) offers() []string {
	offers := slices.Clone(abilities)
	if o.auto {
		offers = append(offers, nodelink.AgentOffersAuto)
	}
	if o.rewinds {
		offers = append(offers, nodelink.AgentOffersRewind)
	}
	return append(offers, o.forks.offers()...)
}

func newModels() *answers[offered] {
	return newAnswers(func(_ offered, failure error) time.Duration {
		if failure != nil {
			return versionLifetime
		}
		return modelsLifetime
	})
}

func (e *Executor) modelsOf(ctx context.Context, provider provider, program, version string) (offered, error) {
	ctx, cancel := within(ctx, modelsPatience)
	defer cancel()
	return e.modelsWhenTold(ctx, provider, program, version)
}

func (e *Executor) modelsWhenTold(ctx context.Context, provider provider, program, version string) (offered, error) {
	return e.models.get(ctx, provider.name()+" "+version+" "+program, func(ctx context.Context) (offered, error) {
		return provider.models(ctx, program, version)
	})
}

func (claude) models(ctx context.Context, program, version string) (offered, error) {
	known := []nodelink.AgentModel{{ID: "opus", Name: "Opus", Cost: 3}, {ID: "sonnet", Name: "Sonnet", Cost: 2}, {ID: "haiku", Name: "Haiku", Cost: 1}}
	if compareVersions(version, claudeWithFable) >= 0 {
		known = append([]nodelink.AgentModel{{ID: "fable", Name: "Fable", Cost: 4}}, known...)
	}
	help, err := outputOf(ctx, program, "--help")
	if err != nil {
		return offered{models: known}, err
	}
	efforts := effortsIn(string(help))
	for index := range known {
		known[index].Efforts = efforts
	}
	return offered{
		models: known, efforts: efforts, auto: hasClaudeAuto(string(help)), forks: claudeForksWith(string(help), version),
		suggests: hasOption(string(help), claudeSuggests), rewinds: claude{}.rewindsWith(version),
	}, nil
}

func effortsIn(help string) []string {
	_, described, isKnown := strings.Cut(help, "--effort <level>")
	_, listed, isListed := strings.Cut(described, "(")
	listed, _, isClosed := strings.Cut(listed, ")")
	if !isKnown || !isListed || !isClosed {
		return nil
	}
	return validEfforts(strings.Split(listed, ","))
}

func validEfforts(names []string) []string {
	var efforts []string
	for _, name := range names {
		if name = strings.TrimSpace(name); effortPattern.MatchString(name) && len(efforts) < effortLimit {
			efforts = append(efforts, name)
		}
	}
	return efforts
}

type codexModel struct {
	Model     string `json:"model"`
	Name      string `json:"displayName"`
	Hidden    bool   `json:"hidden"`
	IsDefault bool   `json:"isDefault"`
	Efforts   []struct {
		Name string `json:"reasoningEffort"`
	} `json:"supportedReasoningEfforts"`
}

func (m codexModel) efforts() []string {
	names := make([]string, 0, len(m.Efforts))
	for _, effort := range m.Efforts {
		names = append(names, effort.Name)
	}
	return validEfforts(names)
}

func (codex) models(ctx context.Context, program, version string) (offered, error) {
	var answer struct {
		Data []codexModel `json:"data"`
	}
	known := offered{auto: true, forks: codexForksWith(version), rewinds: codex{}.rewindsWith(version)}
	if err := askCodex(ctx, program, os.TempDir(), "model/list", map[string]any{"limit": modelLimit}, &answer); err != nil {
		return known, err
	}
	for _, model := range answer.Data {
		if model.Hidden || !modelPattern.MatchString(model.Model) || len(known.models) >= modelLimit {
			continue
		}
		efforts := model.efforts()
		known.models = append(known.models, nodelink.AgentModel{ID: model.Model, Name: shorten.Bytes(visible(model.Name), nameLimit), Efforts: efforts})
		if model.IsDefault {
			known.efforts = efforts
		}
	}
	return known, nil
}
