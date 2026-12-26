import { cubicBezier, Easing } from 'react-native-reanimated';

import { settle } from './motion';

export const settleCurve = cubicBezier(...settle);
export const settleEasing = Easing.bezier(...settle);
