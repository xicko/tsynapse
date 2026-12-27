import { Pencil } from '@tamagui/lucide-icons';
import {
  Card,
  IconButton,
  type OnInfo,
  RoomForPictures,
  type RowIcon,
  RowPicture,
  Section,
  Text,
  useLinesInRoom,
} from '@tsynapse/ui';
import { Fold } from '@tsynapse/ui/show/fold';
import type { ComponentProps, ReactNode } from 'react';
import { View, XStack, YStack } from 'tamagui';

import { CopyButton } from './copy-button';

const leastLetters = 14;

type FactSectionProps = {
  readonly title: string;
  readonly onInfo?: OnInfo | undefined;
  readonly children: ReactNode;
};

export function FactSection({ title, onInfo, children }: FactSectionProps) {
  return (
    <Section label={title} onInfo={onInfo}>
      <Card py="$2">
        <RoomForPictures leastLetters={leastLetters}>
          <YStack gap="$1">{children}</YStack>
        </RoomForPictures>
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
  readonly icon: RowIcon;
  readonly value: string | undefined;
  readonly canCopy?: boolean;
  readonly onChange?: () => void;
};

export function FactRow({ label, icon, value, canCopy = false, onChange }: FactRowProps) {
  const words = useLinesInRoom(label, icon);
  return (
    <XStack items="center" gap="$2" minH={canCopy || onChange ? '$true' : '$6'}>
      <RowPicture icon={icon} />
      <XStack ref={words} flex={1} minW={0} items="center" gap="$2">
        <Text shrink={0} maxW="50%" fontSize="$3" color="$textMuted">
          {label}
        </Text>
        <Text flex={1} minW={0} fontSize="$3" fontWeight="500" text="right" select="text">
          {value || '—'}
        </Text>
      </XStack>
      {canCopy && value ? <CopyButton iconOnly label={`Copy ${label}`} text={value} /> : null}
      {onChange ? <IconButton label={`Change ${label}`} icon={Pencil} onPress={onChange} /> : null}
    </XStack>
  );
}
