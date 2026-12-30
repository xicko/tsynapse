import type { AgentEvent } from '@tsynapse/api';

import { workersIn } from './worker-news';

const reviewer = { worker: 'Reviewer', handle: '1a2b3c', computer: 'desk' } as const;
const fix = { worker: 'fix', handle: '4d5e6f', computer: 'attic' } as const;

test('the news are sorted by worker, with what each of them wrote', () => {
  const workers = workersIn({
    text: 'Words that the app does not know.',
    news: [
      { ...reviewer, kind: 'message', said: 'Which colour?' },
      { ...fix, kind: 'failed', reason: 'the program crashed', branch: 'agent-1', left: 2 },
      { ...reviewer, kind: 'ended', left: 1 },
    ],
  });
  expect(workers).toEqual([
    {
      handle: '1a2b3c',
      name: 'Reviewer',
      computer: 'desk',
      news: [
        { state: 'Wrote', failed: false, note: '', said: 'Which colour?' },
        { state: 'Ended its turn', failed: false, note: 'It left 1 entry for you.' },
      ],
    },
    {
      handle: '4d5e6f',
      name: 'fix',
      computer: 'attic',
      news: [
        {
          state: 'Failed',
          failed: true,
          note: 'The program crashed. Its branch is agent-1. It left 2 entries for you.',
        },
      ],
    },
  ]);
});

test('workers that did not start stand apart, each with its reason', () => {
  const reason = 'you do not allow workers of this project there';
  const news = [
    { kind: 'unstarted', worker: 'fix', handle: '', computer: 'attic', reason },
    { kind: 'unstarted', worker: 'test', handle: '', computer: 'attic', reason },
  ] as const;
  const told = {
    state: 'Did not start',
    failed: false,
    note: 'You do not allow workers of this project there.',
  };
  expect(workersIn({ news: [...news] })).toEqual([
    { handle: '', name: 'fix', computer: 'attic', news: [told] },
    { handle: '', name: 'test', computer: 'attic', news: [told] },
  ]);
});

test('without news from the hub the text is read', () => {
  const text = 'News.\n\nfix (4d5e6f) on attic failed: broken.';
  expect(workersIn({ text })).toMatchObject([{ name: 'fix', news: [{ note: 'Broken.' }] }]);
  expect(workersIn({ text: 'News.\n\nsomething else' })).toEqual([]);
});

test('news of a kind that only a newer hub knows are shown as text', () => {
  const news = [
    { ...reviewer, kind: 'ended' },
    { ...fix, kind: 'praised' },
  ] as unknown as AgentEvent['news'];
  expect(workersIn({ text: 'News.', news })).toEqual([]);
});
