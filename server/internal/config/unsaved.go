package config

import (
	"os"
	"slices"
	"strings"
)

func (h Hub) Unsaved() []string {
	var names []string
	for name, isSet := range map[string]bool{
		"TSYN_ALLOWED_LOGINS":                      len(h.AllowedLogins) > 0,
		"TSYN_ALLOWED_TAGS":                        len(h.AllowedTags) > 0,
		"TSYN_ALLOWED_HOSTS":                       len(h.AllowedHosts) > 0,
		"TSYN_APP_ALIASES":                         len(h.AppAliases) > 0,
		"TSYN_TRUSTED_NODES":                       len(h.TrustedNodes) > 0,
		"TSYN_TRUST_FROM":                          h.TrustFrom.Group != "" || len(h.TrustFrom.Devices) > 0,
		"TSYN_NTFY_URL":                            h.NtfyURL != "",
		"TSYN_NTFY_TOPIC":                          h.NtfyTopic != "",
		"TSYN_NTFY_TOKEN":                          h.NtfyToken != "",
		"the key for push messages in credentials": h.FCMCredentialsFile != "" || holdsKey(h.CredentialsDir),
	} {
		if isSet {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	return names
}

func holdsKey(directory string) bool {
	if directory == "" {
		return false
	}
	entries, err := os.ReadDir(directory)
	return err == nil && slices.ContainsFunc(entries, func(entry os.DirEntry) bool {
		return strings.HasSuffix(entry.Name(), ".json")
	})
}
