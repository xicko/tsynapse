package secrecy

import (
	"bytes"
	"path"
	"regexp"
	"slices"
	"strings"
)

type marked struct {
	beginnings [][]byte
	pattern    *regexp.Regexp
}

var inFiles = markedShapes(known.Keys)

func markedShapes(wanted []shape) []marked {
	var made []marked
	for _, one := range wanted {
		if len(one.InFiles) == 0 {
			continue
		}
		next := marked{pattern: regexp.MustCompile(one.Pattern)}
		for _, beginning := range one.InFiles {
			next.beginnings = append(next.beginnings, []byte(beginning))
		}
		made = append(made, next)
	}
	return made
}

func IsSecretFile(name string) bool {
	name = strings.ToLower(path.Base(name))
	return fitsAny(known.SecretFiles, name) && !fitsAny(known.OpenFiles, name)
}

func fitsAny(patterns []string, name string) bool {
	return slices.ContainsFunc(patterns, func(pattern string) bool {
		fits, _ := path.Match(pattern, name)
		return fits
	})
}

func HasKey(content []byte) bool {
	return slices.ContainsFunc(inFiles, func(one marked) bool {
		return slices.ContainsFunc(one.beginnings, func(beginning []byte) bool { return bytes.Contains(content, beginning) }) && one.pattern.Match(content)
	})
}
