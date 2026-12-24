package status

import (
	"fmt"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
)

const (
	megabyte = 1e6
	gigabyte = 1e9
	day      = 24 * time.Hour
)

var wayTexts = map[core.WayState]string{
	core.WayUnknown: "nothing sent since the start",
	core.WayWorks:   "works",
	core.WayFails:   "the last message did not get through",
	core.WayRefused: "refuses the key of the hub",
}

func textOf(current HubStatus, now time.Time) string {
	var text strings.Builder
	line := func(format string, values ...any) { fmt.Fprintf(&text, format+"\n", values...) }

	line("tsynapse hub %s", current.Version)
	line("running since %s, %s", moment(&current.StartedAt), span(now.Sub(current.StartedAt)))
	if current.Disk != nil {
		line("disk: %s free of %s", size(current.Disk.FreeBytes), size(current.Disk.TotalBytes))
	}
	line("database: %s, %d of %d connections in use", size(current.Database.SizeBytes), current.Database.Connections, current.Database.MostConnections)
	for _, table := range current.Database.LargestTables {
		line("  %s %s", table.Name, size(table.SizeBytes))
	}
	line("what takes the room:")
	for _, stored := range current.Storage {
		line("  %s %s", stored.Kind, size(stored.SizeBytes))
	}
	line("last backup: %s", moment(current.LastBackupAt))
	for _, way := range current.Push {
		line("push over %s: %s", way.Name, wayTexts[core.WayState(way.State)])
	}
	line("computers:")
	for _, computer := range current.Computers {
		state := "not linked"
		if computer.Linked {
			state = "linked"
		}
		line("  %s %s, %s", computer.Name, computer.Version, state)
	}
	line("devices, with their last request, battery and notifications:")
	for _, device := range current.Devices {
		name := strings.TrimSpace(device.Name + " " + device.AppVersion)
		line("  %s: %s | %s | %s", name, moment(device.HeardAt), moment(device.BatteryAt), moment(device.NotificationsAt))
	}
	return text.String()
}

func moment(at *time.Time) string {
	if at == nil {
		return "-"
	}
	return at.UTC().Format("2006-01-02 15:04") + " UTC"
}

func span(length time.Duration) string {
	if length >= day {
		return fmt.Sprintf("%d d %d h", length/day, length%day/time.Hour)
	}
	return fmt.Sprintf("%d h %d min", length/time.Hour, length%time.Hour/time.Minute)
}

func size(bytes int64) string {
	if bytes < gigabyte {
		return fmt.Sprintf("%.1f MB", float64(bytes)/megabyte)
	}
	return fmt.Sprintf("%.1f GB", float64(bytes)/gigabyte)
}
