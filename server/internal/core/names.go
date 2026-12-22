package core

import "strings"

func ShortName(name string) string {
	label, _, _ := strings.Cut(name, ".")
	if label == "" {
		return name
	}
	return label
}
