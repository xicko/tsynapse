import type { AgentEvent } from '@tsynapse/api';

import { growthOf, surelyNotLinear } from '@/testing/growth-of';

import { isStep, statusOf } from './steps/step';
import { summaryOf, titleOf } from './steps/words';
import { timelineRows, type TimelineOptions } from './timeline-rows';

type Written = Partial<AgentEvent> & Pick<AgentEvent, 'kind'>;

function numbered(events: readonly Written[], first = 1): readonly AgentEvent[] {
  return events.map((event, index) => ({
    sequence: first + index,
    at: '2026-01-02T03:04:05Z',
    ...event,
  }));
}

const tool = (name: string, call?: string, more: Partial<AgentEvent> = {}): Written => ({
  kind: 'tool',
  tool: name,
  ...(call === undefined ? {} : { call }),
  ...more,
});
const result = (name: string, call?: string, more: Partial<AgentEvent> = {}): Written => ({
  ...tool(name, call, more),
  kind: 'result',
});
const message: Written = { kind: 'message', text: 'Hello' };
const state = (text: string, more: Partial<AgentEvent> = {}): Written => ({
  kind: 'state',
  text,
  ...more,
});

function outline(events: readonly Written[], options?: TimelineOptions) {
  return timelineRows(numbered(events), options).map((row) => {
    if (row.kind !== 'steps') return row.kind;
    return row.entries.map((entry) =>
      isStep(entry)
        ? `${(entry.started?.sequence ?? 0).toString()}-${(entry.ended?.sequence ?? 0).toString()} ${statusOf(entry)}`
        : `note ${entry.note.sequence.toString()}`,
    );
  });
}

function keys(events: readonly AgentEvent[], options?: TimelineOptions) {
  return timelineRows(events, options).map(({ key }) => key);
}

function texts(events: readonly Written[]) {
  const [row] = timelineRows(numbered(events));
  if (row?.kind !== 'steps') throw new Error('these are no steps');
  const steps = row.entries.filter(isStep);
  return {
    summary: summaryOf(steps),
    titles: steps.map((step) => {
      const { say, about } = titleOf(step);
      return say(about);
    }),
  };
}

describe('helpers in the timeline', () => {
  const starts = (call: string, helperId = call) => tool('Agent', call, { helperId });
  const returns = (call: string, helperId = call) => result('Agent', call, { helperId });

  it('gives each helper one row, where the agent started it', () => {
    const events = numbered([
      tool('Bash', 'x'),
      result('Bash', 'x'),
      starts('a'),
      starts('b'),
      tool('Read', 'y'),
      returns('b'),
      result('Read', 'y'),
      message,
      returns('a'),
    ]);
    expect(outline(events)).toEqual([['1-2 done'], 'helper', 'helper', ['5-7 done'], 'answer']);
    expect(
      timelineRows(events).flatMap((row) => (row.kind === 'helper' ? [row.isBelowAnother] : [])),
    ).toEqual([false, true]);
  });

  it('shows a helper whose start is on an earlier page at its answer, and only there', () => {
    expect(outline([message, returns('a'), message])).toEqual(['answer', 'helper', 'answer']);
    expect(outline([starts('a'), message, returns('a')])).toEqual(['helper', 'answer']);
  });

  it('keeps the helpers of an older hub as steps', () => {
    expect(outline([tool('Agent', 'a'), tool('Bash', 'x'), result('Agent', 'a')])).toEqual([
      ['1-3 done', '2-0 running'],
    ]);
  });
});

describe('steps in the timeline', () => {
  it('joins a tool and its result by their call, in any order', () => {
    expect(
      outline([
        tool('Bash', 'a'),
        tool('Bash', 'b'),
        result('Bash', 'b', { detail: 'failed' }),
        result('Bash', 'a'),
        message,
        tool('Read', 'c'),
      ]),
    ).toEqual([['1-4 done', '2-3 failed'], 'answer', ['6-0 running']]);
  });

  it('gives a result to a tool that an answer separates from it', () => {
    expect(outline([tool('Task', 'a'), message, result('Task', 'a')])).toEqual([
      ['1-3 done'],
      'answer',
    ]);
  });

  it('gives a result to the latest tool when a later run uses a call again', () => {
    expect(
      outline([tool('Bash', '1'), state('idle'), message, tool('Bash', '1'), result('Bash', '1')]),
    ).toEqual([['1-0 unknown'], 'event', 'answer', ['4-5 done']]);
  });

  it('gives a result that comes after the end to the step it belongs to', () => {
    const cut = [tool('Bash', 'a'), tool('Read', 'b'), state('stopped')];
    expect(outline([...cut, result('Bash', 'a', { detail: 'failed' })])).toEqual([
      ['1-4 failed', '2-0 unknown'],
      'event',
    ]);
    expect(outline([...cut, { kind: 'prompt' }, result('Bash', 'a')])).toEqual([
      ['1-0 unknown', '2-0 unknown'],
      'event',
      'event',
      ['0-5 done'],
    ]);
  });

  it('joins events of an older computer only when there is one answer to it', () => {
    expect(
      outline([
        tool('Bash'),
        result('Bash'),
        tool('Read'),
        tool('Grep'),
        result('Grep'),
        result('Read'),
        tool('Read'),
        tool('Read'),
        result('Read'),
        result('Read'),
        tool('web search'),
        tool('Read'),
      ]),
    ).toEqual([
      [
        '1-2 done',
        '3-6 done',
        '4-5 done',
        '7-0 unknown',
        '8-0 unknown',
        '0-9 done',
        '0-10 done',
        '11-0 unknown',
        '12-0 running',
      ],
    ]);
  });

  it('does not join an older event with one that names its call', () => {
    expect(outline([tool('Bash', 'a'), result('Bash')])).toEqual([['1-0 running', '0-2 done']]);
  });

  it('keeps the way of a request for permission with its tool', () => {
    const asked = { tool: 'Bash', detail: 'waiting for an answer' };
    expect(outline([tool('Bash', 'a'), state('waiting', asked)])).toEqual([['1-0 waiting']]);
    const answered = state('working', { tool: 'Bash', detail: 'allowed from phone' });
    const events = [tool('Bash', 'a'), state('waiting', asked), answered, result('Bash', 'a')];
    expect(outline(events)).toEqual([['1-4 done']]);
    const [row] = timelineRows(numbered(events));
    expect(row?.events.map(({ sequence }) => sequence)).toEqual([1, 2, 3, 4]);
  });

  it('does not say for which of two tools a yes was', () => {
    const answered = state('working', { tool: 'Bash', detail: 'allowed from phone' });
    expect(outline([tool('Bash', 'a'), tool('Bash', 'b'), answered])).toEqual([
      ['1-0 running', '2-0 running', 'note 3'],
    ]);
    expect(outline([message, answered])).toEqual(['answer', 'event']);
  });

  it('starts a new row after a prompt, a state and a problem', () => {
    const step = tool('Bash', 'a');
    expect(
      outline([step, { kind: 'prompt' }, step, state('idle'), step, { kind: 'error' }, step]),
    ).toEqual([
      ['1-0 unknown'],
      'event',
      ['3-0 unknown'],
      'event',
      ['5-0 running'],
      'event',
      ['7-0 running'],
    ]);
  });

  it('splits a long answer between its blocks and copies all of it at the end', () => {
    const text = 'A paragraph.\n\n'.repeat(1_000);
    const rows = timelineRows(numbered([{ kind: 'message', text }, message]));
    const parts = rows.flatMap((row) => (row.kind === 'answer' ? [row] : []));
    expect(parts.length).toBeGreaterThan(3);
    expect(new Set(rows.map(({ key }) => key)).size).toBe(rows.length);
    expect(parts.flatMap(({ part }) => part.blocks)).toHaveLength(1_001);
    expect(parts.map(({ part }) => part.copies)).toEqual([
      ...parts.slice(2).map(() => undefined),
      text,
      undefined,
    ]);
    expect(rows.flatMap(({ events }) => events)).toHaveLength(2);
  });
});

describe('the place of the reader', () => {
  const steps = (count: number, first: number) =>
    numbered(
      Array.from({ length: count }, (_, index) => tool('Bash', (first + index).toString())),
      first,
    );

  it('keeps the keys of the rows when an earlier page arrives', () => {
    const later = [...steps(3, 11), ...numbered([message, message], 14)];
    const before = keys(later, { pageStarts: [11] });
    const after = keys([...steps(10, 1), ...later], { pageStarts: [1, 11] });
    expect(before).toEqual(['11', '14', '15']);
    expect(after).toEqual(['1', ...before]);
  });

  it('keeps them when the first result belongs to a tool on the earlier page', () => {
    const later = numbered([result('Bash', 'a'), message, message], 11);
    const earlier = numbered([message, tool('Bash', 'a')], 9);
    const before = keys(later, { pageStarts: [11] });
    const after = keys([...earlier, ...later], { pageStarts: [9, 11] });
    expect(before).toEqual(['11', '12', '13']);
    expect(after).toEqual(['9', '10', '11', '13']);
  });

  it('draws the line of the news inside of steps that follow each other', () => {
    const events = steps(4, 1);
    const rows = timelineRows(events, { newsAfter: 2 });
    expect(rows.map((row) => [row.kind, row.events.length])).toEqual([
      ['steps', 2],
      ['news', 0],
      ['steps', 2],
    ]);
    expect(keys(events, { newsAfter: 0 })).toEqual(['1']);
    expect(keys(events, { newsAfter: 4 })).toEqual(['1']);
  });
});

describe('the words for steps', () => {
  const changes = (...paths: string[]) =>
    paths.map((path) => ({ kind: 'change', path, added: 1, removed: 0 }) as const);

  it('says what was done', () => {
    const { summary, titles } = texts([
      tool('Bash', 'a', { action: 'run', about: 'make' }),
      result('Bash', 'a', {
        action: 'run',
        about: 'make',
        text: 'Exit code 2\nno',
        detail: 'failed',
      }),
      result('Bash', 'b', { action: 'run', about: 'rm -r /', text: 'denied', detail: 'failed' }),
      result('Edit', 'c', { action: 'edit', about: 'a.go', changes: changes('a.go') }),
      result('Edit', 'd', { action: 'edit', about: 'a.go', changes: changes('a.go', 'b.go') }),
      result('Write', 'e', {
        action: 'edit',
        about: 'c.go',
        changes: [{ kind: 'create', path: 'c.go', added: 1, removed: 0 }],
      }),
      result('Read', 'f', { action: 'read', about: 'a.go' }),
      result('Read', 'g', { action: 'read', about: 'a.go' }),
      result('command', 'h', { action: 'search', about: 'main' }),
      result('web search', 'i', { action: 'search', about: 'news' }),
      result('web search', 'j', { action: 'fetch', about: 'https://x.test' }),
      result('Agent', 'k', { action: 'task', about: 'Look around' }),
      result('mcp__db__ask', 'l', { action: 'other', about: 'select 1' }),
      result('TodoWrite', 'm', { action: 'other' }),
      tool('Edit', 'n', { action: 'edit', about: 'd.go' }),
    ]);
    expect(titles).toEqual([
      'Ran make',
      'Tried to run rm -r /',
      'Changed a.go',
      'Changed a.go',
      'Created c.go',
      'Read a.go',
      'Read a.go',
      'Searched for main',
      'Searched the web for news',
      'Opened https://x.test',
      'A helper finished: Look around',
      'Used mcp__db__ask: select 1',
      'Used TodoWrite',
      'Changing d.go',
    ]);
    expect(summary).toBe(
      'Ran 1 command, changed 3 files, read 1 file, searched 2 times, opened 1 page, had help 1 time, used 2 other tools',
    );
  });

  it('does not claim a change that nobody made', () => {
    const failed = { action: 'edit', about: 'a.go', detail: 'failed' } as const;
    expect(texts([result('Edit', 'a', failed), result('Edit', 'b', failed)]).summary).toBe(
      'Tried 2 steps',
    );
    const open = { action: 'edit', about: 'a.go' } as const;
    expect(texts([tool('Edit', 'a', open), tool('Edit', 'b', open)]).summary).toBe(
      'Started 2 steps',
    );
  });

  it('understands what an older computer sends', () => {
    expect(
      texts([
        tool('Bash', undefined, { detail: 'command: make test\n  more\ndescription: Run' }),
        result('Bash'),
        tool('Edit', undefined, { detail: 'file_path: /work/a.go\nold_string: a' }),
        result('Edit'),
        tool('command', undefined, { detail: '/bin/zsh -lc ls' }),
        result('command'),
        tool('constructor', undefined, { detail: '' }),
        result('constructor'),
      ]),
    ).toEqual({
      summary: 'Ran 2 commands, changed 1 file, used 1 other tool',
      titles: ['Ran make test', 'Changed /work/a.go', 'Ran /bin/zsh -lc ls', 'Used constructor'],
    });
  });
});

describe('a message that comes while a step runs', () => {
  const asks: Written = { kind: 'prompt', text: 'Also this' };
  const unread = (events: readonly Written[]) =>
    timelineRows(numbered(events))
      .filter((row) => row.kind === 'event' && row.isUnread)
      .map(({ key }) => key);

  it('is unread until every step that ran beside it has ended', () => {
    const both = [asks, tool('Bash', 'a'), tool('Read', 'b'), asks];
    expect(unread(both)).toEqual(['4']);
    expect(unread([...both, result('Bash', 'a')])).toEqual(['4']);
    expect(unread([...both, result('Bash', 'a'), result('Read', 'b')])).toEqual([]);
  });

  it.each([
    ['the agent says something', message],
    ['the turn ends', state('idle')],
  ])('is read when %s', (_, next) => {
    expect(unread([tool('Bash', 'a'), asks, next])).toEqual([]);
  });

  it('leaves the step the one that goes on', () => {
    const lasts = (events: readonly Written[]) =>
      timelineRows(numbered(events)).map((row) => row.kind === 'steps' && row.isLast);
    expect(lasts([tool('Bash', 'a'), asks])).toEqual([true, false]);
    expect(lasts([tool('Bash', 'a'), result('Bash', 'a'), asks])).toEqual([false, false]);
  });
});

it('takes no more time for each event of a long session', () => {
  const growth = growthOf(8_000, (count) => {
    const events = numbered(
      Array.from({ length: count / 2 }, (_, index) => {
        const call = index.toString();
        return [tool('Bash', call), index % 5 === 0 ? message : result('Bash', call)];
      }).flat(),
    );
    expect(timelineRows(events).length).toBeGreaterThan(0);
  });
  expect(growth).toBeLessThan(surelyNotLinear);
});
