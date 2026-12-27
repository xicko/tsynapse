import { RoomForPictures, RowPicture, Text, type PictureName } from '@tsynapse/ui';
import type { ReactNode } from 'react';
import { XStack, YStack } from 'tamagui';

import { PlainText } from '@/features/agents/text/plain-text-view';

const leastLetters = 24;

type FactProps = {
  readonly label: string;
  readonly icon?: PictureName;
  readonly children: string | undefined;
  readonly code?: boolean;
};

export function Fact({ label, icon, children, code = false }: FactProps) {
  if (!children) return null;
  return (
    <XStack gap="$3" items="flex-start">
      <RowPicture icon={icon} />
      <Text width="$11" shrink={0} fontSize="$2" lineHeight="$4" color="$textMuted">
        {label}
      </Text>
      <PlainText flex={1} minW={0} code={code} fontSize={code ? '$2' : '$4'} lineHeight="$4">
        {children}
      </PlainText>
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
