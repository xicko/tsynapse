import { defaultConfig } from '@tamagui/config/v4';
import { Platform } from 'react-native';
import { createTamagui } from 'tamagui';

import { appFont } from './font';
import { themes } from './themes';
import { tokens } from './tokens';
import { transitions } from './transitions';

export const tamaguiConfig = createTamagui({
  ...defaultConfig,
  tokens,
  themes,
  fonts: { body: appFont, heading: appFont },
  defaultProps: { Button: Platform.OS === 'web' ? {} : { accessible: true } },
  animations: transitions,
});

type AppConfig = typeof tamaguiConfig;

declare module 'tamagui' {
  interface TamaguiCustomConfig extends AppConfig {}
}
