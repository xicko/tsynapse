import { Card, Section } from '@tsynapse/ui';
import type { ReactNode } from 'react';
import { Text, XStack } from 'tamagui';

import { CopyButton } from './copy-button';

type FactSectionProps = {
  readonly title: string;
  readonly children: ReactNode;
};

export function FactSection({ title, children }: FactSectionProps) {
  return (
    <Section label={title}>
      <Card py="$2" gap="$1">
        {children}
      </Card>
    </Section>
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
      <Text flex={1} fontSize="$3" color="$textMuted">
        {label}
      </Text>
      <Text flex={2} fontSize="$3" fontWeight="500" text="right" select="text">
        {value || '—'}
      </Text>
      {canCopy && value ? <CopyButton iconOnly label={`Copy ${label}`} text={value} /> : null}
    </XStack>
  );
}
