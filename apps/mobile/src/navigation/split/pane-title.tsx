import { X } from '@tamagui/lucide-icons';
import { Button, Text } from '@tsynapse/ui';
import { XStack } from 'tamagui';

import { pageEdge } from '@/components/page-column';

import { titleHeight } from './layout';

type PaneTitleProps = {
  readonly name: string;
  readonly hides: (name: string) => string;
  readonly active: boolean;
  readonly onLeave: () => void;
};

export function PaneTitle({ name, hides, active, onLeave }: PaneTitleProps) {
  return (
    <XStack
      height={titleHeight}
      items="center"
      pl={pageEdge}
      gap="$2"
      borderBottomWidth="$line.hairline"
      borderColor="$borderColor"
      bg={active ? '$surface' : '$background'}
    >
      <Text
        role="heading"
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
        aria-label={hides(name)}
        onPress={onLeave}
      />
    </XStack>
  );
}
