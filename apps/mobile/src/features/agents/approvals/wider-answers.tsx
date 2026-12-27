import { t } from '@lingui/core/macro';
import { Button } from '@tsynapse/ui';
import { XStack } from 'tamagui';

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
        <Button
          key={mayAllow ? 'allow for session' : 'allow for session later'}
          look="outline"
          disabled={isPending || !mayAllow}
          onPress={onSession}
        >
          {t`Allow for this session`}
        </Button>
      ) : null}
      {onAlways ? (
        <Button
          key={mayAllow ? 'always' : 'always later'}
          look="outline"
          disabled={isPending || !mayAllow}
          onPress={onAlways}
        >
          {t`Always…`}
        </Button>
      ) : null}
    </XStack>
  );
}
