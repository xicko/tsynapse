import { useEffect, type ReactNode } from 'react';
import { StyleSheet } from 'react-native';
import Animated, {
  cancelAnimation,
  Easing,
  makeMutable,
  useAnimatedStyle,
  useSharedValue,
  withRepeat,
  withTiming,
} from 'react-native-reanimated';

import { oneTurn } from './ring-marks';

const stepsOfATurn = 28;
const wholeTurn = { duration: oneTurn, easing: Easing.steps(stepsOfATurn, false) };
const clock = makeMutable(0);
let turningParts = 0;

function turnWithTheClock() {
  turningParts += 1;
  if (turningParts === 1) {
    clock.set(0);
    clock.set(withRepeat(withTiming(360, wholeTurn), -1));
  }
  return () => {
    turningParts -= 1;
    if (turningParts === 0) cancelAnimation(clock);
  };
}

export type TurningProps = {
  readonly turns: boolean;
  readonly isRunning: boolean;
  readonly children: ReactNode;
};

export function Turning({ turns, isRunning, children }: TurningProps) {
  const moves = turns && isRunning;
  const stoppedAt = useSharedValue(0);
  useEffect(() => {
    if (!moves) return undefined;
    const leave = turnWithTheClock();
    return () => {
      stoppedAt.modify(() => {
        'worklet';
        return clock.get();
      });
      leave();
    };
  }, [moves, stoppedAt]);
  const turned = useAnimatedStyle(() => ({
    transform: [{ rotate: `${moves ? clock.get() : stoppedAt.get()}deg` }],
  }));
  return <Animated.View style={[StyleSheet.absoluteFill, turned]}>{children}</Animated.View>;
}
