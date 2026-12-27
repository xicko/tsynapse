package skills

import (
	"fmt"
	"slices"
	"unicode/utf8"
)

const (
	aboutLimit    = 1024
	bytesPerToken = 4
	listedLine    = "- %s: %s (file: r0/%s/%s)\n"
)

type Choice struct {
	Skill
	On     bool
	Tokens int64
}

func (f Found) Choose(off []string) []Choice {
	taken := map[string]bool{}
	choices := make([]Choice, 0, len(f.Skills))
	for _, skill := range f.Skills {
		if skill.Reason == "" && (f.known[skill.Name] || taken[skill.Name]) {
			skill.Reason = Taken
		}
		isOn := skill.Reason == "" && !slices.Contains(off, skill.ID)
		if isOn {
			taken[skill.Name] = true
		}
		choices = append(choices, Choice{Skill: skill, On: isOn, Tokens: skill.tokens()})
	}
	return choices
}

func (s *Skill) tokens() int64 {
	line := fmt.Sprintf(listedLine, s.Name, Shortened(s.About, aboutLimit), s.ID, fileName)
	return int64((len(line) + bytesPerToken - 1) / bytesPerToken)
}

func Shortened(text string, longest int) string {
	if utf8.RuneCountInString(text) <= longest {
		return text
	}
	return string([]rune(text)[:longest-1]) + "…"
}

func Folders(choices []Choice) []string {
	var folders []string
	for _, choice := range choices {
		if choice.On {
			folders = append(folders, choice.folder)
		}
	}
	return folders
}
