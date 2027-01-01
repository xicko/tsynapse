package nodes

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/backuplink"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/nodes/store"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	allowAction    = "node.allow"
	withdrawAction = "node.withdraw"
	selfRefusal    = "a computer cannot allow itself, use another device"

	sourceSetting = "setting"
	sourceApp     = "app"

	tellTimeout = 5 * time.Second
)

var permissions = map[nodelink.Capability]wording.Text{
	nodelink.CapabilityADB:      wording.Say("control phones over ADB"),
	nodelink.CapabilityTerminal: wording.Say("offer a shell"),
	nodelink.CapabilityAgent:    wording.Say("run AI agents"),
	nodelink.CapabilityFolders:  wording.Say("sync folders with your other computers"),
	nodelink.CapabilityExplorer: wording.Say("show and change all its files"),
	nodelink.CapabilityCamera:   wording.Say("show its camera live"),
	backuplink.Capability:       wording.Say("keep copies of everything on the hub"),
}

type TrustInput struct {
	NodeID     string `path:"nodeId" maxLength:"64"`
	Capability string `path:"capability" enum:"adb,terminal,agent,backup,folders,explorer,camera"`
}

func (i TrustInput) target() string {
	return i.Capability + ":" + i.NodeID
}

func (s *Service) allow(ctx context.Context, input *TrustInput) (*core.Empty, error) {
	caller, _ := identity.FromContext(ctx)
	refusal, err := s.WhyNotGiver(ctx, caller)
	if err != nil {
		return nil, err
	}
	if refusal == "" && caller.DeviceID == input.NodeID {
		refusal = selfRefusal
	}
	if refusal != "" {
		return nil, s.refuse(ctx, allowAction, input, huma.Error403Forbidden(refusal))
	}
	release, err := s.turns.take(ctx, input.NodeID)
	if err != nil {
		return nil, err
	}
	defer release()
	node, row, err := s.find(ctx, input.NodeID)
	if err != nil {
		return nil, s.refuse(ctx, allowAction, input, err)
	}
	capability := nodelink.Capability(input.Capability)
	if !slices.Contains(row.Capabilities, input.Capability) {
		return nil, s.refuse(ctx, allowAction, input, huma.Error409Conflict("this computer does not offer that. Turn it on there first"))
	}
	if s.trust.objectionOfSetting(node, capability) == "" {
		return nil, nil
	}
	added, err := s.queries.AddGrant(ctx, store.AddGrantParams{
		NodeID:          input.NodeID,
		Capability:      input.Capability,
		GrantedByLogin:  caller.Login,
		GrantedByDevice: caller.DeviceID,
		GrantedByName:   core.CallerName(ctx, s.dependencies.Devices, caller),
		GrantedAt:       s.dependencies.Now(),
	})
	if err != nil {
		return nil, fmt.Errorf("store what a node may do: %w", err)
	}
	if added == 0 {
		return nil, nil
	}
	s.dependencies.Push.Withdraw(questionKey(input.NodeID))
	node.granted = append(node.granted, capability)
	s.settle(ctx, node, row, capability)
	s.announce(ctx, allowAction, input, core.Message{
		Title: wording.AsIs(s.nameOf(ctx, row)),
		Body:  wording.Say("May %s now, allowed by %s", permissions[capability], core.CallerName(ctx, s.dependencies.Devices, caller)),
	})
	return nil, nil
}

func (s *Service) withdraw(ctx context.Context, input *TrustInput) (*core.Empty, error) {
	caller, _ := identity.FromContext(ctx)
	if len(caller.Tags) > 0 || caller.Login == "" {
		return nil, s.refuse(ctx, withdrawAction, input, huma.Error403Forbidden("only a person can take this back, and this device has no owner"))
	}
	release, err := s.turns.take(ctx, input.NodeID)
	if err != nil {
		return nil, err
	}
	defer release()
	node, row, err := s.find(ctx, input.NodeID)
	if err != nil {
		return nil, s.refuse(ctx, withdrawAction, input, err)
	}
	capability := nodelink.Capability(input.Capability)
	removed, err := s.queries.RemoveGrant(ctx, store.RemoveGrantParams{NodeID: input.NodeID, Capability: input.Capability})
	if err != nil {
		return nil, fmt.Errorf("remove what a node may do: %w", err)
	}
	s.remember(ctx, row, input.Capability)
	isFixed := s.trust.objectionOfSetting(node, capability) == ""
	if removed > 0 {
		s.tellTrustEnded(ctx, input.NodeID, capability)
		node.granted = slices.DeleteFunc(node.granted, func(granted nodelink.Capability) bool { return granted == capability })
		if !isFixed {
			s.settle(ctx, node, row, capability)
		}
		s.announce(ctx, withdrawAction, input, core.Message{
			Title: wording.AsIs(s.nameOf(ctx, row)),
			Body:  wording.Say("May no longer %s, taken back by %s", permissions[capability], core.CallerName(ctx, s.dependencies.Devices, caller)),
		})
	}
	if isFixed {
		return nil, s.refuse(ctx, withdrawAction, input, huma.Error409Conflict(fmt.Sprintf("%s on the hub allows this, so it has to be changed there", trustSetting)))
	}
	return nil, nil
}

func (s *Service) tellTrustEnded(ctx context.Context, nodeID string, capability nodelink.Capability) {
	for _, module := range s.modules {
		if watcher, watches := module.(core.TrustWatcher); watches {
			watcher.TrustEnded(context.WithoutCancel(ctx), nodeID, capability)
		}
	}
}

func (s *Service) TrustedWith(ctx context.Context, capability nodelink.Capability) ([]core.TrustedNode, error) {
	listed, err := s.list(ctx, nil)
	if err != nil {
		return nil, err
	}
	var trusted []core.TrustedNode
	for _, node := range listed.Body.Items {
		index := slices.IndexFunc(node.Trust.Given, func(given GivenTrust) bool { return given.Capability == string(capability) })
		if index < 0 || node.LeftTailnet {
			continue
		}
		trusted = append(trusted, core.TrustedNode{
			ID:          node.ID,
			Name:        node.DisplayName,
			Connected:   node.Connected,
			FromSetting: node.Trust.Given[index].Source == sourceSetting,
		})
	}
	return trusted, nil
}

func (s *Service) UsedFor(ctx context.Context, capability nodelink.Capability) ([]string, error) {
	listed, err := s.list(ctx, nil)
	if err != nil {
		return nil, err
	}
	var used []string
	for _, node := range listed.Body.Items {
		if slices.Contains(node.Capabilities, string(capability)) {
			used = append(used, node.ID)
		}
	}
	return used, nil
}

func (s *Service) nameOf(ctx context.Context, row store.Node) string {
	return core.CallerName(ctx, s.dependencies.Devices, identity.Caller{DeviceID: row.ID, DeviceName: row.Name})
}

func (s *Service) find(ctx context.Context, nodeID string) (candidate, store.Node, error) {
	row, err := s.queries.FindNode(ctx, nodeID)
	if errors.Is(err, pgx.ErrNoRows) {
		return candidate{}, store.Node{}, huma.Error404NotFound("the computer is not known")
	}
	if err != nil {
		return candidate{}, store.Node{}, fmt.Errorf("find a node: %w", err)
	}
	node := candidate{id: row.ID, name: strings.ToLower(row.Name)}
	node.nameHolder, err = s.queries.FindClaimedName(ctx, node.name)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return candidate{}, store.Node{}, fmt.Errorf("find who holds the name of a node: %w", err)
	}
	node.granted, err = s.grantedTo(ctx, nodeID)
	return node, row, err
}

func (s *Service) grantedTo(ctx context.Context, nodeID string) ([]nodelink.Capability, error) {
	grants, err := s.queries.ListGrantsOfNode(ctx, nodeID)
	if err != nil {
		return nil, fmt.Errorf("list what a node may do: %w", err)
	}
	return capabilitiesOf(grants), nil
}

func capabilitiesOf(grants []store.NodeGrant) []nodelink.Capability {
	var granted []nodelink.Capability
	for _, grant := range grants {
		granted = append(granted, nodelink.Capability(grant.Capability))
	}
	return granted
}

func (t trust) describe(node candidate, grants []store.NodeGrant) *NodeTrust {
	described := &NodeTrust{Given: []GivenTrust{}}
	for _, capability := range knownCapabilities {
		if t.trustsEveryoneWith(capability) || slices.Contains(openCapabilities, capability) {
			continue
		}
		if t.objectionOfSetting(node, capability) == "" {
			described.Given = append(described.Given, GivenTrust{Capability: string(capability), Source: sourceSetting})
			continue
		}
		for _, grant := range grants {
			if grant.Capability == string(capability) && !t.from.areNobody() {
				described.Given = append(described.Given, GivenTrust{Capability: grant.Capability, Source: sourceApp, By: grant.GrantedByName, At: &grant.GrantedAt})
			}
		}
	}
	return described
}

func (s *Service) settle(ctx context.Context, node candidate, row store.Node, changed nodelink.Capability) {
	defer s.dependencies.Events.Publish(events.NodeUpdated, events.NodeData{NodeID: node.id})
	reached := s.trust.judge(node, converted[nodelink.Capability](row.Capabilities))
	link, linked := s.registry.Link(node.id)
	if linked {
		link.Use(reached.used)
	}
	s.tell(ctx, node.id, reached.used)
	if !linked {
		return
	}
	if !link.Uses(changed) {
		link.End(changed)
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), tellTimeout)
	defer cancel()
	err := link.Tell(ctx, nodelink.MethodTrust, nodelink.TrustChanged{Capabilities: []nodelink.Capability{changed}})
	if err == nil {
		return
	}
	s.dependencies.Logger.Info("a node has to link again to learn what it may do", "node", node.id, "reason", err)
	isOlder := nodelink.HasCode(err, nodelink.CodeUnknownMethod)
	if changed == nodelink.CapabilityAgent || changed == nodelink.CapabilityTerminal && !isOlder {
		link.Close()
	}
}

func (s *Service) refuse(ctx context.Context, action string, input *TrustInput, reason error) error {
	s.record(ctx, action, input, core.Refused)
	return reason
}

func (s *Service) announce(ctx context.Context, action string, input *TrustInput, message core.Message) {
	s.record(ctx, action, input, core.Succeeded)
	caller, _ := identity.FromContext(ctx)
	message.Category = core.CategoryComputers
	message.Key = "trust:" + input.target()
	message.Urgent = true
	message.OnlyPushed = true
	message.Data = map[string]string{"deviceId": input.NodeID}
	message.ExcludeDeviceID = caller.DeviceID
	if err := s.dependencies.Push.Send(context.WithoutCancel(ctx), message); err != nil {
		s.dependencies.Logger.Error("tell the other devices what a node may do", "node", input.NodeID, "error", err)
	}
}

func (s *Service) record(ctx context.Context, action string, input *TrustInput, outcome core.Outcome) {
	if err := s.dependencies.Audit.Record(ctx, action, input.target(), outcome); err != nil {
		s.dependencies.Logger.Error("record who changed what a node may do", "node", input.NodeID, "error", err)
	}
}
