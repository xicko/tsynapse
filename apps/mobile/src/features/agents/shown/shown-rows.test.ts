import type { AgentEvent } from '@tsynapse/api';

import { timelineRows, type TimelineRow } from '../sessions/timeline-rows';

import { newestRunning, placeAfter, shownRows } from './shown-rows';

const at = '2026-01-02T10:00:00Z';

const events = (...kinds: readonly Partial<AgentEvent>[]): readonly AgentEvent[] =>
  kinds.map((event, index) => ({ sequence: index + 1, kind: 'message', at, ...event }));

const ran = (call: string) =>
  [
    { kind: 'tool', tool: 'Bash', call },
    { kind: 'result', tool: 'Bash', call, text: 'fine' },
  ] as const;

const told = (rows: readonly TimelineRow[]) => rows.map(({ kind, key }) => `${kind} ${key}`);

const work = timelineRows(
  events(
    { kind: 'prompt', text: 'Fix it' },
    ...ran('a'),
    ...ran('b'),
    { text: 'Half is done' },
    { kind: 'tool', tool: 'Agent', helperId: 'helper-1' },
    ...ran('c'),
    { kind: 'state', text: 'waiting', tool: 'Bash' },
    { kind: 'error', text: 'It broke' },
    { text: 'All is done' },
  ),
);

test('answers leave the work out and keep what was said and what broke', () => {
  expect(told(shownRows(work, 'answers'))).toEqual([
    'event 1',
    'answer 6',
    'event 11',
    'answer 12',
  ]);
});

test('everything has each step on its own, and the first keeps the name of its group', () => {
  const rows = shownRows(work, 'everything');
  expect(told(rows).slice(0, 4)).toEqual(['event 1', 'steps 2', 'steps 4', 'answer 6']);
  expect(new Set(rows.map(({ key }) => key)).size).toBe(rows.length);
  expect(shownRows(work, 'steps')).toBe(work);
});

test('a step that waits for the owner is shown in each of them', () => {
  const rows = timelineRows(
    events(
      ...ran('a'),
      { kind: 'tool', tool: 'Bash', call: 'b' },
      {
        kind: 'state',
        text: 'waiting',
        tool: 'Bash',
      },
    ),
  );
  const [only, ...others] = shownRows(rows, 'answers');
  expect(others).toEqual([]);
  expect(only?.kind === 'steps' && only.entries.length).toBe(1);
  expect(shownRows(rows, 'everything')).toHaveLength(2);
});

test('the line for news goes when nothing new is shown below it', () => {
  const rows = timelineRows(events({ text: 'Done' }, ...ran('a')), { newsAfter: 1 });
  expect(told(shownRows(rows, 'answers'))).toEqual(['answer 1']);
  expect(told(shownRows(rows, 'steps'))).toEqual(['answer 1', 'news news', 'steps 2']);
});

test('what runs now is known while the steps are not shown', () => {
  const rows = timelineRows(events({ text: 'So' }, { kind: 'tool', tool: 'Bash', call: 'a' }));
  expect(newestRunning(rows)?.started?.call).toBe('a');
});

describe('the place in the chat', () => {
  const inSteps = shownRows(work, 'steps');
  const inAnswers = shownRows(work, 'answers');
  const inEverything = shownRows(work, 'everything');

  test.each([
    ['a text stays where it is', [{ key: '6', offset: 40 }], inSteps, inAnswers, '6', 40],
    [
      'a row that begins in view comes before one that is cut',
      [
        { key: '1', offset: -300 },
        { key: '6', offset: 80 },
      ],
      inSteps,
      inAnswers,
      '6',
      80,
    ],
    ['a step leads to its group', [{ key: '4', offset: 10 }], inEverything, inSteps, '2', 10],
    ['a group leads to its first step', [{ key: '2', offset: 5 }], inSteps, inEverything, '2', 5],
    [
      'what is left out leads to the next text',
      [{ key: '2', offset: -9 }],
      inSteps,
      inAnswers,
      '6',
      0,
    ],
  ] as const)('%s', (_, seen, before, after, key, offset) => {
    expect(placeAfter(seen, before, after)).toEqual({ key, offset });
  });

  test('nothing comes after the last step', () => {
    const rows = timelineRows(events({ text: 'So' }, ...ran('a')));
    const seen = [{ key: '2', offset: 0 }];
    expect(placeAfter(seen, rows, shownRows(rows, 'answers'))).toBeUndefined();
  });
});
