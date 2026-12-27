import { ChevronDown } from '@tamagui/lucide-icons';
import { useState, type ReactNode } from 'react';
import { Platform } from 'react-native';
import Animated, { useReducedMotion } from 'react-native-reanimated';
import { Text, View, XStack, YStack } from 'tamagui';

import { Button } from '../components/button';
import { Reveal } from '../components/reveal';
import { settleCurve } from '../theme/curves';
import { motion } from '../theme/motion';

const wordsAtTheStart: object = Platform.OS === 'web' ? { style: { textAlign: 'start' } } : {};

type FoldArrowProps = { readonly open: boolean; readonly size?: number };

export function FoldArrow({ open, size = 18 }: FoldArrowProps) {
  const isCalm = useReducedMotion();
  return (
    <Animated.View
      aria-hidden
      style={{
        flexShrink: 0,
        transform: [{ rotate: open ? '180deg' : '0deg' }],
        transitionProperty: 'transform',
        transitionDuration: isCalm ? 0 : motion.standard,
        transitionTimingFunction: settleCurve,
      }}
    >
      <ChevronDown size={size} color="$textMuted" />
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
        <View flex={1} minW={0} {...wordsAtTheStart}>
          {typeof children === 'string' ? (
            <Text fontSize="$3" fontWeight="500" color="$color">
              {children}
            </Text>
          ) : (
            children
          )}
        </View>
        <FoldArrow open={open} {...(dense ? { size: 16 } : {})} />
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
