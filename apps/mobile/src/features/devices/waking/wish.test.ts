import { createDevice } from '@/testing/device-fixture';

import { canBeWoken } from './can-be-woken';
import { judge, lateText, makeWish, progressOf, settlesWithin, wishLasts, type Seen } from './wish';

const start = Date.parse('2026-01-02T03:00:00Z');
const at = (seconds: number) => new Date(start + seconds * 1_000).toISOString();
const asleep = (overrides: Parameters<typeof createDevice>[0] = {}) =>
  createDevice({
    id: 'desk',
    os: 'linux',
    online: false,
    config: { macAddress: '00:00:5e:00:53:01' },
    wakeHelp: { chance: 'likely', helpers: ['mini'] },
    ...overrides,
  });

function judged(seen: Partial<Seen>, arrivedAt?: number, before = asleep()) {
  const wish = makeWish(['desk'], { now: start, about: 'a terminal', devices: [before] });
  const usual: Seen = {
    now: start + 40_000,
    about: 'a terminal',
    here: true,
    devices: [asleep()],
    isReady: () => false,
    missing: 'tsynapse does not answer there.',
  };
  return judge(arrivedAt === undefined ? wish : { ...wish, arrivedAt }, { ...usual, ...seen });
}

const failedAt = (startedAt: string) =>
  asleep({ lastWake: { startedAt, finishedAt: at(100), cameOnline: false, sure: true } });

describe('what happens to a wish', () => {
  test('it waits, and is done once when everything is there', () => {
    expect(judged({})).toEqual({ does: 'wait' });
    expect(judged({ isReady: () => true })).toEqual({ does: 'go' });
  });

  test('it ends when its page is left', () => {
    expect(judged({ here: false, isReady: () => true })).toEqual({ does: 'leave' });
  });

  test('it ends when something else is asked now', () => {
    expect(judged({ about: 'another', isReady: () => true })).toMatchObject({
      does: 'stop',
      ending: { tone: 'hint' },
    });
  });

  test.each([
    ['after a long time', start + wishLasts + 1],
    ['when the clock was set back', start - 1_000],
  ])('%s nothing starts by itself', (_, now) => {
    const late = { does: 'stop', ending: { tone: 'late', ids: ['desk'] } };
    expect(judged({ now, isReady: () => true })).toEqual(late);
    expect(judged({ now })).toEqual(late);
  });

  test('the app then asks again', () => {
    const again = 'You asked a while ago, so nothing starts by itself. Press again.';
    const seen = { devices: [asleep()], isReady: () => false };
    expect(lateText(['desk'], seen)).toBe(again);
    expect(lateText(['desk'], { ...seen, isReady: () => true })).toBe(`desk is on now. ${again}`);
  });

  test('a wake that failed ends it, but not one from before', () => {
    expect(judged({ devices: [failedAt(at(1))] })).toMatchObject({
      does: 'stop',
      ending: {
        ids: ['desk'],
        tone: 'problem',
        text: expect.stringMatching(/^desk did not come online within 3 minutes/) as string,
      },
    });
    const before = failedAt(at(-600));
    expect(judged({ devices: [before] }, undefined, before)).toEqual({ does: 'wait' });
  });

  test('a computer that is on without its node gets a minute', () => {
    const devices = [asleep({ online: true })];
    expect(judged({ devices })).toEqual({ does: 'arrive' });
    expect(judged({ devices }, start + 30_000)).toEqual({ does: 'wait' });
    expect(judged({ devices, now: start + 31_000 + settlesWithin }, start + 30_000)).toEqual({
      does: 'stop',
      ending: {
        ids: ['desk'],
        tone: 'problem',
        text: 'desk is on, but tsynapse does not answer there.',
      },
    });
  });
});

test('how it goes is said calmly', () => {
  const wish = { ids: ['desk'] };
  const isReady = () => false;
  expect(progressOf(wish, { devices: [asleep()], isReady })).toBe(
    'Waiting for desk. It can take up to 3 minutes.',
  );
  const lastWake = { startedAt: at(1), cameOnline: false, sure: false };
  expect(progressOf(wish, { devices: [asleep({ lastWake })], isReady })).toMatch(
    /No computer that is on shares its network/,
  );
  expect(progressOf(wish, { devices: [asleep({ online: true })], isReady })).toBe(
    'desk is on. Waiting for tsynapse there.',
  );
});

describe('which computer is offered for waking', () => {
  test('one that is off and that somebody can wake', () => {
    expect(canBeWoken(asleep())).toBe(true);
    expect(canBeWoken(asleep({ wakeHelp: { chance: 'unsure', helpers: [] } }))).toBe(true);
    const lastWake = { startedAt: at(1), cameOnline: false, sure: true };
    expect(canBeWoken(asleep({ wakeHelp: { chance: 'no-node', helpers: [] }, lastWake }))).toBe(
      true,
    );
  });

  test.each([
    ['the computer of the hub', { hostsHub: true }],
    ['this device', { current: true }],
    ['one that is on', { online: true }],
    ['one that nobody can wake', { wakeHelp: { chance: 'no-node', helpers: [] } }],
    ['one without a known network card', { config: {} }],
  ] satisfies [string, Parameters<typeof createDevice>[0]][])('never %s', (_, overrides) => {
    expect(canBeWoken(asleep(overrides))).toBe(false);
  });

  test('never one that is not known', () => {
    expect(canBeWoken(undefined)).toBe(false);
  });
});
