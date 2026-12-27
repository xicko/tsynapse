import { RoomForPictures, RowPicture, Text, useLinesInRoom, type RowIcon } from '@tsynapse/ui';
import type { ReactNode } from 'react';
import { XStack, YStack } from 'tamagui';

import { PlainText } from '@/features/agents/text/plain-text-view';

const leastLetters = 14;

type FactProps = {
  readonly label: string;
  readonly icon: RowIcon;
  readonly children: string | undefined;
  readonly code?: boolean;
};

export function Fact({ label, icon, children, code = false }: FactProps) {
  const words = useLinesInRoom(label, children ? icon : undefined);
  if (!children) return null;
  return (
    <XStack gap="$3" items="flex-start">
      <RowPicture icon={icon} />
      <XStack ref={words} flex={1} minW={0} gap="$3">
        <Text width="$11" shrink={0} fontSize="$2" lineHeight="$4" color="$textMuted">
          {label}
        </Text>
        <PlainText flex={1} minW={0} code={code} fontSize={code ? '$2' : '$4'} lineHeight="$4">
          {children}
        </PlainText>
      </XStack>
    </XStack>
  );
}

export function Facts({ children }: { readonly children: ReactNode }) {
  return (
    <RoomForPictures leastLetters={leastLetters}>
      <YStack gap="$1">{children}</YStack>
    </RoomForPictures>
  );
}
