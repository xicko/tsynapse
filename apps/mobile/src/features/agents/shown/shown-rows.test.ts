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
    { kind: 'state', text: 'working', tool: 'Bash' },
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

describe('two calls of the same tool, and one of them asks', () => {
  const calls = [
    { kind: 'tool', tool: 'Bash', call: 'a' },
    { kind: 'tool', tool: 'Bash', call: 'b' },
  ] as const;
  const asks = { kind: 'state', text: 'waiting', tool: 'Bash' } as const;
  const inAnswers = (...kinds: readonly Partial<AgentEvent>[]) =>
    shownRows(timelineRows(events(...calls, ...kinds)), 'answers').flatMap((row) =>
      row.events.map(({ sequence }) => sequence),
    );

  test.each([
    ['beside the calls', [asks], [3]],
    ['after a text', [{ text: 'So' }, asks], [3, 4]],
    ['while another request is answered', [asks, asks, { ...asks, detail: 'allowed' }], [3, 4, 5]],
  ] as const)('what waits is shown %s', (_, kinds, shown) => {
    expect(inAnswers(...kinds)).toEqual(shown);
  });

  test('a call that ended does not wait any more', () => {
    const [first] = calls;
    const ended = { ...first, kind: 'result', text: 'fine' } as const;
    const rows = timelineRows(events(first, asks, ended));
    expect(shownRows(rows, 'answers')).toEqual([]);
  });

  test.each([
    ['the last one was answered', { ...asks, text: 'working' }],
    ['the turn ended', { kind: 'state', text: 'idle' }],
  ] as const)('nothing waits any more when %s', (_, over) => {
    expect(inAnswers(asks, over)).not.toContain(3);
  });
});

test('a step that a link leads to is shown in the answers', () => {
  const sought = (from: number) => told(shownRows(work, 'answers', from)).slice(0, 2);
  expect(sought(5)).toEqual(['event 1', 'steps 4']);
  expect(sought(7)).toEqual(['event 1', 'answer 6']);
  expect(told(shownRows(work, 'answers', 7))).toContain('helper 7');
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

test('a step still runs after a message that the agent has not read', () => {
  const rows = timelineRows(
    events({ kind: 'tool', tool: 'Bash', call: 'a' }, { kind: 'prompt', text: 'Also this' }),
  );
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

  test('a step that waits is not mistaken for the first one of its group', () => {
    const rows = timelineRows(
      events(
        ...ran('a'),
        { kind: 'tool', tool: 'Bash', call: 'b' },
        { kind: 'state', text: 'waiting', tool: 'Bash' },
        { text: 'I ask' },
      ),
    );
    const [answers, everything] = [shownRows(rows, 'answers'), shownRows(rows, 'everything')];
    const [waits] = answers;
    const seen = { key: waits?.key ?? '', offset: 20 };
    const place = placeAfter([seen], answers, everything);
    expect(everything.find(({ key }) => key === place?.key)?.events[0]?.call).toBe('b');
    expect(placeAfter([{ key: '1', offset: 20 }], everything, answers)?.offset).toBe(20);
    expect(placeAfter([seen], answers, rows)).toEqual({ key: '1', offset: 20 });
  });

  test('nothing comes after the last step', () => {
    const rows = timelineRows(events({ text: 'So' }, ...ran('a')));
    const seen = [{ key: '2', offset: 0 }];
    expect(placeAfter(seen, rows, shownRows(rows, 'answers'))).toBeUndefined();
  });
});
