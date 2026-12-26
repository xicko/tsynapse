import { createAnimations } from '@tamagui/animations-css';

import { motion, settle } from './motion';

const curve = `cubic-bezier(${settle.join(', ')})`;

export const inCss = createAnimations({
  quick: `${motion.quick}ms ${curve}`,
  standard: `${motion.standard}ms ${curve}`,
  relaxed: `${motion.relaxed}ms ${curve}`,
});
