import { Platform } from 'react-native';

export const reachable = Platform.OS === 'web' ? {} : { accessible: true };

export const unavailable = 0.45;

const withoutPointer = Platform.OS === 'web' ? ({ pointerEvents: 'none' } as const) : {};

export const offLook = (disabled: boolean) =>
  disabled ? { opacity: unavailable, ...withoutPointer } : { opacity: 1 };

export const shortWait = 150;

export const fromTheStart = { text: Platform.OS === 'web' ? 'start' : 'left' } as const;

export const focusRing = {
  outlineColor: '$outlineColor',
  outlineStyle: 'solid',
  outlineWidth: 2,
} as const;
