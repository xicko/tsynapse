import { computerName, folderName, policies, policyInShort, providerName } from './names';
import { clockTime, timeAgo, timeLeft } from './time';

test.each([
  ['/home/me/projects/shop', 'shop'],
  ['/home/me/projects/shop/', 'shop'],
  ['C:\\Users\\me\\game', 'game'],
  ['/', '/'],
  ['/home/me/\u202Egnp', '\\u{202E}gnp'],
])('the folder %j is called %j', (directory, name) => {
  expect(folderName(directory)).toBe(name);
});

test('a computer goes by the first part of its name, and unknown agents by their own', () => {
  expect(computerName({ name: 'desk.example.ts.net' })).toBe('desk');
  expect(computerName({ name: 'desk' })).toBe('desk');
  expect(computerName({ name: '.odd' })).toBe('.odd');
  expect(providerName('codex')).toBe('Codex');
  expect(providerName('another')).toBe('another');
});

test('asking is the first choice of what an agent may do', () => {
  expect(policies[0].value).toBe('ask');
  expect(policyInShort('read_only')).toBe('only reads');
});

describe('times', () => {
  const now = Date.parse('2026-01-10T12:00:00Z');

  test.each([
    ['2026-01-10T12:00:30Z', 'just now'],
    ['2026-01-10T11:59:01Z', 'just now'],
    ['2026-01-10T11:01:00Z', '59 min ago'],
    ['2026-01-09T12:01:00Z', '23 h ago'],
    ['2026-01-04T12:00:00Z', '6 d ago'],
  ])('%s was %s', (at, text) => {
    expect(timeAgo(at, now)).toBe(text);
  });

  test.each([
    ['2026-01-10T12:10:00Z', '10:00'],
    ['2026-01-10T12:00:09.2Z', '0:10'],
    ['2026-01-10T12:00:00Z', undefined],
    ['2026-01-10T11:00:00Z', undefined],
  ])('until %s there is %s left', (until, text) => {
    expect(timeLeft(until, now)).toBe(text);
  });

  test('an event of another day says which day', () => {
    const today = new Date();
    const earlier = new Date(today.getTime() - 5 * 24 * 60 * 60_000);
    expect(clockTime(today.toISOString())).not.toContain(',');
    expect(clockTime(earlier.toISOString())).toContain(`${earlier.getDate()},`);
  });
});
