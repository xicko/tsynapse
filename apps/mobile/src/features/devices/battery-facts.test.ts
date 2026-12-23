import { batteryState } from './battery-facts';

const now = Date.parse('2026-01-02T12:00:00Z');

test.each([
  [31, '2026-01-02T11:59:00Z', 'good'],
  [30, '2026-01-02T11:59:00Z', 'low'],
  [5, '2026-01-02T06:01:00Z', 'low'],
  [5, '2026-01-02T06:00:00Z', 'old'],
  [90, '2025-12-02T12:00:00Z', 'old'],
])('%i%% measured at %s is %s', (level, measuredAt, state) => {
  expect(batteryState({ level, charging: false, measuredAt }, now)).toBe(state);
});
