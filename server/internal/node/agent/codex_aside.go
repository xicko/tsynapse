package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strconv"
)

const (
	codexAsideTurn   = 4
	codexAnswerOnly  = "Answer with the text only."
	codexLeastEffort = "low"
)

var (
	codexSmall    = regexp.MustCompile(`(?:^|[-.])(?:nano|mini|luna)(?:$|[-.])`)
	codexHarmless = []string{"userMessage", "agentMessage", "reasoning"}
)

func (codex) answer(ctx context.Context, wanted aside) (answer string, err error) {
	begun := visit{program: wanted.program, folder: wanted.folder, patience: asidePatience}
	err = visitCodex(ctx, begun, map[string]bool{"experimentalApi": true}, func(asked probe) error {
		var offers struct {
			Data []codexModel `json:"data"`
		}
		if err := asked.call(2, "model/list", map[string]any{"limit": modelLimit}, &offers); err != nil {
			return fmt.Errorf("list the models of codex: %w", err)
		}
		model := smallestOf(offers.Data)
		var opened struct {
			IsIsolated bool `json:"isolatedDynamicTools"`
			Thread     struct {
				ID string `json:"id"`
			} `json:"thread"`
		}
		params := map[string]any{
			"cwd": wanted.folder, "ephemeral": true, "approvalPolicy": "never", "sandbox": "read-only",
			"isolatedDynamicTools": true, "environments": []string{}, "dynamicTools": []string{},
			"baseInstructions": wanted.instructions, "developerInstructions": codexAnswerOnly, "config": asked.distrust.settings(),
		}
		if model.Model != "" {
			params["model"] = model.Model
		}
		if err := asked.call(3, "thread/start", params, &opened); err != nil {
			return fmt.Errorf("begin with codex: %w", err)
		}
		if !opened.IsIsolated || opened.Thread.ID == "" {
			return errTooOld
		}
		turn := map[string]any{"threadId": opened.Thread.ID, "input": []map[string]any{{"type": "text", "text": wanted.text}}}
		if slices.Contains(model.efforts(), codexLeastEffort) {
			turn["effort"] = codexLeastEffort
		}
		if err := asked.write.Encode(map[string]any{"id": codexAsideTurn, "method": "turn/start", "params": turn}); err != nil {
			return fmt.Errorf("ask codex: %w", err)
		}
		answer, err = asked.codexAnswer()
		return err
	})
	return answer, err
}

func smallestOf(offers []codexModel) codexModel {
	var usual codexModel
	for _, offer := range offers {
		switch {
		case offer.Hidden || !modelPattern.MatchString(offer.Model):
		case codexSmall.MatchString(offer.Model):
			return offer
		case offer.IsDefault:
			usual = offer
		}
	}
	return usual
}

func (p probe) codexAnswer() (string, error) {
	answer := ""
	for p.lines.Scan() {
		var message codexMessage
		if json.Unmarshal(p.lines.Bytes(), &message) != nil {
			continue
		}
		if message.Method == "" && message.Error != nil && string(message.ID) == strconv.Itoa(codexAsideTurn) {
			return "", errUnanswered
		}
		var told struct {
			Item struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"item"`
			Turn codexTurn `json:"turn"`
		}
		if message.Method == "" || json.Unmarshal(message.Params, &told) != nil {
			continue
		}
		switch message.Method {
		case "item/started", "item/completed":
			if !slices.Contains(codexHarmless, told.Item.Type) {
				return "", errHasTools
			}
			if told.Item.Type == "agentMessage" && message.Method == "item/completed" {
				answer = told.Item.Text
			}
		case "turn/completed":
			if told.Turn.Status != "completed" {
				return "", errUnanswered
			}
			return answer, nil
		}
	}
	return "", errUnanswered
}
