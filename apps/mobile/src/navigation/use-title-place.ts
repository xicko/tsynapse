import { motion, settle } from '@tsynapse/ui';
import { Platform } from 'react-native';
import { useReducedMotion } from 'react-native-reanimated';

import { useHasSidebar } from './layout-store';

const sliding = {
  transitionProperty: 'flex-grow',
  transitionDuration: `${motion.standard}ms`,
  transitionTimingFunction: `cubic-bezier(${settle.join()})`,
} as object;

export function useTitlePlace() {
  const isCalm = useReducedMotion();
  const headerTitleAlign = useHasSidebar() ? 'left' : 'center';
  return {
    headerTitleAlign,
    ...(Platform.OS === 'web' && !isCalm ? { headerLeftContainerStyle: sliding } : {}),
  } as const;
}
