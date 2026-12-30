import { Platform } from 'react-native';

import { focusRing } from './focus-ring';

const plainOnAndroid =
  Platform.OS === 'android'
    ? ({ importantForAutofill: 'no', underlineColorAndroid: 'transparent' } as const)
    : {};

export const typedLook = {
  ...plainOnAndroid,
  fontSize: '$4',
  focusVisibleStyle: focusRing,
} as const;

export const bareLook = {
  borderWidth: 0,
  bg: 'transparent',
  focusVisibleStyle: { outlineWidth: 0 },
} as const;

export function fieldEdge(isWrong: boolean) {
  const borderColor = isWrong ? '$danger' : '$borderColor';
  return { borderWidth: '$line.hairline', borderColor, hoverStyle: { borderColor } } as const;
}
