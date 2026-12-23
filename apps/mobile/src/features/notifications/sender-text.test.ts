import type { NotificationSender } from '@tsynapse/api';

import { senderFacts, senderProblem } from './sender-text';

const now = new Date(2026, 0, 9, 12, 0).getTime();
const hours = (count: number) => new Date(now - count * 3_600_000).toISOString();

const sender: NotificationSender = {
  deviceId: 'phone',
  state: 'ok',
  stateSince: hours(100),
  waiting: 0,
  leftOut: 0,
  lastShownAt: hours(1),
  lastHeardAt: hours(1),
};

test('a device that works is no problem', () => {
  expect(senderFacts(sender, true, now)).toEqual({ state: 'Sent to the hub, last one 1 h ago' });
  expect(senderProblem(sender, true, now)).toBeUndefined();
});

test.each([
  ['no-access', /^Notification access is off since /],
  ['reader-failed', /^The system hands over no notifications since /],
] as const)('%s is a problem, also while the device is offline', (state, text) => {
  expect(senderProblem({ ...sender, state }, false, now)).toMatch(text);
});

test('what the owner switched off is no problem', () => {
  const off = { ...sender, state: 'off', lastHeardAt: hours(100) } as const;
  expect(senderFacts(off, true, now).state).toBe('Switched off on this device');
  expect(senderProblem(off, true, now)).toBeUndefined();
});

test('silence counts only while the device is online', () => {
  const silent = { ...sender, lastHeardAt: hours(27) };
  expect(senderProblem(silent, true, now)).toMatch(/^Nothing heard since /);
  expect(senderProblem(silent, false, now)).toBeUndefined();
  expect(senderProblem({ ...sender, lastHeardAt: hours(25) }, true, now)).toBeUndefined();
});

test('names what waits and what was left out', () => {
  const facts = senderFacts(
    { ...sender, waiting: 312, waitingSince: hours(48), leftOut: 40, leftOutSince: hours(48) },
    true,
    now,
  );
  expect(facts.waiting).toContain('312 wait on the device, the oldest from Wed ');
  expect(facts.leftOut).toContain('40 were left out since Wed ');
});
