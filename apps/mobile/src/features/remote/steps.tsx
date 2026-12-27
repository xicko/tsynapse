import { t } from '@lingui/core/macro';
import { Section, Text } from '@tsynapse/ui';
import { XStack, YStack } from 'tamagui';

import { CopyButton } from '@/features/devices/copy-button';

export type Way = {
  readonly title: string;
  readonly steps: readonly string[];
  readonly command?: string;
};

export function Steps({ title, steps, command }: Way) {
  return (
    <Section label={title}>
      <YStack gap="$2" px="$1">
        {steps.map((step, index) => (
          <XStack key={step} gap="$2">
            <Text minW="$5" color="$textMuted">{`${index + 1}.`}</Text>
            <Text flex={1}>{step}</Text>
          </XStack>
        ))}
        {command ? (
          <XStack items="center" gap="$2" pl="$3" rounded="$3" bg="$field">
            <Text flex={1} select="text" fontSize="$2">
              {command}
            </Text>
            <CopyButton iconOnly label={t`Copy the command`} text={command} />
          </XStack>
        ) : null}
      </YStack>
    </Section>
  );
}
