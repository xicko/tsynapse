package agent

import (
	"context"
	"encoding/json"
	"errors"
	"os"
)

func (claude) takesSkills() bool {
	return false
}

func (codex) takesSkills() bool {
	return true
}

type codexSkillFolders struct {
	Folders []string `json:"extraRoots"`
}

func codexTakesSkills(ctx context.Context, program string) (bool, error) {
	err := askCodex(ctx, program, os.TempDir(), giveSkills, codexSkillFolders{Folders: []string{}}, &struct{}{})
	if errors.Is(err, errCodexRefused) {
		return false, nil
	}
	return err == nil, err
}

func (c *codexConversation) takeSkills(then func()) {
	if len(c.run.skills.folders) == 0 {
		then()
		return
	}
	c.call(giveSkills, codexSkillFolders{Folders: c.run.skills.folders}, func(_ json.RawMessage, failure error) {
		if failure != nil {
			c.run.skills.refused()
		}
		then()
	})
}
