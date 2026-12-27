import { Trash2 } from '@tamagui/lucide-icons';
import { createContext, use, type ReactNode } from 'react';
import { Platform, StyleSheet, type LayoutChangeEvent } from 'react-native';
import { GestureDetector, usePanGesture } from 'react-native-gesture-handler';
import Animated, { useAnimatedStyle, useSharedValue, withTiming } from 'react-native-reanimated';
import { scheduleOnRN } from 'react-native-worklets';
import { XStack } from 'tamagui';

import { settleEasing } from '../theme/curves';
import { motion } from '../theme/motion';
import { Text } from './text';

const farEnough = 96;
const fastEnough = 900;
const leastOfAFlick = 40;
const sidewaysAfter = 16;
const upOrDownAfter = 8;
const calmly = { duration: motion.standard, easing: settleEasing };

export const RowClosed = createContext<() => void>(() => undefined);

type SwipeAwayProps = {
  readonly label: string;
  readonly onAway: () => void;
  readonly children: ReactNode;
};

function Behind({ label }: { readonly label: string }) {
  return (
    <XStack
      theme="danger"
      flex={1}
      items="center"
      justify="flex-end"
      gap="$2"
      px="$4"
      bg="$background"
    >
      <Trash2 size="$icon.large" color="$color" />
      <Text fontWeight="600" color="$color">
        {label}
      </Text>
    </XStack>
  );
}

function SwipedRow({ label, onAway, children }: SwipeAwayProps) {
  const size = useSharedValue({ width: 0, height: 0 });
  const pulled = useSharedValue(0);
  const left = useSharedValue(1);
  const tellList = use(RowClosed);
  const leave = () => {
    tellList();
    onAway();
  };

  const measure = ({ nativeEvent }: LayoutChangeEvent) => {
    const { width, height } = nativeEvent.layout;
    if (left.get() === 1) size.set({ width, height });
  };

  const pan = usePanGesture({
    activeOffsetX: -sidewaysAfter,
    failOffsetX: sidewaysAfter,
    failOffsetY: [-upOrDownAfter, upOrDownAfter],
    onUpdate: ({ translationX }) => pulled.set(Math.min(0, translationX)),
    onDeactivate: ({ translationX, velocityX, canceled }) => {
      const flicked = velocityX < -fastEnough && translationX < -leastOfAFlick;
      if (canceled || !(flicked || translationX < -farEnough)) {
        pulled.set(withTiming(0, calmly));
        return;
      }
      pulled.set(
        withTiming(-size.get().width, calmly, (isOut) => {
          if (!isOut) return;
          left.set(
            withTiming(0, calmly, (isClosed) => {
              if (isClosed) scheduleOnRN(leave);
            }),
          );
        }),
      );
    },
  });

  const closing = useAnimatedStyle(() =>
    left.get() === 1 ? {} : { height: size.get().height * left.get() },
  );
  const behind = useAnimatedStyle(() => ({ opacity: pulled.get() < 0 ? 1 : 0 }));
  const sliding = useAnimatedStyle(() => ({ transform: [{ translateX: pulled.get() }] }));

  return (
    <GestureDetector gesture={pan} touchAction="pan-y">
      <Animated.View onLayout={measure} style={[styles.row, closing]}>
        <Animated.View aria-hidden style={[StyleSheet.absoluteFill, behind]}>
          <Behind label={label} />
        </Animated.View>
        <Animated.View style={sliding}>{children}</Animated.View>
      </Animated.View>
    </GestureDetector>
  );
}

const styles = StyleSheet.create({ row: { overflow: 'hidden' } });

export function SwipeAway(props: SwipeAwayProps) {
  return Platform.OS === 'web' ? props.children : <SwipedRow {...props} />;
}
