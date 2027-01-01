import { storage, storageKeys } from '@/storage/storage';

import {
  forgetPlace,
  lastTook,
  mayAsk,
  placeBeforeUpdate,
  rememberLater,
  rememberPlace,
  rememberStart,
} from './update-memory';

const anHour = 60 * 60_000;
const now = 1_800_000_000_000;
const release = '2026-12-24-ba9876543210';

beforeEach(() => storage.clearAll());

test('a clock that was set back does not silence the question', () => {
  rememberLater(release, now);
  expect(mayAsk({ release, cameAt: now - anHour }, now - anHour)).toBe(true);
  expect(mayAsk({ release, cameAt: now - anHour }, now)).toBe(false);
});

test('the later one of two answers counts', () => {
  rememberLater(release, now - 2 * anHour);
  expect(mayAsk({ release, cameAt: now }, now)).toBe(true);
  expect(mayAsk({ release, cameAt: now, putOffAt: now - 1 }, now)).toBe(false);
});

test('the app opens where it was only soon after an update', () => {
  expect(placeBeforeUpdate(now)).toBeUndefined();
  rememberPlace('/agents/sessions/s1', now);
  expect(placeBeforeUpdate(now + 60_000)).toBe('/agents/sessions/s1');
  expect(placeBeforeUpdate(now + anHour)).toBeUndefined();
  forgetPlace();
  expect(placeBeforeUpdate(now)).toBeUndefined();
  storage.set(storageKeys.updatePlace, '{"path":"https://example.com","at":1800000000000}');
  expect(placeBeforeUpdate(now)).toBeUndefined();
});

test('the time of an update is measured once, and only when it came', () => {
  rememberStart(release, now);
  expect(lastTook('2026-12-22-0123456789ab', now + 20_000)).toBeUndefined();
  expect(lastTook(release, now + 40_000)).toBe(40_000);
  expect(lastTook(release, now + 90_000)).toBe(40_000);
  rememberStart(release, now);
  expect(lastTook(release, now + 2 * anHour)).toBe(40_000);
});
