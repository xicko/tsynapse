import { Button } from '@tsynapse/ui';
import type { ReactNode } from 'react';
import { Platform } from 'react-native';
import { YStack } from 'tamagui';

const leftAligned = Platform.OS === 'web' ? { style: { textAlign: 'left' as const } } : {};

type CardButtonProps = {
  readonly label: string;
  readonly onPress: () => void;
  readonly urgent?: boolean;
  readonly shown?: boolean | undefined;
  readonly children: ReactNode;
};

export function CardButton({ label, onPress, urgent = false, shown, children }: CardButtonProps) {
  const usual = urgent ? '$warningBorder' : '$borderColor';
  return (
    <Button
      aria-label={label}
      {...(shown === undefined ? {} : { 'aria-current': shown })}
      height="auto"
      justify="flex-start"
      p="$4"
      rounded="$5"
      bg={shown ? '$accentSurface' : '$surface'}
      borderColor={shown ? '$accentBorder' : usual}
      onPress={onPress}
    >
      <YStack flex={1} minW={0} gap="$2" {...leftAligned}>
        {children}
      </YStack>
    </Button>
  );
}
