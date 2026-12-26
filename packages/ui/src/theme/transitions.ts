import Animated, { useReducedMotion } from 'react-native-reanimated';

import { settleCurve } from './curves';
import { inCss } from './in-css';
import { motion } from './motion';

export const useTransitions: typeof inCss.useAnimations = ({ props, style }) => {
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
