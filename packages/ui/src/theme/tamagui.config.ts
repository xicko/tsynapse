import { createAnimations } from '@tamagui/animations-moti';
import { defaultConfig } from '@tamagui/config/v4';
import { Platform } from 'react-native';
import { Easing } from 'react-native-reanimated';
import { createTamagui } from 'tamagui';

import { appFont } from './font';
import { motion, settle } from './motion';
import { themes } from './themes';
import { tokens } from './tokens';
import { useTransitions } from './transitions';

const settleOut = Easing.bezier(...settle);

const withMoti = createAnimations({
  quick: { type: 'timing', duration: motion.quick, easing: settleOut },
  standard: { type: 'timing', duration: motion.standard, easing: settleOut },
  relaxed: { type: 'timing', duration: motion.relaxed, easing: settleOut },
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
  animations: Platform.OS === 'web' ? withMoti : withTransitions,
});

type AppConfig = typeof tamaguiConfig;

declare module 'tamagui' {
  interface TamaguiCustomConfig extends AppConfig {}
}
