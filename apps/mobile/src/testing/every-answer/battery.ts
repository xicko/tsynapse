import type { BatteryMoment } from '@tsynapse/api';

import { at, listOf } from './basics.ts';

const levels = [40, 55, 70, 85, 100, 97, 94, 91, 88, 85, 82, 64, 45, 42, 39, 36, 33];

const momentOf = (index: number): BatteryMoment => {
  const turn = index % 24;
  return { at: at(-60 * (167 - index)), level: levels[turn] ?? 30, charging: turn < 4 };
};

export const batteryAnswers = {
  '/devices/{deviceId}/battery-history': {
    from: at(-10_080),
    until: at(0),
    items: listOf(168, momentOf),
  },
} as const;
