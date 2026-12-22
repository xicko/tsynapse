import type { ReactNode } from 'react';
import { Platform } from 'react-native';
import { Button, YStack } from 'tamagui';

const leftAligned = Platform.OS === 'web' ? { style: { textAlign: 'left' as const } } : {};

type CardButtonProps = {
  readonly label: string;
  readonly onPress: () => void;
  readonly urgent?: boolean;
  readonly children: ReactNode;
};

export function CardButton({ label, onPress, urgent = false, children }: CardButtonProps) {
  return (
    <Button
      aria-label={label}
      height="auto"
      justify="flex-start"
      p="$4"
      rounded="$4"
      bg="$background"
      borderColor={urgent ? '$orange8' : '$borderColor'}
      onPress={onPress}
    >
      <YStack flex={1} minW={0} gap="$2" {...leftAligned}>
        {children}
      </YStack>
    </Button>
  );
}
