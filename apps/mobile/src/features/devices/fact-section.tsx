import { t } from '@lingui/core/macro';
import { Pencil } from '@tamagui/lucide-icons';
import {
  Card,
  endGoesBelow,
  hasLargeLetters,
  IconButton,
  type OnInfo,
  RoomForPictures,
  type RowIcon,
  RowPicture,
  scale,
  Section,
  Text,
  textBeforeAnEnd,
  useLinesInRoom,
} from '@tsynapse/ui';
import { Fold } from '@tsynapse/ui/show/fold';
import type { ComponentProps, ReactNode } from 'react';
import { View, XStack, YStack } from 'tamagui';

import { CopyButton } from '@/components/copy-button';

export const leastLetters = 14;
const toTheEdge = (scale.icon.large - scale.size.true) / 2;

type FactSectionProps = {
  readonly title: string;
  readonly onInfo?: OnInfo | undefined;
  readonly letters?: number;
  readonly children: ReactNode;
};

export function FactSection({ title, onInfo, letters = leastLetters, children }: FactSectionProps) {
  return (
    <Section label={title} onInfo={onInfo}>
      <Card py="$2">
        <RoomForPictures leastLetters={letters}>
          <YStack gap="$1">{children}</YStack>
        </RoomForPictures>
      </Card>
    </Section>
  );
}

type HeadProps = { readonly title: string; readonly icon: RowIcon };

function Head({ title, icon }: HeadProps) {
  const words = useLinesInRoom(title, icon);
  return (
    <XStack items="center" gap="$2">
      <RowPicture icon={icon} />
      <View ref={words} flex={1} minW={0}>
        <Text fontSize="$3" fontWeight="500">
          {title}
        </Text>
      </View>
    </XStack>
  );
}

type FactFoldProps = Omit<ComponentProps<typeof Fold>, 'head'> &
  (HeadProps | { readonly head: ReactNode; readonly title?: undefined });

export function FactFold(props: FactFoldProps) {
  if (props.title === undefined) {
    return (
      <View mx="$-2">
        <Fold {...props} />
      </View>
    );
  }
  const { title, icon, ...rest } = props;
  return (
    <View mx="$-2">
      <Fold {...rest} head={<Head title={title} icon={icon} />} />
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
      <XStack {...endGoesBelow} ref={words} flex={1} minW={0} items="center" columnGap="$2">
        <Text shrink={0} maxW={hasLargeLetters() ? '100%' : '60%'} fontSize="$3" color="$textMuted">
          {label}
        </Text>
        <Text {...textBeforeAnEnd()} fontSize="$3" fontWeight="500" text="right" select="text">
          {value || '—'}
        </Text>
      </XStack>
      {canCopy && value ? (
        <View marginInlineEnd={toTheEdge}>
          <CopyButton iconOnly label={t`Copy ${label}`} text={value} />
        </View>
      ) : null}
      {onChange ? (
        <View marginInlineEnd={toTheEdge}>
          <IconButton label={t`Change ${label}`} icon={Pencil} onPress={onChange} />
        </View>
      ) : null}
    </XStack>
  );
}
