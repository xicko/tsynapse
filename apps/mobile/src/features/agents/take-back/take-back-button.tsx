import type { AgentSession, AgentTurn } from '@tsynapse/api';
import { Button, Text } from '@tsynapse/ui';

import type { Range } from '../changes/ranges';

import { openTakeBack } from './take-back-sheet';
import { nextStep, wholeStep, whyNot, wordsFor, worksApart } from './take-back-text';

type TakeBackProps = {
  readonly session: AgentSession;
  readonly computer: string;
  readonly turns: readonly AgentTurn[];
  readonly inWorktree: boolean;
  readonly range: Range;
};

export function TakeBackButton({ session, computer, turns, inWorktree, range }: TakeBackProps) {
  if (!worksApart(session, inWorktree)) return null;
  const steps = [nextStep(session, turns, range), wholeStep(session, turns, range)];
  return steps
    .filter((step) => step !== undefined)
    .map((step) => (
      <Button
        key={step.whole ? 'whole' : 'turn'}
        look="outline"
        aria-haspopup="dialog"
        onPress={() => openTakeBack({ sessionId: session.id, computer, step })}
      >
        {wordsFor(step).title}
      </Button>
    ));
}

type WhyNotProps = Omit<TakeBackProps, 'computer'>;

export function WhyNotTakenBack({ session, turns, inWorktree, range }: WhyNotProps) {
  const isAsked = range.name === 'turn' && nextStep(session, turns, range) !== undefined;
  if (!isAsked || worksApart(session, inWorktree) || session.worktree?.removed) return null;
  return (
    <Text fontSize="$2" color="$textMuted">
      {whyNot}
    </Text>
  );
}
