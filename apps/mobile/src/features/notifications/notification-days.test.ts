import type { Notification } from '@tsynapse/api';

import { notificationRows } from './notification-days';

const now = new Date(2026, 2, 11, 14, 37).getTime();
const at = (day: number, hour: number) => new Date(2026, 2, day, hour).toISOString();

const mirrored = (id: string, part: Partial<Notification> = {}): Notification => ({
  id,
  deviceId: 'phone',
  platform: 'android',
  appId: 'com.example.chat',
  title: 'Weekend',
  body: `Body ${id}`,
  postedAt: at(11, 12),
  ...part,
});

function drawn(notifications: readonly Notification[], opened: readonly string[] = []) {
  return notificationRows(notifications, new Set(opened), now).map((row) => {
    if ('day' in row) return `# ${row.day}`;
    const { notification, folded, unfolded, first, last } = row;
    const marks = [
      first ? 'first' : '',
      last ? 'last' : '',
      folded.length > 0 ? `+${folded.length}` : '',
      unfolded.length > 0 ? `folds ${unfolded.join('')}` : '',
    ];
    return [notification.id, ...marks.filter(Boolean)].join(' ');
  });
}

test('each day has a heading and its own group', () => {
  const list = [
    mirrored('4', { title: 'Kim' }),
    mirrored('3', { postedAt: at(11, 1) }),
    mirrored('2', { postedAt: at(10, 23) }),
    mirrored('1', { postedAt: at(2, 9) }),
  ];
  expect(drawn(list)).toEqual([
    '# Today',
    '4 first',
    '3 last',
    '# Yesterday',
    '2 first last',
    '# Mon 2 Mar',
    '1 first last',
  ]);
});

test('neighbours of one chat take one row until it is unfolded', () => {
  const list = [mirrored('4'), mirrored('3'), mirrored('2'), mirrored('1', { title: 'Kim' })];
  expect(drawn(list)).toEqual(['# Today', '4 first +2', '1 last']);
  expect(drawn(list, ['4'])).toEqual(['# Today', '4 first', '3', '2 folds 432', '1 last']);
});

test('a chat stays unfolded when a newer message arrives or older ones are read', () => {
  const list = [mirrored('5'), mirrored('4'), mirrored('3'), mirrored('2')];
  expect(drawn(list, ['4'])).toEqual(['# Today', '5 first', '4', '3', '2 last folds 5432']);
});

test.each<[string, Partial<Notification>]>([
  ['another device', { deviceId: 'tablet' }],
  ['another app', { appId: 'com.example.mail' }],
  ['another title', { title: 'Kim' }],
  ['another conversation', { conversation: 'Neighbours' }],
  ['another day', { postedAt: at(10, 12) }],
])('%s is not folded', (_, part) => {
  expect(drawn([mirrored('2'), mirrored('1', part)]).join()).not.toContain('+');
});

test('members of one conversation are folded whoever wrote', () => {
  const group = { conversation: 'Neighbours' };
  const list = [
    mirrored('2', { ...group, title: 'Kim' }),
    mirrored('1', { ...group, title: 'Alex' }),
  ];
  expect(drawn(list)).toEqual(['# Today', '2 first last +1']);
});

test('no two rows have the same key', () => {
  const list = [mirrored('3'), mirrored('2', { postedAt: at(10, 1) }), mirrored('1')];
  const keys = notificationRows(list, new Set(), now).map(({ key }) => key);
  expect(new Set(keys).size).toBe(keys.length);
});

test('a day keeps its heading when its newest notification goes', () => {
  const list = [mirrored('2', { title: 'Kim' }), mirrored('1')];
  const [before] = notificationRows(list, new Set(), now);
  const [after] = notificationRows(list.slice(1), new Set(), now);
  expect(after?.key).toBe(before?.key);
});

test('a day that comes twice has a heading of its own each time', () => {
  const list = [mirrored('3'), mirrored('2', { postedAt: at(10, 23) }), mirrored('1')];
  const keys = notificationRows(list, new Set(), now).map(({ key }) => key);
  expect(new Set(keys).size).toBe(keys.length);
});
