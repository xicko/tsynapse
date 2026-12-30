import { useMutationState } from '@tanstack/react-query';
import type { AgentApproval } from '@tsynapse/api';
import { hasLargeLetters, Reveal, Swap, useAwake } from '@tsynapse/ui';
import { useEffect, useState } from 'react';
import { YStack } from 'tamagui';

import { agentKeys } from '../keys';
import { useIsLow } from '../room-for-field';
import { useSession } from '../sessions/session-queries';

import { AnswerCard } from './answer-card';
import { useApproval, wasAnsweredBefore } from './approval-queries';
import { kindOf } from './asked-kind';
import { AskedLine } from './asked-line';
import { FailedAnswer } from './failed-answer';

const readFor = 1_200;
const refusalReadFor = 6_000;
const unseenFor = 10_000;
const foldsFor = 400;

type CardProps = {
  readonly asked: AgentApproval;
  readonly waits: boolean;
  readonly inSession: string;
  readonly onGone: (id: string) => void;
};

function useTooLate(approvalId: string) {
  const errors = useMutationState({
    filters: { mutationKey: agentKeys.decide(approvalId), exact: true },
    select: ({ state }) => state.error,
  });
  const last = errors.at(-1);
  return wasAnsweredBefore(last) ? last : undefined;
}

function Card({ asked, waits, inSession, onGone }: CardProps) {
  const { data = asked, isError } = useApproval(asked.id, !waits);
  const { data: session } = useSession(asked.sessionId);
  const isAwake = useAwake();
  const hidesAnswers = useIsLow() && hasLargeLetters();
  const [isOver, setIsOver] = useState(false);
  const approval = waits ? asked : data;
  const isSettled = approval.status !== 'pending';
  const tooLate = useTooLate(asked.id);
  const readTime = tooLate ? refusalReadFor : readFor;
  const mayLeave = isAwake && (isError || isSettled);

  useEffect(() => {
    if (waits) return undefined;
    const timer = setTimeout(() => setIsOver(true), mayLeave ? readTime : unseenFor);
    return () => clearTimeout(timer);
  }, [waits, mayLeave, readTime]);

  useEffect(() => {
    if (!isOver) return undefined;
    const timer = setTimeout(() => onGone(asked.id), foldsFor);
    return () => clearTimeout(timer);
  }, [isOver, onGone, asked.id]);

  const canAnswer = kindOf(approval) === 'permission' && !approval.keptAnswer && !hidesAnswers;
  const isHere = session !== undefined && canAnswer;
  const isElsewhere = asked.sessionId !== inSession || asked.helper !== undefined;
  return (
    <Reveal open={!isOver}>
      <YStack gap="$2" pointerEvents={waits ? 'auto' : 'none'} aria-live={waits ? 'off' : 'polite'}>
        {isSettled || approval.keptAnswer ? <FailedAnswer error={tooLate} /> : null}
        <Swap at={isHere ? 'here' : 'page'} quick>
          {isHere ? (
            <AnswerCard approval={approval} session={session} isElsewhere={isElsewhere} />
          ) : (
            <AskedLine approval={approval} isClosed={!waits} />
          )}
        </Swap>
      </YStack>
    </Reveal>
  );
}

type WaitingCardProps = {
  readonly approval: AgentApproval | undefined;
  readonly inSession: string;
};

export function WaitingCard({ approval, inSession }: WaitingCardProps) {
  const [cards, setCards] = useState<readonly AgentApproval[]>(approval ? [approval] : []);
  if (approval && !cards.includes(approval)) {
    setCards([...cards.filter(({ id }) => id !== approval.id), approval]);
  }
  const [forget] = useState(
    () => (gone: string) => setCards((before) => before.filter(({ id }) => id !== gone)),
  );
  return cards.map((card) => (
    <Card
      key={card.id}
      asked={card}
      waits={card.id === approval?.id}
      inSession={inSession}
      onGone={forget}
    />
  ));
}
