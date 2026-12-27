import { t } from '@lingui/core/macro';
import { Button, Spoken, StateRing, Text } from '@tsynapse/ui';
import type { AgentApproval, AgentSession } from '@tsynapse/api';
import { XStack, YStack } from 'tamagui';

import { Notice } from '@/components/notice';
import { PlainText } from '@/components/plain-text-view';
import { clockTime } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import { goOnToApproval, returnToSession } from '../open-agent';
import { AskAgain, stoppedUnanswered } from '../sessions/ask-again';
import { useDeviceName } from '../use-computers';

import { useWaitingApprovals } from './approval-queries';
import { outcomeOf, signOfOutcome } from './decided';

type OutcomeBarProps = {
  readonly approval: AgentApproval;
  readonly session: AgentSession;
  readonly tooLate: string | undefined;
  readonly isNew: boolean;
};

export function OutcomeBar({ approval, session, tooLate, isNew }: OutcomeBarProps) {
  const device = useDeviceName(approval.decidedBy);
  const now = useNow();
  const waiting = useWaitingApprovals().data?.filter(({ id }) => id !== approval.id) ?? [];
  const [next] = waiting;
  const showReason = approval.reason && approval.status !== 'expired';
  return (
    <YStack gap="$2">
      {tooLate ? <Notice title={t`Your answer did not count`} message={tooLate} /> : null}
      <Spoken role="status" gap="$1">
        <XStack items="center" gap="$2">
          <StateRing {...signOfOutcome(approval)} draws={isNew} />
          <Text shrink={1} fontWeight="600">
            {outcomeOf(approval, device)}
          </Text>
        </XStack>
        {showReason ? (
          <PlainText fontSize="$2" color="$textMuted">
            {approval.reason ?? ''}
          </PlainText>
        ) : null}
        {approval.decidedAt ? (
          <Text fontSize="$2" color="$textMuted">
            {t`At ${{ time: clockTime(approval.decidedAt, now) }}`}
          </Text>
        ) : null}
      </Spoken>
      {approval.status === 'expired' && stoppedUnanswered(session) === approval.tool ? (
        <AskAgain session={session} onAsked={() => returnToSession(session.id)} />
      ) : null}
      {next ? (
        <XStack>
          <Button onPress={() => goOnToApproval(next.id)}>
            {waiting.length > 1
              ? t`Next request (${{ count: waiting.length }} wait)`
              : t`Next request`}
          </Button>
        </XStack>
      ) : null}
    </YStack>
  );
}
