package agent

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/skills"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	giveSkills = "skills/extraRoots/set"

	skillsPatience  = 3 * time.Second
	abilityPatience = 6 * time.Second
	abilityLifetime = time.Hour
)

var errBadSkillChoice = nodelink.Errorf(nodelink.CodeInvalid, "the choice of skills is not valid")

type givenSkills struct {
	folders  []string
	giveBack func()
	refused  func()
}

func noSkills() givenSkills {
	return givenSkills{giveBack: func() {}, refused: func() {}}
}

func newSkillSearch() *answers[skills.Found] {
	return newAnswers(func(skills.Found, error) time.Duration { return 0 })
}

func newSkillAbility() *answers[bool] {
	return newAnswers(func(_ bool, failure error) time.Duration {
		if failure != nil {
			return versionLifetime
		}
		return abilityLifetime
	})
}

func (e *Executor) chooseSkills(ctx context.Context, off []string) ([]skills.Choice, bool, error) {
	ctx, cancel := within(ctx, skillsPatience)
	defer cancel()
	found, err := e.skillSearch.get(ctx, "", func(ctx context.Context) (skills.Found, error) {
		places, err := e.skillPlaces()
		if err != nil {
			return skills.Found{}, err
		}
		return skills.Find(ctx, places)
	})
	if err != nil {
		return nil, false, err
	}
	return found.Choose(off), found.Complete, nil
}

func (e *Executor) giveSkills(ctx context.Context, provider provider, off []string) givenSkills {
	if !provider.takesSkills() {
		return noSkills()
	}
	choices, _, err := e.chooseSkills(ctx, off)
	if err != nil {
		e.logger.Warn("an agent goes on without the skills of the owner, because they cannot be read", "provider", provider.name(), "error", withoutPath(err))
		return noSkills()
	}
	loan, err := e.skillShelf.Lend(choices)
	if err != nil {
		e.logger.Warn("the skills of the owner cannot be linked, so each folder is named to the agent", "provider", provider.name(), "error", withoutPath(err))
		loan = skills.Loan{Folders: skills.Folders(choices), Return: func() error { return nil }}
	}
	return givenSkills{
		folders: loan.Folders,
		giveBack: func() {
			if err := loan.Return(); err != nil {
				e.logger.Warn("the folder with the links to skills stays until the next start", "error", withoutPath(err))
			}
		},
		refused: func() {
			e.logger.Warn("an agent goes on without the skills of the owner, because it does not take them", "provider", provider.name())
		},
	}
}

func (e *Executor) skills(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var request nodelink.AgentSkillsWanted
	if err := json.Unmarshal(body, &request); err != nil || len(request.Off) > nodelink.MostSkillsTurnedOff {
		return nil, errBadSkillChoice
	}
	index := slices.IndexFunc(e.providers, provider.takesSkills)
	if index < 0 {
		return nothingToChoose(nodelink.SkillsWithoutCodex), nil
	}
	program, err := e.locate(ctx, e.providers[index].name())
	if errors.Is(err, errNotInstalled) {
		return nothingToChoose(nodelink.SkillsWithoutCodex), nil
	}
	if err != nil {
		return nil, nodelink.Errorf(nodelink.CodeUnavailable, "%s", err)
	}
	choices, isComplete, err := e.chooseSkills(ctx, request.Off)
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return nil, nodelink.Errorf(nodelink.CodeUnavailable, "the folder with the skills answers too slowly")
	case err != nil:
		e.logger.Warn("the skills of the owner cannot be read", "error", withoutPath(err))
		return nothingToChoose(nodelink.SkillsCannotBeRead), nil
	case len(choices) > 0 && !e.canTakeSkills(ctx, program):
		return nothingToChoose(nodelink.SkillsNeedNewerCodex), nil
	}
	answer := nodelink.AgentSkills{Skills: make([]nodelink.AgentSkill, 0, len(choices)), Complete: isComplete}
	for _, choice := range choices {
		answer.Skills = append(answer.Skills, toSkill(choice))
	}
	return answer, nil
}

func nothingToChoose(obstacle string) nodelink.AgentSkills {
	return nodelink.AgentSkills{Obstacle: obstacle, Skills: []nodelink.AgentSkill{}, Complete: true}
}

func toSkill(choice skills.Choice) nodelink.AgentSkill {
	return nodelink.AgentSkill{
		ID:        strings.ToValidUTF8(choice.ID, "�"),
		Name:      shorten.To(visible(choice.Name), nodelink.LongestSkillShownName),
		About:     shorten.To(visible(choice.About), nodelink.LongestSkillAbout),
		Bytes:     choice.Bytes,
		IsPartial: choice.IsPartial,
		Scripts:   choice.Scripts,
		Hooks:     choice.Hooks,
		On:        choice.On,
		LeftOut:   string(choice.Reason),
		Tokens:    choice.Tokens,
	}
}

func (e *Executor) canTakeSkills(ctx context.Context, program string) bool {
	version, err := e.versions.of(ctx, program)
	if err != nil {
		return true
	}
	ctx, cancel := within(ctx, abilityPatience)
	defer cancel()
	isAble, err := e.skillAbility.get(ctx, program+" "+version, func(ctx context.Context) (bool, error) {
		return codexTakesSkills(ctx, program)
	})
	return err != nil || isAble
}
