import { Pencil } from '@tamagui/lucide-icons';
import { Card, IconButton, Section, type OnInfo } from '@tsynapse/ui';
import { Fold } from '@tsynapse/ui/show/fold';
import type { ComponentProps, ReactNode } from 'react';
import { Text, View, XStack } from 'tamagui';

import { CopyButton } from './copy-button';

type FactSectionProps = {
  readonly title: string;
  readonly onInfo?: OnInfo | undefined;
  readonly children: ReactNode;
};

export function FactSection({ title, onInfo, children }: FactSectionProps) {
  return (
    <Section label={title} onInfo={onInfo}>
      <Card py="$2" gap="$1">
        {children}
      </Card>
    </Section>
  );
}

type FactFoldProps = ComponentProps<typeof Fold>;

export function FactFold(props: FactFoldProps) {
  return (
    <View mx="$-2">
      <Fold {...props} />
    </View>
  );
}

type FactRowProps = {
  readonly label: string;
  readonly value: string | undefined;
  readonly canCopy?: boolean;
  readonly onChange?: () => void;
};

export function FactRow({ label, value, canCopy = false, onChange }: FactRowProps) {
  return (
    <XStack items="center" gap="$2" minH={canCopy || onChange ? '$true' : '$6'}>
      <Text flex={1} fontSize="$3" color="$textMuted">
        {label}
      </Text>
      <Text flex={2} minW={0} fontSize="$3" fontWeight="500" text="right" select="text">
        {value || '—'}
      </Text>
      {canCopy && value ? <CopyButton iconOnly label={`Copy ${label}`} text={value} /> : null}
      {onChange ? <IconButton label={`Change ${label}`} icon={Pencil} onPress={onChange} /> : null}
    </XStack>
  );
}
