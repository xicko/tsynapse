import type { createAnimations } from '@tamagui/animations-moti';
import { cubicBezier, useReducedMotion } from 'react-native-reanimated';

import { motion, settle } from './motion';

type Movement = ReturnType<typeof createAnimations>['useAnimations'];

const curve = cubicBezier(...settle);

export const useTransitions: Movement = ({ props, style }) => {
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
