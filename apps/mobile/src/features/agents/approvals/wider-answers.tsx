import { t } from '@lingui/core/macro';
import { XStack } from 'tamagui';

import { AnswerButton } from '@/components/answer-button';

type WiderAnswersProps = {
  readonly mayAllow: boolean;
  readonly isPending: boolean;
  readonly onSession: (() => void) | undefined;
  readonly onAlways: (() => void) | undefined;
};

export function WiderAnswers({ mayAllow, isPending, onSession, onAlways }: WiderAnswersProps) {
  return (
    <XStack shrink={1} flexWrap="wrap" justify="flex-end" gap="$2" ml="auto">
      {onSession ? (
        <AnswerButton
          key={mayAllow ? 'allow for session' : 'allow for session later'}
          look="soft"
          disabled={isPending || !mayAllow}
          onPress={onSession}
        >
          {t`Allow for this session`}
        </AnswerButton>
      ) : null}
      {onAlways ? (
        <AnswerButton
          key={mayAllow ? 'always' : 'always later'}
          look="soft"
          disabled={isPending || !mayAllow}
          onPress={onAlways}
        >
          {t`Always…`}
        </AnswerButton>
      ) : null}
    </XStack>
  );
}
