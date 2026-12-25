package tmux

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"
)

const (
	renewals     = 24
	turnNote     = "@turn"
	endCheck     = 2 * time.Second
	collectEnded = "run-shell -b :"
)

func (k *Keeper) endWithoutNode(ctx context.Context, name string) error {
	turn, target := strconv.FormatInt(time.Now().UnixNano(), 10), exactly(name)
	isLastTurn := fmt.Sprintf("#{==:#{%s},%s}", turnNote, turn)
	program, arguments, err := k.server.command(ctx, "if-shell", "-F", "-t", target, isLastTurn, "kill-session -t "+target)
	if err != nil {
		return err
	}
	words := []string{quoted(program)}
	for _, argument := range arguments[1:] {
		words = append(words, quoted(argument))
	}
	ending := strings.ReplaceAll(strings.Join(words, " "), "#", "##") + " >/dev/null 2>&1 || :"
	delay := strconv.Itoa(int(k.guard.Seconds()))
	if _, err := k.server.run(ctx, "set-option", "-t", target, turnNote, turn, ";", "run-shell", "-b", "-d", delay, ending); err != nil {
		return fmt.Errorf("let tmux end a shell without a node: %w", err)
	}
	return nil
}

func (s *KeptShell) watch() {
	guard, end := time.NewTicker(s.keeper.guard/renewals), time.NewTicker(endCheck)
	defer guard.Stop()
	defer end.Stop()
	_ = s.keeper.endWithoutNode(context.Background(), s.name)
	for {
		select {
		case <-guard.C:
			_ = s.keeper.endWithoutNode(context.Background(), s.name)
		case <-end.C:
			if hasEnded(s.leader) {
				s.tell(collectEnded)
			}
		case <-s.over:
			return
		}
	}
}
