import { createFont, isWeb } from 'tamagui';

import { letters } from './tokens';

export const appFont = createFont({
  family: isWeb
    ? 'Inter, -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, Helvetica, Arial, sans-serif'
    : 'Inter',
  ...letters,
  weight: {
    1: '100',
    2: '200',
    3: '300',
    4: '400',
    5: '500',
    6: '600',
    7: '700',
    8: '800',
    9: '900',
  },
  letterSpacing: {
    1: 0,
    2: 0,
    3: 0,
    4: 0,
    5: -0.1,
    6: -0.2,
    7: -0.3,
    8: -0.4,
    9: -0.5,
    10: -0.6,
    11: -0.7,
    12: -0.8,
    13: -0.9,
    14: -1.0,
    15: -1.2,
    16: -1.5,
  },
  face: {
    100: { normal: 'Inter_300Light' },
    200: { normal: 'Inter_300Light' },
    300: { normal: 'Inter_300Light' },
    400: { normal: 'Inter_400Regular' },
    500: { normal: 'Inter_500Medium' },
    600: { normal: 'Inter_600SemiBold' },
    700: { normal: 'Inter_700Bold' },
    800: { normal: 'Inter_700Bold' },
    900: { normal: 'Inter_700Bold' },
  },
});

export const headerFontFamily = isWeb ? 'Inter' : 'Inter_400Regular';
