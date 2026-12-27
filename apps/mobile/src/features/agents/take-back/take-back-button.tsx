import type { AgentSession, AgentTurn } from '@tsynapse/api';
import { Button } from '@tsynapse/ui';
import { Text } from 'tamagui';

import type { Range } from '../changes/ranges';

import { openTakeBack } from './take-back-sheet';
import { hasOwnWorktree, nextStep, whyNot, wordsFor } from './take-back-text';

type TakeBackProps = {
  readonly session: AgentSession;
  readonly computer: string;
  readonly turns: readonly AgentTurn[];
  readonly range: Range;
};

export function TakeBackButton({ session, computer, turns, range }: TakeBackProps) {
  const step = hasOwnWorktree(session) ? nextStep(session, turns, range) : undefined;
  if (!step) return null;
  return (
    <Button
      look="outline"
      aria-haspopup="dialog"
      onPress={() => openTakeBack({ sessionId: session.id, computer, step })}
    >
      {wordsFor(step).title}
    </Button>
  );
}

export function WhyNotTakenBack({ session, turns, range }: Omit<TakeBackProps, 'computer'>) {
  const isAsked = range.name === 'turn' && nextStep(session, turns, range) !== undefined;
  if (!isAsked || hasOwnWorktree(session) || session.worktree?.removed) return null;
  return (
    <Text fontSize="$2" color="$textMuted">
      {whyNot}
    </Text>
  );
}
