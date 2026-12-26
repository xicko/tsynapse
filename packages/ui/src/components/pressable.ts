import { Platform } from 'react-native';

export const reachable = Platform.OS === 'web' ? {} : { accessible: true };

export const unavailable = 0.45;

export const focusRing = {
  outlineColor: '$outlineColor',
  outlineStyle: 'solid',
  outlineWidth: 2,
} as const;
