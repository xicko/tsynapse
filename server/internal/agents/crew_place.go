package agents

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const choosingPatience = 5 * time.Second

type crewPlaces struct {
	mutex    sync.Mutex
	taken    map[string]int
	patience time.Duration
}

type workerPlace struct {
	computer crewComputer
	policy   string
	branch   string
	why      string
	release  func()
}

func (p *crewPlaces) take(nodeID string) (release func()) {
	p.taken[nodeID]++
	return func() {
		p.mutex.Lock()
		defer p.mutex.Unlock()
		p.taken[nodeID]--
	}
}

func (s *Service) placeFor(ctx context.Context, asking seat, wanted nodelink.CrewStart, provider string) (workerPlace, error) {
	name := strings.TrimSpace(wanted.Computer)
	if name == "" {
		return s.roomiestPlace(ctx, asking, wanted, provider)
	}
	computer, err := s.computerNamed(ctx, asking, name)
	if err != nil {
		return workerPlace{}, err
	}
	if err := s.offersAgent(computer, provider); err != nil {
		return workerPlace{}, err
	}
	place, err := s.prepare(ctx, asking, wanted, provider, computer)
	if err != nil {
		return workerPlace{}, err
	}
	if slices.Contains(s.pausedNodes(ctx), computer.nodeID) {
		place.why = " The owner paused all agents on " + computer.name + ", so it does nothing until the owner lets them continue."
	}
	s.crew.places.mutex.Lock()
	defer s.crew.places.mutex.Unlock()
	place.release = s.crew.places.take(computer.nodeID)
	return place, nil
}

func (s *Service) prepare(ctx context.Context, asking seat, wanted nodelink.CrewStart, provider string, computer crewComputer) (workerPlace, error) {
	policy := s.policyOfWorker(ctx, asking.session, provider, computer.nodeID, wanted.Permissions)
	branch, err := s.branchFor(ctx, computer, policy, strings.TrimSpace(wanted.Branch))
	return workerPlace{computer: computer, policy: policy, branch: branch}, err
}

func (s *Service) roomiestPlace(ctx context.Context, asking seat, wanted nodelink.CrewStart, provider string) (workerPlace, error) {
	able, refusals, err := s.ableComputers(ctx, asking, provider)
	if err != nil {
		return workerPlace{}, err
	}
	for len(able) > 0 {
		chosen, release, err := s.takeRoomiest(ctx, able)
		if err != nil {
			return workerPlace{}, err
		}
		place, err := s.prepareInTime(ctx, asking, wanted, provider, chosen, len(able) > 1)
		if err == nil {
			place.why, place.release = whyTaken(chosen, len(able)), release
			return place, nil
		}
		release()
		if ctx.Err() != nil {
			return workerPlace{}, err
		}
		reason, isKnown := whyCrewFailed(err)
		if !isKnown {
			reason = chosen.name + " did not say which branches it has."
		}
		refusals = append(refusals, reason)
		able = slices.DeleteFunc(able, func(computer crewComputer) bool { return computer.nodeID == chosen.nodeID })
	}
	return workerPlace{}, crewRefusalError("No computer can take this worker now. " + strings.Join(refusals, " "))
}

func (s *Service) prepareInTime(ctx context.Context, asking seat, wanted nodelink.CrewStart, provider string, computer crewComputer, hasOthers bool) (workerPlace, error) {
	if hasOthers {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, s.crew.places.patience)
		defer cancel()
	}
	return s.prepare(ctx, asking, wanted, provider, computer)
}

func (s *Service) ableComputers(ctx context.Context, asking seat, provider string) (able []crewComputer, refusals []string, err error) {
	computers, err := s.crewComputers(ctx, asking)
	if err != nil {
		return nil, nil, err
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	type look struct {
		computer crewComputer
		err      error
	}
	looks := make(chan look, len(computers))
	paused, asked := s.pausedNodes(ctx), map[string]string{}
	for _, computer := range computers {
		if !computer.isLinked {
			refusals = append(refusals, computer.name+" is not connected now.")
			continue
		}
		asked[computer.nodeID] = computer.name
		computer.isPaused = slices.Contains(paused, computer.nodeID)
		go func() {
			err := s.study(ctx, asking, &computer)
			looks <- look{computer, err}
		}()
	}
	patience := time.NewTimer(s.crew.places.patience)
	defer patience.Stop()
	isLate := false
	for len(asked) > 0 && (!isLate || len(able) == 0) {
		select {
		case <-patience.C:
			isLate = true
		case seen := <-looks:
			if seen.err != nil {
				return nil, nil, seen.err
			}
			delete(asked, seen.computer.nodeID)
			if err := s.whyUnfit(seen.computer, provider); err != nil {
				refusals = append(refusals, err.Error())
				continue
			}
			able = append(able, seen.computer)
		}
	}
	for _, name := range asked {
		refusals = append(refusals, name+" did not answer in time.")
	}
	slices.SortFunc(able, byName)
	return able, refusals, nil
}

func (s *Service) whyUnfit(computer crewComputer, provider string) error {
	switch {
	case computer.isSilent || computer.folder == "":
		return crewRefusalError(computer.name + ": " + s.computerSays(computer) + ".")
	case computer.isPaused:
		return crewRefusalError("All agents are paused on " + computer.name + ".")
	default:
		return s.offersAgent(computer, provider)
	}
}

func (s *Service) takeRoomiest(ctx context.Context, able []crewComputer) (crewComputer, func(), error) {
	places := &s.crew.places
	places.mutex.Lock()
	defer places.mutex.Unlock()
	if err := s.countAgents(ctx, able); err != nil {
		return crewComputer{}, nil, err
	}
	for index := range able {
		coming := places.taken[able[index].nodeID]
		able[index].agents += coming
		able[index].newcomers += coming
	}
	chosen := slices.MinFunc(able, byRoom)
	return chosen, places.take(chosen.nodeID), nil
}

func whyTaken(chosen crewComputer, able int) string {
	var why string
	switch standing := chosen.standing(); {
	case able == 1 && standing == shortOnMemory:
		why = "No other computer can take this worker now, although this one is short on memory"
	case able == 1:
		why = "No other computer can take this worker now"
	case standing == shortOnMemory:
		why = "All computers that can take this worker are short on memory, and this one has the most left"
	case standing == notMeasured:
		why = "No computer that can take this worker says how busy it is, and this one has the fewest agents at work"
	default:
		why = fmt.Sprintf("It has the most room of the %d computers that can take this worker now", able)
	}
	return " The hub chose " + chosen.name + ". " + why + ": " + chosen.says() + "."
}
