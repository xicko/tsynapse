import { Platform } from 'react-native';

import { faded } from '../theme/faded';

export const readAsOne = Platform.OS === 'web' ? {} : { accessible: true };

export const reachable = Platform.OS === 'web' ? {} : { accessible: true, focusable: true };

export const fullTarget = Platform.OS === 'web' ? {} : { hitSlop: 2 };

export const withoutPointer = Platform.OS === 'web' ? ({ pointerEvents: 'none' } as const) : {};

export const offLook = (disabled: boolean) =>
  disabled ? { opacity: faded.off, ...withoutPointer } : { opacity: 1 };

export function describedBy(id: string, words: string | undefined) {
  if (!words) return {};
  return Platform.OS === 'web' ? { 'aria-describedby': id } : { accessibilityHint: words };
}

export const labels = (fieldId: string): object =>
  Platform.OS === 'web' ? { tag: 'label', htmlFor: fieldId } : {};

export const shortWait = 150;

export const fromTheStart = { text: Platform.OS === 'web' ? 'start' : 'left' } as const;

export const wordsFromTheStart: object =
  Platform.OS === 'web' ? { style: { textAlign: 'start' } } : {};
