import { Button, describedBy, menuTrigger, type MenuItem, wordsFromTheStart } from '@tsynapse/ui';
import type { ReactNode } from 'react';
import { YStack } from 'tamagui';

type CardButtonProps = {
  readonly label: string;
  readonly described?: { readonly ids: string; readonly words: string };
  readonly onPress: ((event: unknown) => void) | undefined;
  readonly shown?: boolean | undefined;
  readonly slim?: boolean;
  readonly menu?: { readonly title: string; readonly items: readonly MenuItem[] };
  readonly children: ReactNode;
};

const spaceInside = { p: '$4' } as const;
const littleSpaceInside = { px: '$3', py: '$2', minH: '$true' } as const;

export function CardButton({
  label,
  described,
  onPress,
  shown,
  slim = false,
  menu,
  children,
}: CardButtonProps) {
  const borderColor = shown ? '$accentBorder' : '$borderCard';
  return (
    <Button
      aria-label={label}
      {...(described ? describedBy(described.ids, described.words) : {})}
      {...(shown === undefined ? {} : { 'aria-current': shown })}
      {...(menu ? menuTrigger(menu.title, menu.items) : {})}
      height="auto"
      justify="flex-start"
      {...(slim ? littleSpaceInside : spaceInside)}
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
