import { useEffect, useRef, useState, type ComponentRef } from 'react';
import { StyleSheet } from 'react-native';
import Animated, { css } from 'react-native-reanimated';

import { oneTurn } from './ring-marks';
import type { TurningProps } from './turning';

const turning = css.keyframes({ to: { transform: [{ rotate: '360deg' }] } });

function delayToTheClock(): number {
  return -(Date.now() % oneTurn);
}

function useTurnDelay(turns: boolean): number {
  const [turn, setTurn] = useState(() => ({ turns, delay: delayToTheClock() }));
  if (turn.turns !== turns) setTurn({ turns, delay: delayToTheClock() });
  return turn.delay;
}

export function Turning({ turns, isRunning, children }: TurningProps) {
  const part = useRef<ComponentRef<typeof Animated.View>>(null);
  const delay = useTurnDelay(turns);
  const moves = turns && isRunning;

  useEffect(() => {
    const element: unknown = part.current;
    if (!moves || !(element instanceof Element) || !('getAnimations' in element)) return;
    for (const animation of element.getAnimations()) animation.startTime = -delay;
  }, [delay, moves]);

  return (
    <Animated.View
      ref={part}
      style={[
        StyleSheet.absoluteFill,
        turns
          ? {
              animationName: turning,
              animationDuration: oneTurn,
              animationDelay: delay,
              animationIterationCount: 'infinite',
              animationTimingFunction: 'linear',
              animationPlayState: isRunning ? 'running' : 'paused',
            }
          : {},
      ]}
    >
      {children}
    </Animated.View>
  );
}
