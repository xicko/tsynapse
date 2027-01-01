import type { X } from '@tamagui/lucide-icons';
import { Button, type ButtonProps, oneOff, Swap, Text } from '@tsynapse/ui';
import { useState, type ReactNode } from 'react';
import { View, XStack } from 'tamagui';

import { useHasSidebar } from '@/navigation/layout-store';

const inAWindow = {
  height: '$6',
  picture: '$icon.small',
  words: oneOff(13, 'a small action in a window is quieter than the text around it'),
} as const;
const onAPhone = { height: '$true', picture: '$icon.standard', words: '$2' } as const;

const closeToTheWord = 0.33;

type QuietButtonProps = Omit<
  ButtonProps,
  'look' | 'icon' | 'px' | 'height' | 'minH' | 'fontSize' | 'color' | 'children'
> & {
  readonly icon: typeof X;
  readonly children: string;
  readonly others?: readonly string[];
};

export function QuietButton({ icon: Icon, children, others = [], ...rest }: QuietButtonProps) {
  const [isOver, setIsOver] = useState(false);
  const { height, picture, words } = useHasSidebar() ? inAWindow : onAPhone;
  const color = isOver ? '$color' : '$textFaint';
  return (
    <Button
      look="ghost"
      px="$2"
      scaleSpace={closeToTheWord}
      height="auto"
      minH={height}
      maxW="100%"
      hoverStyle={{ bg: '$control' }}
      pressStyle={{ bg: '$controlHover' }}
      onHoverIn={() => setIsOver(true)}
      onHoverOut={() => setIsOver(false)}
      icon={<Icon size={picture} color={color} />}
      {...rest}
    >
      <View shrink={1} minW={0}>
        <Swap at={children}>
          <Text text="left" fontSize={words} fontWeight="500" color={color}>
            {children}
          </Text>
        </Swap>
        {others
          .filter((other) => other !== children)
          .map((other) => (
            <View key={other} aria-hidden height={0} opacity={0} overflow="hidden">
              <Text fontSize={words} fontWeight="500">
                {other}
              </Text>
            </View>
          ))}
      </View>
    </Button>
  );
}

type QuietButtonsProps = { readonly children: ReactNode };

export function QuietButtons({ children }: QuietButtonsProps) {
  return (
    <XStack mx="$-2" columnGap="$1" flexWrap="wrap" items="center">
      {children}
    </XStack>
  );
}
