import type { AgentApproval } from '@tsynapse/api';
import { Undo2 } from '@tamagui/lucide-icons';
import { Button, StateRing, Text } from '@tsynapse/ui';
import { XStack, YStack } from 'tamagui';

import { Notice } from '@/components/notice';
import { failureMessage } from '@/hub/failure';
import { clockTime } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import { PlainText } from '../text/plain-text-view';

import { useTakeBackAnswer, wasAnsweredBefore } from './approval-queries';
import { keptAnswerName } from './decided';

type KeptBarProps = {
  readonly approval: AgentApproval;
  readonly computer: string;
  readonly tooLate: string | undefined;
  readonly onTakeBack: () => void;
};

export function KeptBar({ approval, computer, tooLate, onTakeBack }: KeptBarProps) {
  const now = useNow();
  const { mutate, isPending, error } = useTakeBackAnswer(approval.id);
  const { reason, forSession } = approval.keptAnswer ?? {};
  const takeBack = () => {
    onTakeBack();
    mutate();
  };
  return (
    <YStack gap="$2">
      {tooLate ? <Notice title="Your answer did not count" message={tooLate} /> : null}
      {error && !wasAnsweredBefore(error) ? (
        <Notice tone="error" title="It was not taken back" message={failureMessage(error)} />
      ) : null}
      <YStack role="status" gap="$1">
        <XStack items="center" gap="$2">
          <StateRing state="waiting" />
          <Text shrink={1} fontWeight="600">
            {`${keptAnswerName(approval)} goes out when ${computer} is back`}
          </Text>
        </XStack>
        {reason ? (
          <PlainText fontSize="$2" color="$textMuted">
            {reason}
          </PlainText>
        ) : null}
        <Text fontSize="$2" color="$textMuted">
          {`It counts until ${clockTime(approval.expiresAt, now)}${forSession ? ', and then for this session' : ''}.`}
        </Text>
      </YStack>
      <XStack>
        <Button look="outline" icon={Undo2} busy={isPending} onPress={takeBack}>
          Take it back
        </Button>
      </XStack>
    </YStack>
  );
}
