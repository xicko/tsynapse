import { Button } from '@tsynapse/ui';
import type { AgentApproval } from '@tsynapse/api';
import { router } from 'expo-router';
import { Text, XStack, YStack } from 'tamagui';

import { approvalHref } from '../agent-routes';
import { clockTime } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import { BottomBar } from '../bottom-bar';
import { Notice } from '../notice';
import { PlainText } from '../text/plain-text-view';
import { useDeviceName } from '../use-computers';

import { useWaitingApprovals } from './approval-queries';

function outcomeOf({ status, decidedBy }: AgentApproval, device: string): string {
  if (status === 'expired') return 'Nobody answered in time, so the agent got a no';
  if (!decidedBy) return 'Closed without an answer';
  return `${status === 'allowed' ? 'Allowed' : 'Denied'} from ${device}`;
}

type OutcomeBarProps = {
  readonly approval: AgentApproval;
  readonly tooLate: string | undefined;
};

export function OutcomeBar({ approval, tooLate }: OutcomeBarProps) {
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
      {next ? (
        <XStack>
          <Button onPress={() => router.replace(approvalHref(next.id))}>
            {waiting.length > 1 ? `Next request (${waiting.length} wait)` : 'Next request'}
          </Button>
        </XStack>
      ) : null}
    </BottomBar>
  );
}
