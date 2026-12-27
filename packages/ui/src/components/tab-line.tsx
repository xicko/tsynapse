import { useState } from 'react';
import Animated, { useReducedMotion } from 'react-native-reanimated';
import { useTheme } from 'tamagui';

import { oneOff } from '../theme/one-off';
import { scale } from '../theme/scale';
import { settleCurve } from '../theme/curves';
import { motion } from '../theme/motion';

const thickness = scale.line.strong;
const widthBeforeStretching = oneOff(100, 'one point would be rounded to whole pixels');

export type TabPlace = { readonly left: number; readonly width: number };

type TabLineProps = { readonly at: string; readonly place: TabPlace };

export function TabLine({ at, place: { left, width } }: TabLineProps) {
  const theme = useTheme();
  const isCalm = useReducedMotion();
  const [last, setLast] = useState({ at, hasMoved: false });
  if (last.at !== at) setLast({ at, hasMoved: true });
  return (
    <Animated.View
      testID="tab-line"
      pointerEvents="none"
      style={{
        position: 'absolute',
        bottom: 0,
        left: 0,
        width: widthBeforeStretching,
        height: thickness,
        backgroundColor: theme.accentText.val,
        transformOrigin: 'left',
        transform: [{ translateX: left }, { scaleX: width / widthBeforeStretching }],
        transitionProperty: 'transform',
        transitionDuration: last.hasMoved && !isCalm ? motion.standard : 0,
        transitionTimingFunction: settleCurve,
      }}
    />
  );
}
