package cameras

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	lookAction  = "camera.look"
	closeAction = "camera.close"
	lookConsent = "camera.look"
	problemKind = "camera:"

	openTimeout  = nodelink.CameraAnswersWithin + 5*time.Second
	listTimeout  = 5 * time.Second
	auditTimeout = 5 * time.Second
	doesWhat     = "show its camera"
)

var (
	errUnknownDevice = huma.Error404NotFound("the device does not exist")
	errNotOwner      = huma.Error403Forbidden("only the owner of a computer can look at its camera")
	errNotConnected  = huma.Error503ServiceUnavailable("tsynapse on the computer is not connected")
	errTurnedOff     = huma.Error409Conflict("this computer does not show its camera. Turn it on there, and allow it on your phone")
	errUnknownCamera = huma.Error404NotFound("this computer has no such camera now")
	errGone          = huma.Error404NotFound("nobody looks at this camera any more")
	errStopping      = huma.Error503ServiceUnavailable("the hub is stopping")
	errProtocol      = errors.New("the computer broke the protocol of the camera")

	whyNot = map[nodelink.CameraEnd]string{
		nodelink.CameraInUse:       "another program uses this camera",
		nodelink.CameraUnplugged:   "the camera was unplugged",
		nodelink.CameraNotAllowed:  "the computer does not let tsynapse use its camera. Allow it there",
		nodelink.CameraNobodyThere: "nobody is logged in to this computer, so it cannot say there who looks",
		nodelink.CameraAppClosed:   "tsynapse has to be open on this computer",
		nodelink.CameraStopped:     "somebody stopped this at the computer",
		nodelink.CameraFull:        "3 devices already look at the cameras of this computer",
		nodelink.CameraOther:       "the camera could not be opened",
	}
)

type limits struct {
	unseen  time.Duration
	left    time.Duration
	ping    time.Duration
	silence time.Duration
}

var defaultLimits = limits{unseen: 20 * time.Second, left: 10 * time.Second, ping: 5 * time.Second, silence: 10 * time.Second}

type Service struct {
	dependencies core.Dependencies
	limits       limits

	mutex    sync.Mutex
	stopping bool
	views    map[string]*view
	active   sync.WaitGroup
}

func New(dependencies core.Dependencies) *Service {
	return &Service{dependencies: dependencies, limits: defaultLimits, views: map[string]*view{}}
}

func (s *Service) Run(ctx context.Context) error {
	<-ctx.Done()
	s.mutex.Lock()
	s.stopping = true
	for _, open := range s.views {
		open.stop(nodelink.CameraLeft)
	}
	s.mutex.Unlock()
	s.active.Wait()
	return nil
}

func (s *Service) mayLook(ctx context.Context, deviceID string) error {
	device, err := s.dependencies.Devices.Find(ctx, deviceID)
	if errors.Is(err, core.ErrNotFound) {
		return errUnknownDevice
	}
	if err != nil {
		return fmt.Errorf("find the computer of a camera: %w", err)
	}
	caller, _ := identity.FromContext(ctx)
	isNobodys := device.OwnerLogin == "" && s.dependencies.Config.Environment != config.Development
	if isNobodys || !caller.IsPerson() || !s.dependencies.IsOwner(caller, device.OwnerLogin) {
		return errNotOwner
	}
	switch {
	case !slices.Contains(s.dependencies.Nodes.NodeIDs(), deviceID):
		return errNotConnected
	case !slices.Contains(s.dependencies.Nodes.WithCapability(nodelink.CapabilityCamera), deviceID):
		return errTurnedOff
	default:
		return nil
	}
}

func (s *Service) camerasOf(ctx context.Context, deviceID string) (nodelink.CameraList, error) {
	ctx, cancel := context.WithTimeout(ctx, listTimeout)
	defer cancel()
	var known nodelink.CameraList
	if err := s.dependencies.Nodes.Call(ctx, deviceID, nodelink.MethodCameraList, struct{}{}, &known); err != nil {
		return known, s.explain(ctx, deviceID, err)
	}
	known.Items = known.Items[:min(len(known.Items), nodelink.MostCameras)]
	return known, nil
}

func (s *Service) open(ctx context.Context, deviceID, cameraID, attemptID string, quality nodelink.CameraQuality) (CameraView, error) {
	opened, err := s.start(ctx, deviceID, cameraID, attemptID, quality)
	if err != nil {
		s.record(ctx, lookAction, deviceID, outcomeOf(err))
		return CameraView{}, err
	}
	s.record(ctx, lookAction, deviceID, core.Succeeded)
	close(opened.announced)
	return opened.shown, nil
}

func outcomeOf(err error) core.Outcome {
	var refusal huma.StatusError
	if errors.As(err, &refusal) && refusal.GetStatus() < http.StatusInternalServerError {
		return core.Refused
	}
	return core.Failed
}

func (s *Service) start(ctx context.Context, deviceID, cameraID, attemptID string, quality nodelink.CameraQuality) (*view, error) {
	if err := s.mayLook(ctx, deviceID); err != nil {
		return nil, err
	}
	known, err := s.camerasOf(ctx, deviceID)
	if err != nil {
		return nil, err
	}
	place := slices.IndexFunc(known.Items, func(camera nodelink.Camera) bool { return camera.ID == cameraID })
	if place < 0 {
		if known.Lacks != "" {
			return nil, problemOf(known.Lacks)
		}
		return nil, errUnknownCamera
	}
	err = s.dependencies.Consents.Need(ctx, core.Consent{
		Kind: lookConsent, Subject: []any{deviceID, cameraID}, Attempt: attemptID, OnlyPhone: true,
		Says:   wording.Say("Look at the camera of %s, live", core.NameOf(ctx, s.dependencies.Devices, deviceID)),
		Detail: known.Items[place].Name,
	})
	if err != nil {
		return nil, err
	}
	caller, _ := identity.FromContext(ctx)
	computer, err := s.dependencies.Devices.Find(ctx, deviceID)
	if err != nil {
		return nil, err
	}
	stream, err := s.dependencies.Nodes.Open(context.WithoutCancel(ctx), deviceID, nodelink.MethodCameraWatch, nodelink.CameraOpen{
		CameraID: cameraID, Quality: quality, Login: caller.Login, Device: core.CallerName(ctx, s.dependencies.Devices, caller),
		Language: computer.Language.Tag(),
	})
	if err != nil {
		return nil, s.explain(ctx, deviceID, err)
	}
	if err := accepted(ctx, stream); err != nil {
		stream.Close()
		return nil, s.explain(ctx, deviceID, err)
	}
	now := s.dependencies.Now().UTC()
	shown := CameraView{ID: uuid.NewString(), DeviceID: deviceID, CameraID: cameraID, CreatedAt: now, EndsAt: now.Add(nodelink.LongestCameraView)}
	opened := newView(context.WithoutCancel(ctx), caller, shown, stream, s.limits)
	if !s.add(opened) {
		stream.Close()
		return nil, errStopping
	}
	return opened, nil
}

func accepted(ctx context.Context, stream *nodelink.Stream) error {
	ctx, cancel := context.WithTimeout(ctx, openTimeout)
	defer cancel()
	var first nodelink.CameraOutput
	switch err := stream.Receive(ctx, &first); {
	case err != nil:
		return err
	case first.Ended != "":
		return problemOf(first.Ended)
	case !first.Accepted:
		return errProtocol
	default:
		return nil
	}
}

func problemOf(ended nodelink.CameraEnd) error {
	ended = known(ended)
	return core.Problem(http.StatusConflict, problemKind+string(ended), whyNot[ended])
}

func known(ended nodelink.CameraEnd) nodelink.CameraEnd {
	if _, isKnown := whyNot[ended]; isKnown || ended == nodelink.CameraLeft || ended == nodelink.CameraTimeOver {
		return ended
	}
	return nodelink.CameraOther
}

func (s *Service) explain(ctx context.Context, deviceID string, err error) error {
	var told huma.StatusError
	switch {
	case errors.As(err, &told):
		return err
	case nodelink.HasCode(err, nodelink.CodeUnknownMethod):
		return huma.Error503ServiceUnavailable(core.TooOld(core.NameOf(ctx, s.dependencies.Devices, deviceID), doesWhat))
	default:
		return core.NodeError(err)
	}
}

func (s *Service) add(opened *view) bool {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.stopping {
		return false
	}
	s.views[opened.shown.ID] = opened
	s.active.Go(func() { s.follow(opened) })
	return true
}

func (s *Service) follow(opened *view) {
	ended := opened.run()
	<-opened.announced
	outcome := core.Succeeded
	if ended == nodelink.CameraOther {
		outcome = core.Failed
	}
	s.record(opened.whoEnded(), closeAction, opened.shown.DeviceID, outcome)
	close(opened.recorded)
	s.mutex.Lock()
	defer s.mutex.Unlock()
	delete(s.views, opened.shown.ID)
}

func (s *Service) find(id string, isWanted func(*view) bool) (*view, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if found, isOpen := s.views[strings.ToLower(id)]; isOpen && isWanted(found) {
		return found, nil
	}
	return nil, errGone
}

func (s *Service) mayStay(ctx context.Context, looking *view) bool {
	device, err := s.dependencies.Devices.Find(ctx, looking.viewer.DeviceID)
	return err != nil && !errors.Is(err, core.ErrNotFound) || err == nil && !device.HasNoAccess && s.dependencies.StillAllows(looking.viewer)
}

func (s *Service) record(ctx context.Context, action, deviceID string, outcome core.Outcome) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), auditTimeout)
	defer cancel()
	if err := s.dependencies.Audit.Record(ctx, action, deviceID, outcome); err != nil {
		s.dependencies.Logger.Error("record a look at a camera", "action", action, "device", deviceID, "error", err)
	}
}
