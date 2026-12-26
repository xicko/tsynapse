import { X } from '@tamagui/lucide-icons';
import { Button } from '@tsynapse/ui';
import { Text, XStack } from 'tamagui';

import { titleHeight } from './use-split';

type PaneTitleProps = {
  readonly name: string;
  readonly active: boolean;
  readonly onChoose: () => void;
  readonly onLeave: () => void;
};

export function PaneTitle({ name, active, onChoose, onLeave }: PaneTitleProps) {
  return (
    <XStack
      height={titleHeight}
      items="center"
      pl="$3"
      gap="$2"
      borderBottomWidth={1}
      borderColor="$borderColor"
      bg={active ? '$surface' : '$background'}
      onPointerDown={onChoose}
    >
      <Text
        flex={1}
        minW={0}
        numberOfLines={1}
        fontSize="$2"
        fontWeight={active ? '600' : '400'}
        color={active ? '$color' : '$textMuted'}
      >
        {name}
      </Text>
      <Button
        look="ghost"
        width={titleHeight}
        height={titleHeight}
        p={0}
        icon={X}
        aria-label={`Hide ${name}. It runs on`}
        onPress={onLeave}
      />
    </XStack>
  );
}
