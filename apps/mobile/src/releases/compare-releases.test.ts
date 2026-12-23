import { ageText, compareReleases } from './compare-releases';

const monday = '2026-12-21-0123456789ab';
const tuesday = '2026-12-22-0123456789ab';

test.each([
  [monday, monday, 'same'],
  [monday, tuesday, 'older'],
  [tuesday, monday, 'newer'],
  [monday, '2026-12-21-ba9876543210', 'other'],
  [undefined, monday, 'unknown'],
  [monday, undefined, 'unknown'],
  ['1.0.0', monday, 'unknown'],
  [monday, 'dev', 'unknown'],
] as const)('%s beside a hub with %s is %s', (own, hub, age) => {
  expect(compareReleases(own, hub)).toBe(age);
});

test('only a difference is worth a text', () => {
  expect(ageText('same')).toBeUndefined();
  expect(ageText('unknown')).toBeUndefined();
  expect(ageText('older')).toBe('This app is older than the hub.');
});
