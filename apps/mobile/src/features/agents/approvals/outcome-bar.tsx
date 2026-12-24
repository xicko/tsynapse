import { Button } from '@tsynapse/ui';
import type { AgentApproval, AgentSession } from '@tsynapse/api';
import { Text, XStack, YStack } from 'tamagui';

import { clockTime } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import { Notice } from '../notice';
import { goOnToApproval, returnToSession } from '../open-agent';
import { AskAgain, stoppedUnanswered } from '../sessions/ask-again';
import { PlainText } from '../text/plain-text-view';
import { useDeviceName } from '../use-computers';

import { useWaitingApprovals } from './approval-queries';
import { kindOf } from './asked-kind';

const expiredTexts = {
  permission: 'Nobody answered in time, which is a no',
  question: 'Nobody answered in time',
  plan: 'Nobody answered in time, so nothing was changed',
} as const;

function decisionOf(approval: AgentApproval): string {
  const { status, reason, forSession } = approval;
  const isYes = status === 'allowed';
  switch (kindOf(approval)) {
    case 'question':
      return isYes ? 'Answered' : 'Left to the agent';
    case 'plan':
      if (isYes) return 'Approved';
      return reason ? 'A change was asked for' : 'Rejected';
    case 'permission':
      if (!isYes) return 'Denied';
      return forSession ? 'Allowed for this session' : 'Allowed';
  }
}

function outcomeOf(approval: AgentApproval, device: string): string {
  if (approval.status === 'expired') return expiredTexts[kindOf(approval)];
  if (!approval.decidedBy) return 'Closed without an answer';
  return `${decisionOf(approval)} from ${device}`;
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
    <YStack gap="$2">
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
    </YStack>
  );
}
