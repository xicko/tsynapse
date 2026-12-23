import { keyWarning } from './device-key';

const now = Date.parse('2026-01-02T03:04:05Z');
const inDays = (days: number) => new Date(now + days * 86_400_000).toISOString();

test.each([
  [undefined, undefined],
  [15, undefined],
  [14, 'Key expires in 14 days'],
  [8.1, 'Key expires in 9 days'],
  [1, 'Key expires within a day'],
  [-1, 'Key expired'],
])('a key with %s days left gives %s', (left, warning) => {
  const keyExpiresAt = left === undefined ? undefined : inDays(left);
  expect(keyWarning({ keyExpiresAt }, now)).toBe(warning);
});

test('Tailscale can end a key before its date', () => {
  expect(keyWarning({ keyExpired: true, keyExpiresAt: inDays(100) }, now)).toBe('Key expired');
});
