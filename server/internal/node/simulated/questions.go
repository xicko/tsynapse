package simulated

import (
	"cmp"
	"context"
	"regexp"
	"strings"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	questionLines = 200

	simulator       = "apksim"
	pick            = "pick"
	pickCancel      = "cancel"
	isPicked        = "picked"
	isCancelled     = "cancelled"
	permission      = "permission"
	permissionAllow = "allow"
	permissionDeny  = "deny"
	isPermitted     = "ok"

	unnamedPermission = "unnamed"
)

type question struct {
	asked    *regexp.Regexp
	answered *regexp.Regexp
	isClosed error
}

var (
	aboutFile = question{
		asked:    regexp.MustCompile(`(?m)^\[apksim\] file picker waiting`),
		answered: regexp.MustCompile(`(?m)^\[apksim\] control [0-9:]+ pick `),
		isClosed: nodelink.Errorf(nodelink.CodeInvalid, "no app on the simulated phone waits for a file. Tap what opens the picker first"),
	}
	aboutPermission = question{
		asked:    regexp.MustCompile(`(?m)^\[apksim\] permission request waiting(?:: ([A-Za-z0-9_., ]{1,200}) \()?`),
		answered: regexp.MustCompile(`(?m)^\[apksim\] control [0-9:]+ permission `),
		isClosed: nodelink.Errorf(nodelink.CodeInvalid, "no app on the simulated phone asks for a permission now"),
	}
)

func (q question) openIn(log string) (asked []string) {
	places := q.asked.FindAllStringIndex(log, -1)
	if len(places) == 0 {
		return nil
	}
	last := log[places[len(places)-1][0]:]
	if q.answered.MatchString(last) {
		return nil
	}
	return q.asked.FindStringSubmatch(last)
}

func (p *Phones) questionsOf(ctx context.Context, held *phone) (wantsFile bool, wantedPermission string) {
	log, err := p.docker.log(ctx, held.name, questionLines)
	if err != nil {
		return false, ""
	}
	if asked := aboutPermission.openIn(log); asked != nil {
		wantedPermission = cmp.Or(asked[1], unnamedPermission)
	}
	return aboutFile.openIn(log) != nil, wantedPermission
}

func (p *Phones) whileAsked(ctx context.Context, phoneID string, about question, do func(held *phone) error) error {
	return p.with(ctx, phoneID, func(held *phone) error {
		log, err := p.docker.log(ctx, held.name, questionLines)
		if err != nil {
			return err
		}
		if about.openIn(log) == nil {
			return about.isClosed
		}
		return do(held)
	})
}

func (p *Phones) answer(ctx context.Context, held *phone, accepted string, words ...string) (done nodelink.AgentSimulatedDone, err error) {
	result, err := held.drive.Do(ctx, held.serial, nodelink.LongestSimulatedStep, "shell", quoted(append([]string{simulator}, words...)...))
	if err != nil {
		return done, err
	}
	done.IsRefused = result.ExitCode != 0 || result.TimedOut || !strings.HasPrefix(result.Output, accepted)
	return done, nil
}

func (p *Phones) Permit(ctx context.Context, phoneID string, allows bool) (done nodelink.AgentSimulatedDone, err error) {
	word := permissionDeny
	if allows {
		word = permissionAllow
	}
	err = p.whileAsked(ctx, phoneID, aboutPermission, func(held *phone) (err error) {
		done, err = p.answer(ctx, held, isPermitted, permission, word)
		return err
	})
	return done, err
}
