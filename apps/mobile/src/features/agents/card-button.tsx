import { Button, describedBy, menuTrigger, type MenuItem } from '@tsynapse/ui';
import type { ReactNode } from 'react';
import { Platform } from 'react-native';
import { YStack } from 'tamagui';

const leftAligned = Platform.OS === 'web' ? { style: { textAlign: 'left' as const } } : {};

type CardButtonProps = {
  readonly label: string;
  readonly described?: { readonly ids: string; readonly words: string };
  readonly onPress: ((event: unknown) => void) | undefined;
  readonly urgent?: boolean;
  readonly framed?: boolean;
  readonly shown?: boolean | undefined;
  readonly menu?: { readonly title: string; readonly items: readonly MenuItem[] };
  readonly children: ReactNode;
};

export function CardButton({
  label,
  described,
  onPress,
  urgent = false,
  framed = false,
  shown,
  menu,
  children,
}: CardButtonProps) {
  const quiet = framed ? '$borderButton' : '$borderColor';
  const usual = urgent ? '$warningBorder' : quiet;
  return (
    <Button
      aria-label={label}
      {...(described ? describedBy(described.ids, described.words) : {})}
      {...(shown === undefined ? {} : { 'aria-current': shown })}
      {...(menu ? menuTrigger(menu.title, menu.items) : {})}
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
