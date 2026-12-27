import type { Note } from '@tsynapse/api';

import { noteRows } from './note-rows';

const now = new Date(2026, 5, 10, 12).getTime();

function note(id: string, deviceId: string, minutesAgo: number): Note {
  const createdAt = new Date(now - minutesAgo * 60_000).toISOString();
  return { id, deviceId, deviceName: deviceId, body: id, createdAt };
}

const summary = (notes: readonly Note[]) =>
  noteRows(notes, now).map((row) => {
    if ('day' in row) return row.day;
    if (!('note' in row)) return 'waiting';
    return `${row.startsRun ? '[' : ''}${row.note.id}${row.endsRun ? ']' : ''}`;
  });

test('notes of one device close together are one run, newest first', () => {
  expect(
    summary([
      note('5', 'phone', 1),
      note('4', 'phone', 5),
      note('3', 'desk', 6),
      note('2', 'desk', 90),
    ]),
  ).toEqual(['5]', '[4', '[3]', '[2]', 'Today']);
});

test('each day has its name above its oldest note', () => {
  expect(
    summary([note('3', 'phone', 5), note('2', 'phone', 24 * 60), note('1', 'phone', 24 * 60 + 5)]),
  ).toEqual(['[3]', 'Today', '2]', '[1', 'Yesterday']);
});

test('a message that did not arrive ends its run before a newer one that did', () => {
  const sent = (id: string, minutesAgo: number, arrived: boolean): Note => ({
    ...note(id, 'phone', minutesAgo),
    recipientId: 'desk',
    ...(arrived ? { deliveredAt: new Date(now).toISOString() } : {}),
  });
  expect(summary([sent('3', 1, true), sent('2', 2, true), sent('1', 3, false)])).toEqual([
    '3]',
    '[2',
    '[1]',
    'Today',
  ]);
  expect(summary([sent('2', 1, false), sent('1', 2, true)])).toEqual(['2]', '[1', 'Today']);
});

test('no notes, no rows', () => {
  expect(noteRows([], now)).toEqual([]);
});

test('a note that was sent keeps the place it had while it waited', () => {
  const sentAs = new Map([['stored', 'waiting']]);
  const [row] = noteRows([note('stored', 'phone', 1)], now, sentAs);
  expect(row?.key).toBe('waiting');
});
