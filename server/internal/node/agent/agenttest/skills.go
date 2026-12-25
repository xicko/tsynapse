//go:build darwin || linux

package agenttest

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const (
	giveSkills          = "skills/extraRoots/set"
	skillFile           = "SKILL.md"
	withoutSkillsSuffix = ".withoutskills"
	noSkills            = "no skills"
)

func (c *Computer) Skill(name string, fields ...string) string {
	c.t.Helper()
	folder := filepath.Join(c.Home, ".claude", "skills", name)
	if len(fields) == 0 {
		fields = []string{"description: About " + name}
	}
	Write(c.t, filepath.Join(folder, skillFile), "---\n"+strings.Join(fields, "\n")+"\n---\n\nDo it.\n")
	return folder
}

func (c *Computer) MakeCodexOlder() {
	c.t.Helper()
	Write(c.t, filepath.Join(c.Programs, "codex"+withoutSkillsSuffix), "")
}

func (c *fakeCodex) takeSkills(frame codexFrame) {
	folder, name := filepath.Split(os.Args[0])
	if _, err := fs.Stat(os.DirFS(folder), name+withoutSkillsSuffix); err == nil {
		c.emit(codexRefusal(frame.ID, "Invalid request: unknown variant `"+giveSkills+"`"))
		return
	}
	if c.threadID != "" {
		c.emit(codexRefusal(frame.ID, "the thread is open already"))
		return
	}
	var params struct {
		Folders []string `json:"extraRoots"`
	}
	must(json.Unmarshal(frame.Params, &params))
	c.shelves = params.Folders
	c.emit(map[string]any{"id": frame.ID, "result": map[string]any{}})
}

func (c *fakeCodex) shelved() []string {
	var names []string
	for _, shelf := range c.shelves {
		if holdsSkill(shelf) {
			names = append(names, filepath.Base(shelf))
			continue
		}
		entries, err := os.ReadDir(shelf)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			must(err)
		}
		for _, entry := range entries {
			if holdsSkill(filepath.Join(shelf, entry.Name())) {
				names = append(names, entry.Name())
			}
		}
	}
	slices.Sort(names)
	return names
}

func holdsSkill(folder string) bool {
	_, err := os.Stat(filepath.Join(folder, skillFile))
	return err == nil
}

func reciteSkills(actor actor) {
	names := noSkills
	if codex, isCodex := actor.(*fakeCodex); isCodex && len(codex.shelved()) > 0 {
		names = strings.Join(codex.shelved(), " ")
	}
	actor.tell(names)
}
