package nodes

import (
	"fmt"
	"slices"
	"strings"

	"github.com/xicko/tsynapse/server/internal/backuplink"
	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const trustSetting = "TSYN_TRUSTED_NODES"

var (
	openCapabilities = []nodelink.Capability{
		nodelink.CapabilityBattery,
		nodelink.CapabilityFiles,
		nodelink.CapabilityNotifications,
		nodelink.CapabilityPower,
		nodelink.CapabilityWake,
	}
	knownCapabilities = []nodelink.Capability{
		nodelink.CapabilityADB,
		nodelink.CapabilityAgent,
		backuplink.Capability,
		nodelink.CapabilityBattery,
		nodelink.CapabilityFiles,
		nodelink.CapabilityFolders,
		nodelink.CapabilityNotifications,
		nodelink.CapabilityPower,
		nodelink.CapabilityTerminal,
		nodelink.CapabilityWake,
	}
)

type trust struct {
	everyone bool
	listed   config.TrustedNodes
	from     givers
}

type candidate struct {
	id         string
	name       string
	nameHolder string
	granted    []nodelink.Capability
}

type verdict struct {
	used     []nodelink.Capability
	withheld []WithheldCapability

	offersCopies bool
}

func newTrust(settings config.Hub) trust {
	return trust{
		everyone: settings.Environment == config.Development && len(settings.TrustedNodes) == 0,
		listed:   settings.TrustedNodes,
		from:     newGivers(settings),
	}
}

func (t trust) names() []string {
	names := []string{}
	for _, trusted := range t.listed {
		names = append(names, trusted.Names...)
	}
	return names
}

func (t trust) unlisted() []nodelink.Capability {
	return slices.DeleteFunc(slices.Clone(knownCapabilities), func(capability nodelink.Capability) bool {
		trusted := t.listed[capability]
		return t.everyone || capability == backuplink.Capability || slices.Contains(openCapabilities, capability) || len(trusted.IDs)+len(trusted.Names) > 0
	})
}

func (t trust) judge(node candidate, announced []nodelink.Capability) verdict {
	reached := verdict{used: []nodelink.Capability{}, withheld: []WithheldCapability{}}
	for _, capability := range recognized(announced) {
		objection := t.objection(node, capability)
		if objection != "" && capability == backuplink.Capability {
			reached.offersCopies = true
			continue
		}
		if objection != "" {
			reached.withheld = append(reached.withheld, WithheldCapability{Capability: string(capability), Reason: objection})
			continue
		}
		reached.used = append(reached.used, capability)
	}
	return reached
}

func (t trust) objection(node candidate, capability nodelink.Capability) string {
	if slices.Contains(node.granted, capability) && !t.from.areNobody() {
		return ""
	}
	return t.objectionOfSetting(node, capability)
}

func (t trust) objectionOfSetting(node candidate, capability nodelink.Capability) string {
	trusted := t.listed[capability]
	switch {
	case t.trustsEveryoneWith(capability), slices.Contains(openCapabilities, capability), slices.Contains(trusted.IDs, node.id):
		return ""
	case node.nameHolder != "" && node.nameHolder != node.id:
		return fmt.Sprintf("the name %s belonged to the device %s before, so %s needs %s:%s",
			node.name, node.nameHolder, trustSetting, capability, node.id)
	case !strings.Contains(node.name, "."):
		return fmt.Sprintf("%s does not have %s:%s", trustSetting, capability, node.id)
	case !slices.Contains(trusted.Names, node.name):
		return fmt.Sprintf("%s has neither %s:%s nor %s:%s", trustSetting, capability, node.id, capability, node.name)
	default:
		return ""
	}
}

func (t trust) trustsEveryoneWith(capability nodelink.Capability) bool {
	return t.everyone && capability != backuplink.Capability
}

func recognized(announced []nodelink.Capability) []nodelink.Capability {
	return slices.DeleteFunc(slices.Clone(knownCapabilities), func(capability nodelink.Capability) bool {
		return !slices.Contains(announced, capability)
	})
}

func converted[To, From ~string](values []From) []To {
	result := make([]To, len(values))
	for index, value := range values {
		result[index] = To(value)
	}
	return result
}
