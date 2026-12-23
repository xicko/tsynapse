import {
  deliveryDetails,
  exactTime,
  expiryOf,
  formatBytes,
  percentOf,
  spanBetween,
  timeAgo,
} from './file-facts';
import { kindOf } from './file-kind';

const now = new Date(2026, 5, 15, 12, 0, 0).getTime();
const after = (milliseconds: number) => new Date(now + milliseconds).toISOString();
const minute = 60_000;
const hour = 60 * minute;
const day = 24 * hour;

test.each([
  [0, '0 B'],
  [1_023, '1023 B'],
  [1_024, '1 KB'],
  [1_536, '1.5 KB'],
  [1_048_575, '1 MB'],
  [64 * 1024 ** 3, '64 GB'],
  [5_000 * 1024 ** 4, '5000 TB'],
])('%d bytes are %s', (bytes, text) => {
  expect(formatBytes(bytes)).toBe(text);
});

test.each([
  [10_000, 'less than a minute'],
  [minute, '1 minute'],
  [119 * minute, '1 hour'],
  [3 * day, '3 days'],
  [60 * day, '2 months'],
  [800 * day, '2 years'],
])('%d ms are %s', (length, text) => {
  expect(spanBetween(now, now + length)).toBe(text);
});

test('a time in the past, just now and slightly in the future', () => {
  expect(timeAgo(after(-3 * hour), now)).toBe('3 hours ago');
  expect(timeAgo(after(-1_000), now)).toBe('just now');
  expect(timeAgo(after(5_000), now)).toBe('just now');
});

test('when a file expires', () => {
  expect(expiryOf({}, now)).toBeUndefined();
  expect(expiryOf({ expiresAt: after(2 * day) }, now)).toBe('Expires in 2 days');
  expect(expiryOf({ expiresAt: after(3 * day - 2_000) }, now)).toBe('Expires in 3 days');
  expect(expiryOf({ expiresAt: after(3 * day - 3 * hour) }, now)).toBe('Expires in 2 days');
  expect(expiryOf({ expiresAt: after(1_000) }, now)).toBe('Expires in less than a minute');
  expect(expiryOf({ expiresAt: after(-1) }, now)).toBe('Expires now');
});

test('a delivery that can come too late says so', () => {
  const file = { recipientId: 'desk-1', expiresAt: after(2 * day) };
  expect(deliveryDetails(file, 'desk', now)).toBe(
    'desk takes it as soon as it is connected, unless the file expires first.',
  );
  expect(deliveryDetails({ ...file, deliveryProblem: 'it is full' }, 'desk', now)).toBe(
    'desk could not take it: it is full. It tries again by itself, unless the file expires first.',
  );
  expect(deliveryDetails({ recipientId: 'desk-1' }, undefined, now)).toBe(
    'The computer takes it as soon as it is connected.',
  );
});

test('the exact time names the year only when it is another one', () => {
  expect(exactTime(new Date(2026, 0, 2, 3, 4, 5).toISOString(), now)).toBe('01/02 - 03:04:05');
  expect(exactTime(new Date(2025, 11, 31, 23, 59, 0).toISOString(), now)).toBe(
    '2025/12/31 - 23:59:00',
  );
});

test('progress is never shown as done before it is', () => {
  expect(percentOf(999, 1_000)).toBe(99);
  expect(percentOf(1_000, 1_000)).toBe(100);
  expect(percentOf(0, 0)).toBe(0);
});

test.each([
  ['photo.JPG', '', 'image'],
  ['clip', 'video/mp4', 'video'],
  ['archive.tar.gz', '', 'archive'],
  ['sheet', 'application/vnd.ms-excel', 'spreadsheet'],
  ['paper.pdf', 'application/octet-stream', 'pdf'],
  ['main.go', 'text/plain', 'code'],
  ['notes', 'text/plain', 'document'],
  ['drawing', 'image/svg+xml', 'image'],
  ['.gitignore', '', 'other'],
  ['', '', 'other'],
])('%s with the type %j is of the kind %s', (name, mediaType, kind) => {
  expect(kindOf(name, mediaType)).toBe(kind);
});
