import { useEffect } from 'react';
import { Easing, useSharedValue, withTiming } from 'react-native-reanimated';

import { motion, settle } from '../theme/motion';

const calmly = { duration: motion.quick, easing: Easing.bezier(...settle) };

export function useSettledShare(wanted: number, isHeld: boolean) {
  const share = useSharedValue(wanted);
  useEffect(() => {
    if (!isHeld) share.set(withTiming(wanted, calmly));
  }, [isHeld, share, wanted]);
  return share;
}
