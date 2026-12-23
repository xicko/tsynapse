import { Button } from '@tsynapse/ui';
import type { AgentApproval, AgentSession } from '@tsynapse/api';
import { Text, XStack, YStack } from 'tamagui';

import { clockTime } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import { BottomBar } from '../bottom-bar';
import { Notice } from '../notice';
import { goOnToApproval, returnToSession } from '../open-agent';
import { AskAgain, stoppedUnanswered } from '../sessions/ask-again';
import { PlainText } from '../text/plain-text-view';
import { useDeviceName } from '../use-computers';

import { useWaitingApprovals } from './approval-queries';

function outcomeOf({ status, decidedBy, forSession }: AgentApproval, device: string): string {
  if (status === 'expired') return 'Nobody answered in time, which is a no';
  if (!decidedBy) return 'Closed without an answer';
  if (status !== 'allowed') return `Denied from ${device}`;
  return `Allowed ${forSession ? 'for this session ' : ''}from ${device}`;
}

type OutcomeBarProps = {
  readonly approval: AgentApproval;
  readonly session: AgentSession;
  readonly tooLate: string | undefined;
};

export function OutcomeBar({ approval, session, tooLate }: OutcomeBarProps) {
  const device = useDeviceName(approval.decidedBy);
  const now = useNow();
  const waiting = useWaitingApprovals().data?.filter(({ id }) => id !== approval.id) ?? [];
  const [next] = waiting;
  const showReason = approval.reason && approval.status !== 'expired';
  return (
    <BottomBar>
      {tooLate ? <Notice title="Your answer did not count" message={tooLate} /> : null}
      <YStack role="status" gap="$1">
        <Text fontWeight="600">{outcomeOf(approval, device)}</Text>
        {showReason ? (
          <PlainText fontSize="$2" color="$textMuted">
            {approval.reason ?? ''}
          </PlainText>
        ) : null}
        {approval.decidedAt ? (
          <Text fontSize="$2" color="$textMuted">
            {`At ${clockTime(approval.decidedAt, now)}`}
          </Text>
        ) : null}
      </YStack>
      {approval.status === 'expired' && stoppedUnanswered(session) === approval.tool ? (
        <AskAgain session={session} onAsked={() => returnToSession(session.id)} />
      ) : null}
      {next ? (
        <XStack>
          <Button onPress={() => goOnToApproval(next.id)}>
            {waiting.length > 1 ? `Next request (${waiting.length} wait)` : 'Next request'}
          </Button>
        </XStack>
      ) : null}
    </BottomBar>
  );
}
