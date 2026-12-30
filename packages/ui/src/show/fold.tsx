import { ChevronDown, ChevronLeft, ChevronRight } from '@tamagui/lucide-icons';
import { useDirection } from '@tamagui/use-direction';
import { useState, type ReactNode } from 'react';
import Animated, { useReducedMotion } from 'react-native-reanimated';
import { View, XStack, YStack } from 'tamagui';

import { Button } from '../components/button';
import { wordsFromTheStart } from '../components/pressable';
import { Reveal } from '../components/reveal';
import { Text } from '../components/text';
import { settleCurve } from '../theme/curves';
import { motion } from '../theme/motion';
import { oneOff } from '../theme/one-off';

type FoldArrowProps = { readonly open: boolean; readonly beside?: boolean };

const besideWords = oneOff(16, 'as large as the picture at the other end of the line');
const turns = { below: '180deg', right: '90deg', left: '-90deg' } as const;

export function FoldArrow({ open, beside = false }: FoldArrowProps) {
  const side = useDirection() === 'rtl' ? 'left' : 'right';
  const Beside = side === 'left' ? ChevronLeft : ChevronRight;
  const isCalm = useReducedMotion();
  return (
    <Animated.View
      aria-hidden
      style={{
        flexShrink: 0,
        transform: [{ rotate: open ? turns[beside ? side : 'below'] : '0deg' }],
        transitionProperty: 'transform',
        transitionDuration: isCalm ? 0 : motion.standard,
        transitionTimingFunction: settleCurve,
      }}
    >
      {beside ? (
        <Beside size={besideWords} color="$textQuiet" />
      ) : (
        <ChevronDown size="$icon.standard" color="$textMuted" />
      )}
    </Animated.View>
  );
}

type FoldHeadProps = {
  readonly open: boolean;
  readonly onToggle: (open: boolean) => void;
  readonly name?: string | undefined;
  readonly disabled?: boolean;
  readonly dense?: boolean;
  readonly children: ReactNode;
};

export function FoldHead({
  open,
  onToggle,
  name,
  disabled = false,
  dense = false,
  children,
}: FoldHeadProps) {
  return (
    <Button
      look="ghost"
      height="auto"
      minH={dense ? '$true' : '$8'}
      width="100%"
      px="$2"
      py={dense ? 0 : '$1.5'}
      justify="flex-start"
      disabled={disabled}
      aria-expanded={open}
      {...(name ? { 'aria-label': name } : {})}
      onPress={() => onToggle(!open)}
    >
      <XStack flex={1} minW={0} items="center" gap="$2">
        <View flex={1} minW={0} {...wordsFromTheStart}>
          {typeof children === 'string' ? (
            <Text fontSize="$3" fontWeight="500" color="$color">
              {children}
            </Text>
          ) : (
            children
          )}
        </View>
        <FoldArrow open={open} />
      </XStack>
    </Button>
  );
}

type FoldProps = {
  readonly head: ReactNode;
  readonly name?: string | undefined;
  readonly startsOpen?: boolean;
  readonly open?: boolean | undefined;
  readonly onToggle?: ((open: boolean) => void) | undefined;
  readonly disabled?: boolean;
  readonly children: ReactNode;
};

export function Fold({
  head,
  name,
  startsOpen = false,
  open: openFromOutside,
  onToggle,
  disabled = false,
  children,
}: FoldProps) {
  const [openHere, setOpenHere] = useState(startsOpen);
  const open = openFromOutside ?? openHere;
  const toggle = (next: boolean) => {
    setOpenHere(next);
    onToggle?.(next);
  };
  return (
    <YStack>
      <FoldHead open={open} name={name} disabled={disabled} onToggle={toggle}>
        {head}
      </FoldHead>
      <Reveal open={open}>
        <View px="$2" pt="$1" pb="$2">
          {children}
        </View>
      </Reveal>
    </YStack>
  );
}
