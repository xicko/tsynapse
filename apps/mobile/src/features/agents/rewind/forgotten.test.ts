import type { AgentEvent } from '@tsynapse/api';

import { timelineRows } from '../sessions/timeline-rows';

import { foldForgotten } from './forgotten';

const events = (
  [
    ['prompt', 'one'],
    ['message', 'apple'],
    ['state', 'idle'],
    ['prompt', 'two'],
    ['message', 'banana'],
    ['state', 'idle'],
    ['prompt', 'three'],
    ['message', 'cherry'],
    ['state', 'idle'],
  ] as const
).map(([kind, text], index): AgentEvent => ({
  kind,
  text,
  sequence: index + 1,
  at: '2026-01-02T03:04:05Z',
}));

const seen = (open: boolean, newsAfter?: number) =>
  foldForgotten(timelineRows(events, { newsAfter }), [{ from: 4, through: 6 }], () => open).map(
    (row) => row.events[0]?.text ?? row.kind,
  );

test('what the agent forgot becomes one row that still holds its events', () => {
  const rows = foldForgotten(timelineRows(events), [{ from: 4, through: 6 }], () => false);
  expect(rows.map(({ kind }) => kind)).toEqual([
    ...['event', 'answer', 'event', 'forgotten', 'event', 'answer', 'event'],
  ]);
  expect(rows[3]?.events.map(({ sequence }) => sequence)).toEqual([4, 5, 6]);
});

test('unfolded it is there again, between its head and where the session continues', () => {
  expect(seen(true)).toEqual([
    ...['one', 'apple', 'idle', 'forgotten', 'two', 'banana', 'idle', 'forgottenEnd'],
    ...['three', 'cherry', 'idle'],
  ]);
});

test('the line above what is new does not split the row, and stays below it', () => {
  expect(seen(false, 4)).toEqual(['one', 'apple', 'idle', 'two', 'three', 'cherry', 'idle']);
  expect(seen(false, 6)).toEqual([
    'one',
    'apple',
    'idle',
    'two',
    'news',
    'three',
    'cherry',
    'idle',
  ]);
});
