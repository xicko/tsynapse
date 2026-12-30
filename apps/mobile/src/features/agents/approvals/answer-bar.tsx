import { t } from '@lingui/core/macro';
import type { AgentApproval } from '@tsynapse/api';
import { ArrowUp } from '@tamagui/lucide-icons';
import { Button, FadeIn, Text } from '@tsynapse/ui';
import { YStack } from 'tamagui';

import { AnswerRow } from './answer-row';
import type { useDecide } from './approval-queries';
import { FailedAnswer } from './failed-answer';

type AnswerBarProps = {
  readonly approval: AgentApproval;
  readonly decide: ReturnType<typeof useDecide>;
  readonly note: string | undefined;
  readonly canSend: boolean;
  readonly hasSend: boolean;
  readonly onSend: () => void;
  readonly onLeave: () => void;
};

export function AnswerBar({
  approval,
  decide,
  note,
  canSend,
  hasSend,
  onSend,
  onLeave,
}: AnswerBarProps) {
  const { isPending, variables, error } = decide;
  const sending = isPending ? variables?.decision : undefined;
  return (
    <YStack gap="$2">
      <FailedAnswer error={error} />
      {note ? (
        <Text fontSize="$2" color="$color">
          {note}
        </Text>
      ) : null}
      <AnswerRow
        until={approval.expiresAt}
        first={
          <Button
            look="outline"
            px="$2"
            disabled={isPending}
            busy={sending === 'deny'}
            onPress={onLeave}
          >
            {t`Let it decide`}
          </Button>
        }
        second={
          hasSend ? (
            <FadeIn>
              <Button
                look="primary"
                icon={ArrowUp}
                disabled={isPending || !canSend}
                busy={sending === 'allow'}
                onPress={onSend}
              >
                {t`Send`}
              </Button>
            </FadeIn>
          ) : null
        }
      />
    </YStack>
  );
}
