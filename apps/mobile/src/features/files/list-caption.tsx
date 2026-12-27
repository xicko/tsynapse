import { t } from '@lingui/core/macro';
import { Button, Text } from '@tsynapse/ui';
import { XStack } from 'tamagui';

type ListCaptionProps = {
  readonly text: string;
  readonly clearLabel: string;
  readonly busy?: boolean;
  readonly onClear: () => void;
};

export function ListCaption({ text, clearLabel, busy = false, onClear }: ListCaptionProps) {
  return (
    <XStack items="center" justify="space-between" gap="$3" pb="$2">
      <Text flex={1} px="$1" fontSize="$2" color="$textMuted">
        {text}
      </Text>
      <Button
        look="outline"
        aria-label={clearLabel}
        busy={busy}
        onPress={onClear}
      >{t`Clear all`}</Button>
    </XStack>
  );
}
