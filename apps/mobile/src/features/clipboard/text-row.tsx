import { Copy } from '@tamagui/lucide-icons';
import { type MenuItem, oneLineOrTwo, RowButton, Text } from '@tsynapse/ui';
import type { ReactNode } from 'react';
import { View, YStack } from 'tamagui';

type TextRowProps = {
  readonly title: string;
  readonly label: string;
  readonly shown: string;
  readonly facts: string;
  readonly actions: readonly MenuItem[];
  readonly leading?: ReactNode;
  readonly busy?: boolean;
  readonly onPress: () => void;
};

export function TextRow(props: TextRowProps) {
  const { title, label, shown, facts, actions, leading, busy = false, onPress } = props;
  return (
    <RowButton
      title={title}
      label={`${label}, ${facts}`}
      actions={actions}
      busy={busy}
      onPress={onPress}
    >
      {leading}
      <YStack flex={1} minW={0} gap="$1">
        <Text text="left" fontSize="$3" numberOfLines={3}>
          {shown}
        </Text>
        <Text text="left" fontSize="$2" color="$textMuted" numberOfLines={oneLineOrTwo()}>
          {facts}
        </Text>
      </YStack>
      <View shrink={0} self="center">
        <Copy size="$icon.standard" color="$textFaint" />
      </View>
    </RowButton>
  );
}
