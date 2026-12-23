package tsync

import "time"

const (
	OnHost     = "host"
	OnSupabase = "supabase"

	defaultBucket = "tsync-storage"
)

type OldSettings struct {
	ID            string
	AlertsEnabled *bool
	WakeEnabled   *bool
	MutedDevices  []string
}

type DeviceConfig struct {
	ID          string
	BatterySync *bool
	MACAddress  string
	ADBPort     *int64
}

type BlockRule struct {
	ID        string
	Kind      string
	DeviceID  string
	Text      string
	Package   string
	CreatedAt *time.Time
}

type Job struct {
	ID        string
	Name      string
	Kind      string
	Schedule  string
	Active    bool
	Message   string
	Since     string
	URL       string
	CreatedAt *time.Time
}

type File struct {
	ID        string
	StoredIn  string
	DeviceID  string
	Name      string
	Path      string
	Bucket    string
	Size      *int64
	MediaType string
	SHA256    string
	ExpiresAt *time.Time
	CreatedAt *time.Time
}

type Notification struct {
	ID           string
	Kind         string
	DeviceID     string
	Package      string
	Title        string
	BigTitle     string
	Text         string
	BigText      string
	Conversation string
	PostedAt     *time.Time
	CreatedAt    *time.Time
}

func (d Document) OldSettings() OldSettings {
	settings := OldSettings{
		ID:            d.id(),
		AlertsEnabled: d.truth("alert", "enabled"),
		WakeEnabled:   d.truth("wol", "enabled"),
	}
	value, found := d.value("alert", "denylist")
	if !found {
		return settings
	}
	list, valid := value.ArrayOK()
	if !valid {
		return settings
	}
	entries, err := list.Values()
	if err != nil {
		return settings
	}
	for _, entry := range entries {
		settings.MutedDevices = append(settings.MutedDevices, identifier(entry))
	}
	return settings
}

func (d Document) DeviceConfig() DeviceConfig {
	return DeviceConfig{
		ID:          d.id(),
		BatterySync: d.truth("batterySync"),
		MACAddress:  d.text("windowsConfig", "macAddress"),
		ADBPort:     d.number("androidConfig", "adb", "port"),
	}
}

func (d Document) BlockRule(zone *time.Location) BlockRule {
	return BlockRule{
		ID:        d.id(),
		Kind:      d.text("type"),
		DeviceID:  d.reference("tailscaleId"),
		Text:      d.text("text"),
		Package:   d.text("packageIdentifier"),
		CreatedAt: d.createdAt(zone),
	}
}

func (d Document) Job(zone *time.Location) Job {
	active := d.truth("isActive")
	return Job{
		ID:        d.id(),
		Name:      d.text("name"),
		Kind:      d.text("type"),
		Schedule:  d.text("cronExpression"),
		Active:    active == nil || *active,
		Message:   d.text("data", "message"),
		Since:     d.day(zone, "data", "startDate"),
		URL:       d.text("data", "url"),
		CreatedAt: d.createdAt(zone),
	}
}

func (d Document) File(zone *time.Location) File {
	file := File{
		ID:        d.id(),
		StoredIn:  d.text("storedIn"),
		DeviceID:  d.reference("tailscaleId"),
		Name:      d.text("name"),
		Path:      d.text("path"),
		Bucket:    d.text("supabaseBucket"),
		Size:      d.number("sizeBytes"),
		MediaType: d.text("mimetype"),
		SHA256:    d.text("sha256"),
		ExpiresAt: d.moment(zone, "expiresAt"),
		CreatedAt: d.createdAt(zone),
	}
	if file.Bucket == "" {
		file.Bucket = defaultBucket
	}
	return file
}

func (d Document) Notification(zone *time.Location) Notification {
	notification := Notification{
		ID:           d.id(),
		Kind:         d.text("type"),
		DeviceID:     d.reference("tailscaleId"),
		Package:      d.text("android", "packageName"),
		Title:        d.text("android", "title"),
		BigTitle:     d.text("android", "titleBig"),
		Text:         d.text("android", "text"),
		BigText:      d.text("android", "bigText"),
		Conversation: d.text("android", "conversationTitle"),
		PostedAt:     d.moment(zone, "android", "timestamp"),
		CreatedAt:    d.createdAt(zone),
	}
	if notification.PostedAt == nil {
		notification.PostedAt = d.moment(zone, "timestamp")
	}
	return notification
}

func (d Document) DeviceID() string {
	return d.reference("tailscaleId")
}
