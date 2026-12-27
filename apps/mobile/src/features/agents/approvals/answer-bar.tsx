import type { AgentApproval } from '@tsynapse/api';
import { ArrowUp } from '@tamagui/lucide-icons';
import { Button, FadeIn, scale, Text } from '@tsynapse/ui';
import { View, XStack, YStack } from 'tamagui';

import type { useDecide } from './approval-queries';
import { FailedAnswer } from './failed-answer';
import { TimeLeft } from './time-left';

const buttonWidth = scale.size[12];
const barHeight = scale.size.true;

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
      <XStack items="center" justify="space-between" gap="$3" minH={barHeight}>
        <Button
          width={buttonWidth}
          px="$2"
          disabled={isPending}
          busy={sending === 'deny'}
          onPress={onLeave}
        >
          Let it decide
        </Button>
        <TimeLeft until={approval.expiresAt} flex={1} text="center" />
        <View width={buttonWidth}>
          {hasSend ? (
            <FadeIn>
              <Button
                look="primary"
                icon={ArrowUp}
                disabled={isPending || !canSend}
                busy={sending === 'allow'}
                onPress={onSend}
              >
                Send
              </Button>
            </FadeIn>
          ) : null}
        </View>
      </XStack>
    </YStack>
  );
}
