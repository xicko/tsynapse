import type { ReactNode } from 'react';
import { Separator, Text, XStack, YStack } from 'tamagui';

import { CopyButton } from './copy-button';

type FactSectionProps = {
  readonly title: string;
  readonly children: ReactNode;
};

export function FactSection({ title, children }: FactSectionProps) {
  return (
    <YStack gap="$2">
      <Text role="heading" fontSize="$3" fontWeight="700" letterSpacing={1} color="$color10">
        {title.toUpperCase()}
      </Text>
      <Separator />
      <YStack gap="$1">{children}</YStack>
    </YStack>
  );
}

type FactRowProps = {
  readonly label: string;
  readonly value: string | undefined;
  readonly canCopy?: boolean;
};

export function FactRow({ label, value, canCopy = false }: FactRowProps) {
  return (
    <XStack items="center" gap="$2" minH={canCopy ? 44 : 28}>
      <Text flex={1} fontSize="$3" color="$color9">
        {label}
      </Text>
      <Text flex={2} fontSize="$3" fontWeight="500" text="right" select="text">
        {value || '—'}
      </Text>
      {canCopy && value ? <CopyButton iconOnly label={`Copy ${label}`} text={value} /> : null}
    </XStack>
  );
}
