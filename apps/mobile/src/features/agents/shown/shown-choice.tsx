import { t } from '@lingui/core/macro';
import { Text } from '@tsynapse/ui';
import { Segments } from '@tsynapse/ui/choices/segments';
import { YStack } from 'tamagui';

import { useShownWorkStore, workChoices } from './shown-work';

const label = t`Shown in the conversation`;

export function ShownChoice() {
  const shown = useShownWorkStore((state) => state.shown);
  const show = useShownWorkStore((state) => state.show);
  return (
    <YStack gap="$1.5" pt="$1" pb="$3">
      <Text aria-hidden fontSize="$2" color="$textMuted">
        {label}
      </Text>
      <Segments label={label} choices={workChoices} selected={shown} onSelect={show} />
    </YStack>
  );
}
