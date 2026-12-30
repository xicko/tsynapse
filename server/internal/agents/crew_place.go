package agents

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	choosingPatience = 5 * time.Second
	turnSettles      = 15 * time.Second
)

const (
	noRoomAnywhere = "No computer has room for another worker now."
	errNoComputer  = crewRefusalError("No computer can take this worker now.")
)

type crewPlaces struct {
	mutex    sync.Mutex
	taken    map[string]int
	patience time.Duration
	settling time.Duration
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
	taken, release, err := s.takeRoom(ctx, asking.session.ID, computer)
	if err != nil {
		return workerPlace{}, err
	}
	place.release = release
	lacks := taken.lacks()
	switch {
	case lacks == "":
		return place, nil
	case taken.isPaused:
		place.why = " The owner paused all agents on " + computer.name + ", so it does nothing until the owner lets them continue."
		return place, nil
	}
	place.why = " " + computer.name + " has no room for another worker, because " + lacks + "."
	if err := s.mayGoWithoutRoom(ctx, asking, provider); err != nil {
		release()
		return workerPlace{}, err
	}
	return place, nil
}

func (s *Service) takeRoom(ctx context.Context, managerID uuid.UUID, computer crewComputer) (crewComputer, func(), error) {
	places := &s.crew.places
	places.mutex.Lock()
	defer places.mutex.Unlock()
	one := []crewComputer{computer}
	if err := s.countAgents(ctx, one, managerID); err != nil {
		return computer, nil, err
	}
	one[0].crewRoom = one[0].expecting(places.taken[computer.nodeID])
	return one[0], places.take(computer.nodeID), nil
}

func (s *Service) mayGoWithoutRoom(ctx context.Context, asking seat, provider string) error {
	count, err := s.crewCount(ctx, asking.project.ID, asking.session.ID)
	if err != nil || count.AtWork == 0 {
		return err
	}
	able, _, err := s.ableComputers(ctx, asking, provider)
	if err != nil {
		return err
	}
	_, release, err := s.takeRoomiest(ctx, asking.session.ID, able, count.AtWork)
	if err == nil {
		release()
	}
	return err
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
	count, err := s.crewCount(ctx, asking.project.ID, asking.session.ID)
	if err != nil {
		return workerPlace{}, err
	}
	for len(able) > 0 {
		chosen, release, err := s.takeRoomiest(ctx, asking.session.ID, able, count.AtWork)
		if err != nil {
			return workerPlace{}, err
		}
		place, err := s.prepareInTime(ctx, asking, wanted, provider, chosen, len(able) > 1)
		if err == nil {
			place.why, place.release = whyTaken(chosen, able), release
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
	if able, refusals, err = s.withoutRefused(ctx, asking, able, refusals); err != nil {
		return nil, nil, err
	}
	return s.withoutFailing(ctx, able, refusals)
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

func (s *Service) takeRoomiest(ctx context.Context, managerID uuid.UUID, able []crewComputer, atWork int64) (crewComputer, func(), error) {
	places := &s.crew.places
	places.mutex.Lock()
	defer places.mutex.Unlock()
	if err := s.countAgents(ctx, able, managerID); err != nil {
		return crewComputer{}, nil, err
	}
	for index := range able {
		able[index].crewRoom = able[index].expecting(places.taken[able[index].nodeID])
	}
	if len(able) == 0 {
		return crewComputer{}, nil, errNoComputer
	}
	chosen := slices.MinFunc(able, byClearance)
	if chosen.lacks() != "" && atWork > 0 {
		return crewComputer{}, nil, crewRefusalError(noRoomFor(able))
	}
	return chosen, places.take(chosen.nodeID), nil
}

func noRoomFor(able []crewComputer) string {
	said := []string{noRoomAnywhere}
	for _, computer := range able {
		said = append(said, computer.name+": "+computer.lacks()+".")
	}
	said = append(said, "End your turn if you have nothing else to do. When a worker ends its turn, the news come to you, and you can start the next one then.")
	return strings.Join(said, " ")
}

func byClearance(left, right crewComputer) int {
	isLeftFull, isRightFull := left.lacks() != "", right.lacks() != ""
	switch {
	case isLeftFull == isRightFull:
		return cmp.Or(cmp.Compare(left.clearance, right.clearance), byRoom(left, right))
	case isLeftFull:
		return 1
	default:
		return -1
	}
}

func whyTaken(chosen crewComputer, computers []crewComputer) string {
	able := 0
	for _, computer := range computers {
		if computer.clearance == chosen.clearance {
			able++
		}
	}
	var why string
	switch standing := chosen.standing(); {
	case able == 1 && len(computers) > 1:
		why = "It is the only one that can take this worker now without a question to the owner"
	case able == 1 && chosen.isShortOnMemory():
		why = "No other computer can take this worker now, although this one is short on memory"
	case able == 1 && standing == isFull:
		why = "No other computer can take this worker now, although this one is full"
	case able == 1:
		why = "No other computer can take this worker now"
	case standing == isAlone:
		why = "All computers that can take this worker are short on memory or full. On this one no other agent is at work, and it has the most memory left"
	case standing == isFull:
		why = "All computers that can take this worker are short on memory or full, and this one has the most memory left"
	case standing == notMeasured:
		why = "No computer that can take this worker says how busy it is, and this one has the fewest agents at work"
	default:
		why = fmt.Sprintf("It has the most room of the %d computers that can take this worker now", able)
		if len(computers) > able {
			why += " without a question to the owner"
		}
	}
	return " The hub chose " + chosen.name + ". " + why + ": " + chosen.says() + "."
}
