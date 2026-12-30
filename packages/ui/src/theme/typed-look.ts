import { Platform } from 'react-native';

import { focusRing } from './focus-ring';

const keptFromPasswordManagers =
  Platform.OS === 'android' ? ({ importantForAutofill: 'no' } as const) : {};

export const typedLook = {
  ...keptFromPasswordManagers,
  fontSize: '$4',
  focusVisibleStyle: focusRing,
} as const;

export function fieldEdge(isWrong: boolean) {
  const borderColor = isWrong ? '$danger' : '$borderColor';
  return { borderWidth: '$line.hairline', borderColor, hoverStyle: { borderColor } } as const;
}
