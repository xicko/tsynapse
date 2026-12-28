import { Button, describedBy, menuTrigger, type MenuItem, wordsFromTheStart } from '@tsynapse/ui';
import type { ReactNode } from 'react';
import { YStack } from 'tamagui';

type CardButtonProps = {
  readonly label: string;
  readonly described?: { readonly ids: string; readonly words: string };
  readonly onPress: ((event: unknown) => void) | undefined;
  readonly urgent?: boolean;
  readonly shown?: boolean | undefined;
  readonly menu?: { readonly title: string; readonly items: readonly MenuItem[] };
  readonly children: ReactNode;
};

export function CardButton({
  label,
  described,
  onPress,
  urgent = false,
  shown,
  menu,
  children,
}: CardButtonProps) {
  const usual = urgent ? '$warningBorder' : '$borderCard';
  const borderColor = shown ? '$accentBorder' : usual;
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
      borderColor={borderColor}
      onPress={onPress}
    >
      <YStack flex={1} minW={0} gap="$2" {...wordsFromTheStart}>
        {children}
      </YStack>
    </Button>
  );
}
