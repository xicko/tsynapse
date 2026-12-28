import { Section, Text } from '@tsynapse/ui';
import { XStack, YStack } from 'tamagui';

import { CommandToCopy } from '@/components/copy-button';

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
      </YStack>
      {command ? <CommandToCopy command={command} /> : null}
    </Section>
  );
}
