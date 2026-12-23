import {
  deliveryDetails,
  expiresSoon,
  expiryOf,
  formatBytes,
  percentOf,
  timeLeftOf,
} from './file-facts';
import { kindOf } from './file-kind';

const now = new Date(2026, 5, 15, 12, 0, 0).getTime();
const after = (milliseconds: number) => new Date(now + milliseconds).toISOString();
const hour = 60 * 60_000;
const day = 24 * hour;

test.each([
  [0, '0 B'],
  [999, '999 B'],
  [1_000, '1 KB'],
  [1_536, '1.54 KB'],
  [12_340, '12.3 KB'],
  [999_499, '999 KB'],
  [999_500, '1 MB'],
  [256_400_000_000, '256 GB'],
  [5_000 * 1000 ** 4, '5000 TB'],
])('%d bytes are %s', (bytes, text) => {
  expect(formatBytes(bytes)).toBe(text);
});

test('when a file expires', () => {
  expect(expiryOf({}, now)).toBeUndefined();
  expect(expiryOf({ expiresAt: after(2 * day) }, now)).toBe('Expires in 2 days');
  expect(expiryOf({ expiresAt: after(3 * day - 2_000) }, now)).toBe('Expires in 3 days');
  expect(expiryOf({ expiresAt: after(3 * day - 3 * hour) }, now)).toBe('Expires in 2 days');
  expect(expiryOf({ expiresAt: after(1_000) }, now)).toBe('Expires in less than a minute');
  expect(expiryOf({ expiresAt: after(-1) }, now)).toBe('Expires now');
});

test('only a file that goes within a day asks for attention', () => {
  expect(timeLeftOf({ expiresAt: after(6 * day) }, now)).toBe('6 days left');
  expect(timeLeftOf({ expiresAt: after(1_000) }, now)).toBe('less than a minute left');
  expect(timeLeftOf({}, now)).toBeUndefined();
  expect(expiresSoon({ expiresAt: after(6 * day) }, now)).toBe(false);
  expect(expiresSoon({ expiresAt: after(23 * hour) }, now)).toBe(true);
  expect(expiresSoon({}, now)).toBe(false);
});

test('a delivery that can come too late says so', () => {
  const file = { recipientId: 'desk-1', expiresAt: after(2 * day) };
  expect(deliveryDetails(file, 'desk', now)).toBe(
    'desk takes it as soon as it is connected, unless the file expires first.',
  );
  expect(deliveryDetails({ ...file, deliveryProblem: 'it is full' }, 'desk', now)).toBe(
    'desk could not take it: it is full. The hub keeps it for desk, unless the file expires first.',
  );
  expect(deliveryDetails({ recipientId: 'desk-1' }, undefined, now)).toBe(
    'The other device takes it as soon as it is connected.',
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
