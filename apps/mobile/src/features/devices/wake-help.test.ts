import type { WakeHelp } from '@tsynapse/api';

import { createDevice } from '@/testing/device-fixture';

import { whoIsMissing, whoWakes, whyNobodyWakes } from './wake-help';

const devices = ['mini', 'book', 'desk'].map((id) => createDevice({ id }));
const now = Date.parse('2026-01-02T12:00:00Z');
const asleep = (chance: WakeHelp['chance'], ...helpers: string[]) => ({
  displayName: 'attic',
  wakeHelp: { chance, helpers },
});
const lonely = (
  chance: WakeHelp['chance'],
  lastBeside: Partial<NonNullable<WakeHelp['lastBeside']>> = {},
  ...helpers: string[]
) => ({
  displayName: 'attic',
  wakeHelp: {
    chance,
    helpers,
    lastBeside: {
      deviceId: 'mini',
      seenAt: '2026-01-02T10:00:00Z',
      stillThere: false,
      ...lastBeside,
    },
  },
});

test.each([
  ['likely', ['mini'], 'mini will wake it'],
  ['likely', ['mini', 'book'], 'mini and book will wake it'],
  ['likely', ['mini', 'book', 'desk'], 'mini and 2 other computers will wake it'],
  ['likely', [], 'A computer on its network will wake it'],
  ['unsure', ['book'], 'No computer in the network of attic is on. book will try'],
  ['unsure', ['removed'], 'No computer in the network of attic is on. Another computer will try'],
] as const)('%s through %j is said before the press', (chance, helpers, text) => {
  expect(whoWakes(asleep(chance, ...helpers), devices, now)).toBe(text);
  expect(whyNobodyWakes(asleep(chance, ...helpers))).toBeUndefined();
});

test.each([
  ['no-card', 'No network card of it is known'],
  ['no-node', 'No other computer is on that can wake it'],
  ['turned-off', 'Waking is turned off in the settings'],
] as const)('%s says why nobody can', (chance, text) => {
  expect(whoWakes(asleep(chance), devices, now)).toBe(text);
  expect(whyNobodyWakes(asleep(chance))).toBe(text);
});

test('an old hub says nothing about it', () => {
  expect(whoWakes({ displayName: 'attic' }, devices, now)).toBeUndefined();
  expect(whyNobodyWakes({})).toBeUndefined();
});

test('the computer that was last on its network is named', () => {
  const alone = 'No computer in the network of attic is on. Last seen there: mini, 2 h ago';
  expect(whoWakes(lonely('no-node'), devices, now)).toBe(alone);
  expect(whoWakes(lonely('unsure', {}, 'book'), devices, now)).toBe(`${alone}. book will try`);
  expect(whyNobodyWakes(lonely('no-node'))).toBe('No other computer is on that can wake it');
});

test('a computer that is on there without its node says so', () => {
  expect(whoWakes(lonely('no-node', { stillThere: true }), devices, now)).toBe(
    'mini is on in the network of attic, but tsyn node does not answer there',
  );
});

test('a computer that this app does not know is not named', () => {
  expect(whoIsMissing(lonely('no-node', { deviceId: 'gone' }), devices, now)).toBeUndefined();
  expect(whoIsMissing(asleep('no-node'), devices, now)).toBeUndefined();
});
