import Animated, { cubicBezier, useReducedMotion } from 'react-native-reanimated';

import { inCss } from './in-css';
import { motion, settle } from './motion';

const curve = cubicBezier(...settle);

export const useTransitions: typeof inCss.useAnimations = ({ props, style }) => {
  const isCalm = useReducedMotion();
  const pace = props.animation as keyof typeof motion;
  return {
    style: [
      style,
      {
        transitionProperty: (props.animateOnly as string[] | undefined) ?? 'none',
        transitionDuration: isCalm ? 0 : motion[pace],
        transitionTimingFunction: curve,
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
