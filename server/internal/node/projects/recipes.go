package projects

import (
	"os"
	"regexp"
	"slices"
	"strings"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

var (
	header    = regexp.MustCompile(`^@?([A-Za-z0-9][^:=#"'$%()]*?)[ \t]*::?(?:[^:=]|$)`)
	attribute = regexp.MustCompile(`^\[.*\b(?:private|confirm)\b.*\]`)
	loneName  = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,79}$`)
)

type recipe struct {
	name  string
	steps []string
}

func targets(root *os.Root) group {
	content := strings.ReplaceAll(textOf(root, "GNUmakefile", "makefile", "Makefile"), "\\\n", " ")
	var phony []string
	for line := range strings.Lines(content) {
		if names, isPhony := strings.CutPrefix(line, ".PHONY:"); isPhony {
			phony = append(phony, strings.Fields(names)...)
		}
	}
	return tasksOf("make", recipesIn(content, true), func(one recipe) bool { return len(phony) == 0 || slices.Contains(phony, one.name) })
}

func recipes(root *os.Root) group {
	found := recipesIn(textOf(root, "justfile", "Justfile", ".justfile"), false)
	return tasksOf("just", found, func(recipe) bool { return true })
}

func textOf(root *os.Root, names ...string) string {
	return strings.ReplaceAll(string(firstOf(root, names...)), "\r\n", "\n")
}

func tasksOf(program string, found []recipe, isWanted func(recipe) bool) group {
	tasks := group{program: program}
	for _, one := range found {
		if loneName.MatchString(one.name) && isWanted(one) {
			tasks.tasks = append(tasks.tasks, nodelink.ProjectTask{Name: one.name, Line: program + " " + one.name, Does: told(strings.Join(one.steps, "; "))})
		}
	}
	return tasks
}

func recipesIn(content string, several bool) []recipe {
	var found []recipe
	place := map[string]int{}
	var open []int
	isHidden := false
	for line := range strings.Lines(content) {
		line = strings.TrimSuffix(line, "\n")
		step := strings.TrimLeft(strings.TrimSpace(line), "@-")
		switch match := header.FindStringSubmatch(line); {
		case step == "" || strings.HasPrefix(step, "#"):
		case line[0] == ' ' || line[0] == '\t':
			for _, index := range open {
				found[index].steps = append(found[index].steps, step)
			}
		case attribute.MatchString(line):
			isHidden, open = true, nil
		case line[0] == '[':
		case match == nil || isHidden:
			isHidden, open = false, nil
		default:
			open = nil
			names := strings.Fields(match[1])
			if len(names) > 1 && !several {
				continue
			}
			for _, name := range names {
				index, isKnown := place[name]
				if !isKnown {
					index = len(found)
					place[name] = index
					found = append(found, recipe{name: name})
				}
				open = append(open, index)
			}
		}
	}
	return found
}
