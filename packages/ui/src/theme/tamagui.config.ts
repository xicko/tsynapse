import { createAnimations } from '@tamagui/animations-moti';
import { defaultConfig } from '@tamagui/config/v4';
import { Platform } from 'react-native';
import { createTamagui } from 'tamagui';

import { appFont } from './font';
import { themes } from './themes';
import { tokens } from './tokens';

export const tamaguiConfig = createTamagui({
  ...defaultConfig,
  tokens,
  themes,
  fonts: { body: appFont, heading: appFont },
  defaultProps: { Button: Platform.OS === 'web' ? {} : { accessible: true } },
  animations: createAnimations({
    fast: { type: 'timing', duration: 100 },
    medium: { type: 'timing', duration: 160 },
    slow: { type: 'timing', duration: 220 },
  }),
});

type AppConfig = typeof tamaguiConfig;

declare module 'tamagui' {
  interface TamaguiCustomConfig extends AppConfig {}
}
