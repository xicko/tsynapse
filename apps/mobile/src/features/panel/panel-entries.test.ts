import type { Clip, PinnedClip } from '@tsynapse/api';

import { canBePinned, lineOf, listsOf } from './panel-entries';

const now = Date.parse('2026-01-02T12:00:00Z');
const from = { deviceId: 'desk', deviceName: 'desk' };

const clip = (id: string, text: string, part: Partial<Clip> = {}): Clip => ({
  id,
  text,
  copiedAt: '2026-01-02T11:59:00Z',
  expiresAt: '2026-01-03T11:59:00Z',
  ...from,
  ...part,
});
const pin = (id: string, text: string): PinnedClip => ({
  id,
  text,
  pinnedAt: '2026-01-01T00:00:00Z',
  ...from,
});

const clips = [
  clip('1', 'Buy milk'),
  clip('2', 'secret 482913', { sensitive: true }),
  clip('3', 'Too old', { expiresAt: '2026-01-02T11:59:59Z' }),
  clip('4', 'Kept text'),
];

function ids(typed: string) {
  const pins = [pin('a', 'Kept text'), pin('b', 'Milk for two')];
  const lists = listsOf({ pins, clips, typed, now, nameOf: () => 'Desk' });
  return [lists.pinned, lists.copied].map((entries) => entries.map(({ id }) => id));
}

test('a pinned text is listed once, and one that is over not at all', () => {
  expect(ids('')).toEqual([
    ['a', 'b'],
    ['1', '2'],
  ]);
});

test('every typed word has to be in a text, and a secret is never found', () => {
  expect(ids('milk')).toEqual([['b'], ['1']]);
  expect(ids('two  MILK')).toEqual([['b'], []]);
  expect(ids('secret')).toEqual([[], []]);
  expect(ids('482913')).toEqual([[], []]);
});

test('a secret is never in the line that is shown', () => {
  const { copied } = listsOf({ pins: [], clips, typed: '', now, nameOf: () => 'Desk' });
  const secret = copied.find(({ id }) => id === '2');
  expect(secret?.isSensitive).toBe(true);
  expect(secret?.line).not.toContain('4829');
});

test('a picture is found by its kind and is never pinned', () => {
  const size = { width: 1200, height: 800, sizeBytes: 1_200_000 };
  const picture = clip('5', '', { picture: { mediaType: 'image/png', ...size } });
  const found = (typed: string) =>
    listsOf({ pins: [], clips: [picture, ...clips], typed, now, nameOf: () => 'Desk' }).copied;
  expect(found('')[0]?.line).toBe('Picture, 1.2 MB');
  expect(found('pict').map(({ id }) => id)).toEqual(['5']);
  expect(found('').map(canBePinned)).toEqual([false, true, false, true]);
});

test('a text of several lines becomes one short line', () => {
  expect(lineOf('  first\n\n  second\tthird ')).toBe('first second third');
  expect(lineOf('a'.repeat(5000))).toHaveLength(200);
});
