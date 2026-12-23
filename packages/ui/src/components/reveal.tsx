import { useEffect, useState, type ReactNode } from 'react';
import { View } from 'react-native';
import Animated, { cubicBezier, useReducedMotion } from 'react-native-reanimated';

import { motion, settle } from '../theme/motion';

const curve = cubicBezier(...settle);

type RevealProps = {
  readonly open: boolean;
  readonly children: ReactNode;
};

function useLastShown(open: boolean, children: ReactNode, leavesFor: number) {
  const [last, setLast] = useState<ReactNode>(open ? children : null);
  if (open && last !== children) setLast(children);

  useEffect(() => {
    if (open) return undefined;
    const timer = setTimeout(() => setLast(null), leavesFor);
    return () => clearTimeout(timer);
  }, [open, leavesFor]);

  return open ? children : leavesFor === 0 ? null : last;
}

export function Reveal({ open, children }: RevealProps) {
  const duration = useReducedMotion() ? 0 : motion.standard;
  const shown = useLastShown(open, children, duration);
  const [openAtFirst] = useState(open);
  const [measured, setMeasured] = useState<number>();
  const natural = measured ?? (openAtFirst ? undefined : 0);
  return (
    <Animated.View
      aria-hidden={!open}
      style={{
        overflow: 'hidden',
        height: open ? natural : 0,
        opacity: open ? 1 : 0,
        transitionProperty: ['height', 'opacity'],
        transitionDuration: duration,
        transitionTimingFunction: curve,
      }}
    >
      <View onLayout={({ nativeEvent }) => setMeasured(nativeEvent.layout.height)}>{shown}</View>
    </Animated.View>
  );
}
