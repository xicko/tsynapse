import { X } from '@tamagui/lucide-icons';
import { Button, Text } from '@tsynapse/ui';
import type { ComponentProps } from 'react';
import { XStack, YStack } from 'tamagui';

type ButtonProps = ComponentProps<typeof Button>;

type RowToCloseProps = Pick<ButtonProps, 'aria-label' | 'busy' | 'icon' | 'look' | 'onPress'> & {
  readonly title: string;
  readonly details: string;
  readonly close: Pick<ButtonProps, 'aria-label' | 'busy' | 'onPress'>;
};

export function RowToClose({ title, details, close, ...open }: RowToCloseProps) {
  return (
    <XStack gap="$2">
      <Button
        flex={1}
        minW={0}
        height="auto"
        minH="$row"
        px="$3"
        py="$2"
        justify="flex-start"
        {...open}
      >
        <YStack flex={1} minW={0} gap="$0.5">
          <Text fontWeight="600" text="left" numberOfLines={1}>
            {title}
          </Text>
          <Text fontSize="$2" color="$textMuted" text="left" numberOfLines={2}>
            {details}
          </Text>
        </YStack>
      </Button>
      <Button width="$row" height="auto" minH="$row" p={0} icon={X} {...close} />
    </XStack>
  );
}
