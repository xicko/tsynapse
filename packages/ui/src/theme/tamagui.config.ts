import { defaultConfig } from '@tamagui/config/v4';
import { Platform } from 'react-native';
import { createTamagui } from 'tamagui';

import { settleEasing } from './curves';
import { appFont } from './font';
import { motion } from './motion';
import { themes } from './themes';
import { tokens } from './tokens';
import { useTransitions } from './transitions';

const withMoti = createAnimations({
  quick: { type: 'timing', duration: motion.quick, easing: settleEasing },
  standard: { type: 'timing', duration: motion.standard, easing: settleEasing },
  relaxed: { type: 'timing', duration: motion.relaxed, easing: settleEasing },
});

const withTransitions: typeof withMoti = {
  ...withMoti,
  usePresence: () => [true, null, null],
  useAnimations: useTransitions,
};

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
