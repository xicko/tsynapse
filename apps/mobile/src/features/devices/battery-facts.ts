import type { Battery } from '@tsynapse/api';

const freshFor = 6 * 60 * 60_000;
const lowLevel = 30;

export type BatteryState = 'low' | 'good' | 'old';

export function batteryState({ level, measuredAt }: Battery, now: number): BatteryState {
  if (now - Date.parse(measuredAt) >= freshFor) return 'old';
  return level > lowLevel ? 'good' : 'low';
}
