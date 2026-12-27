import { t } from '@lingui/core/macro';
import { Button, endGoesBelow, Text, textBeforeAnEnd } from '@tsynapse/ui';
import { XStack } from 'tamagui';

type ListCaptionProps = {
  readonly text: string;
  readonly clearLabel: string;
  readonly busy?: boolean;
  readonly onClear: () => void;
};

export function ListCaption({ text, clearLabel, busy = false, onClear }: ListCaptionProps) {
  return (
    <XStack {...endGoesBelow} items="center" columnGap="$3" pb="$2">
      <Text {...textBeforeAnEnd()} px="$1" fontSize="$2" color="$textMuted">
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
