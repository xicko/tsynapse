import { t } from '@lingui/core/macro';
import type { AgentApproval } from '@tsynapse/api';
import { Undo2 } from '@tamagui/lucide-icons';
import { Button, Spoken, StateRing, Text } from '@tsynapse/ui';
import { XStack, YStack } from 'tamagui';

import { Notice } from '@/components/notice';
import { failureMessage } from '@/hub/failure';
import { clockTime } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import { PlainText } from '../text/plain-text-view';

import { useTakeBackAnswer, wasAnsweredBefore } from './approval-queries';
import { keptAnswerOf } from './kept-answer';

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
  const until = clockTime(approval.expiresAt, now);
  const takeBack = () => {
    onTakeBack();
    mutate();
  };
  return (
    <YStack gap="$2">
      {tooLate ? <Notice title={t`Your answer did not count`} message={tooLate} /> : null}
      {error && !wasAnsweredBefore(error) ? (
        <Notice tone="error" title={t`It was not taken back`} message={failureMessage(error)} />
      ) : null}
      <Spoken role="status" gap="$1">
        <XStack items="center" gap="$2">
          <StateRing state="waiting" />
          <Text shrink={1} fontWeight="600">
            {keptAnswerOf(approval).goesOut(computer)}
          </Text>
        </XStack>
        {reason ? (
          <PlainText fontSize="$2" color="$textMuted">
            {reason}
          </PlainText>
        ) : null}
        <Text fontSize="$2" color="$textMuted">
          {forSession
            ? t`It counts until ${until}, and then for this session.`
            : t`It counts until ${until}.`}
        </Text>
      </Spoken>
      <XStack>
        <Button look="outline" icon={Undo2} busy={isPending} onPress={takeBack}>
          {t`Take it back`}
        </Button>
      </XStack>
    </YStack>
  );
}
