import type { WakeHelp } from '@tsynapse/api';

import { createDevice } from '@/testing/device-fixture';

import { whoWakes, whyNobodyWakes } from './wake-help';

const devices = ['mini', 'book', 'desk'].map((id) => createDevice({ id }));
const asleep = (chance: WakeHelp['chance'], ...helpers: string[]) => ({
  wakeHelp: { chance, helpers },
});

test.each([
  ['likely', ['mini'], 'mini will wake it'],
  ['likely', ['mini', 'book'], 'mini and book will wake it'],
  ['likely', ['mini', 'book', 'desk'], 'mini and 2 other computers will wake it'],
  ['likely', [], 'A computer on its network will wake it'],
  ['unsure', ['book'], 'No computer on its network is on. book will try'],
  ['unsure', ['removed'], 'No computer on its network is on. Another computer will try'],
] as const)('%s through %j is said before the press', (chance, helpers, text) => {
  expect(whoWakes(asleep(chance, ...helpers), devices)).toBe(text);
  expect(whyNobodyWakes(asleep(chance, ...helpers))).toBeUndefined();
});

test.each([
  ['no-card', 'No network card of it is known'],
  ['no-node', 'No other computer is on that can wake it'],
  ['turned-off', 'Waking is turned off in the settings'],
] as const)('%s says why nobody can', (chance, text) => {
  expect(whoWakes(asleep(chance), devices)).toBe(text);
  expect(whyNobodyWakes(asleep(chance))).toBe(text);
});

test('an old hub says nothing about it', () => {
  expect(whoWakes({}, devices)).toBeUndefined();
  expect(whyNobodyWakes({})).toBeUndefined();
});
