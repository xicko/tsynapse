import {
  endGoesBelow,
  RowPicture,
  Text,
  textBeforeAnEnd,
  useLinesInRoom,
  type RowIcon,
} from '@tsynapse/ui';
import type { ReactNode } from 'react';
import { View, XStack, YStack } from 'tamagui';

type NodeNoteProps = {
  readonly icon: RowIcon;
  readonly title: string;
  readonly tone?: '$color' | '$textMuted' | '$warningText' | '$dangerText';
  readonly detail?: string | undefined;
  readonly children?: ReactNode;
};

export function NodeNote({ icon, title, tone = '$color', detail, children }: NodeNoteProps) {
  const words = useLinesInRoom(title, icon);
  return (
    <XStack gap="$2" items="center">
      <RowPicture icon={icon} />
      <XStack {...endGoesBelow} flex={1} minW={0} columnGap="$3" items="center">
        <YStack {...textBeforeAnEnd()} gap="$1">
          <View ref={words}>
            <Text fontSize="$2" fontWeight="500" color={tone} select="text">
              {title}
            </Text>
          </View>
          {detail ? (
            <Text fontSize="$2" color="$textMuted" select="text">
              {detail}
            </Text>
          ) : null}
        </YStack>
        {children}
      </XStack>
    </XStack>
  );
}
