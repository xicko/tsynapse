import type { createAnimations } from '@tamagui/animations-moti';
import { useReducedMotion } from 'react-native-reanimated';

import { settleCurve } from './curves';
import { motion } from './motion';

type Movement = ReturnType<typeof createAnimations>['useAnimations'];

export const useTransitions: Movement = ({ props, style }) => {
  const isCalm = useReducedMotion();
  const pace = props.animation as keyof typeof motion;
  return {
    style: [
      style,
      {
        transitionProperty: (props.animateOnly as string[] | undefined) ?? 'none',
        transitionDuration: isCalm ? 0 : motion[pace],
        transitionTimingFunction: settleCurve,
      },
    ],
  };
};

export const transitions: typeof inCss = {
  ...inCss,
  isReactNative: true,
  supportsCSSVars: false,
  View: Animated.View,
  Text: Animated.Text,
  usePresence: () => [true, null, null],
  useAnimations: useTransitions,
};
