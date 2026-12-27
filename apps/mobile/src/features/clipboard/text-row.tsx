import { Copy } from '@tamagui/lucide-icons';
import { RowButton, type MenuItem } from '@tsynapse/ui';
import { Text, View, YStack } from 'tamagui';

type TextRowProps = {
  readonly title: string;
  readonly label: string;
  readonly shown: string;
  readonly facts: string;
  readonly actions: readonly MenuItem[];
  readonly onPress: () => void;
};

export function TextRow({ title, label, shown, facts, actions, onPress }: TextRowProps) {
  return (
    <RowButton title={title} label={`${label}, ${facts}`} actions={actions} onPress={onPress}>
      <YStack flex={1} minW={0} gap="$1">
        <Text text="left" fontSize="$3" numberOfLines={3}>
          {shown}
        </Text>
        <Text text="left" fontSize="$2" color="$textMuted" numberOfLines={1}>
          {facts}
        </Text>
      </YStack>
      <View shrink={0} self="center">
        <Copy size="$icon.standard" color="$textFaint" />
      </View>
    </RowButton>
  );
}
