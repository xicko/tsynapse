package config

type Live struct {
	Capabilities       []string `json:"capabilities"`
	AgentRoots         []string `json:"agentRoots"`
	ReceiveDir         string   `json:"receiveDir"`
	HubDevice          string   `json:"hubDevice"`
	NotificationReader string   `json:"notificationReader"`
	StayAwake          bool     `json:"stayAwake"`
}

func (n Node) With(live Live) Node {
	n.Capabilities = live.Capabilities
	n.AgentRoots = live.AgentRoots
	n.ReceiveDir = live.ReceiveDir
	n.HubDevice = live.HubDevice
	n.NotificationReader = live.NotificationReader
	n.StayAwake = live.StayAwake
	return n
}

func (n Node) IsSameFor(capability string, other Node) bool {
	switch capability {
	case "files":
		return n.ReceiveDir == other.ReceiveDir && n.HubDevice == other.HubDevice
	case "notifications":
		return n.NotificationReader == other.NotificationReader
	default:
		return true
	}
}
