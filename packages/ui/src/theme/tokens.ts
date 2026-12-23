import { black, white } from './palette';

const steps = {
  0: 0,
  0.5: 2,
  1: 4,
  1.5: 6,
  2: 8,
  2.5: 10,
  3: 12,
  3.5: 14,
  4: 16,
  5: 24,
  6: 32,
  7: 40,
  8: 48,
  9: 64,
  10: 80,
  11: 96,
  12: 128,
} as const;

const space = {
  ...steps,
  '-0.5': -2,
  '-1': -4,
  '-1.5': -6,
  '-2': -8,
  '-3': -12,
  '-4': -16,
  '-5': -24,
  true: 16,
} as const;

const radius = {
  0: 0,
  1: 4,
  2: 6,
  3: 8,
  4: 12,
  5: 16,
  6: 20,
  7: 24,
  round: 999,
  true: 12,
} as const;

const zIndex = { 0: 0, 1: 10, 2: 20, 3: 30, 4: 40, 5: 50, true: 0 } as const;

export const tokens = {
  color: { white, black },
  space,
  size: { ...steps, true: 44 },
  radius,
  zIndex,
};
