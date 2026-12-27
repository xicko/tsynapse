import { Platform } from 'react-native';

import { focusRing } from '../theme/focus-ring';

const fullTarget = Platform.OS === 'web' ? {} : { hitSlop: 2 };

export const pressedLook = {
  ...fullTarget,
  tag: 'button',
  items: 'center',
  justify: 'space-between',
  gap: '$2',
  width: '100%',
  minH: '$true',
  px: '$3.5',
  py: '$2',
  borderWidth: '$line.hairline',
  borderColor: '$borderColor',
  rounded: '$4',
  bg: '$field',
  cursor: 'pointer',
  hoverStyle: { borderColor: '$borderStrong' },
  pressStyle: { bg: '$surfacePress' },
  focusVisibleStyle: focusRing,
} as const;
