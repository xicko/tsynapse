import type { AgentOpenPullRequest, AgentWholePullRequest } from '@tsynapse/api';

import type { EveryAnswer } from './answer-types.ts';
import { at, ids } from './basics.ts';

const url = 'https://github.com/example/shop/pull';

const pullOf = (
  number: number,
  title: string,
  more: Partial<AgentOpenPullRequest> = {},
): AgentOpenPullRequest => ({
  number,
  title,
  url: `${url}/${number}`,
  state: 'open',
  draft: false,
  conflicts: false,
  base: 'main',
  branch: 'fix/cart',
  author: 'example',
  changedAt: at(-number),
  added: 120,
  removed: 14,
  checks: { passed: 6, failed: 0, running: 0 },
  ...more,
});

const cart = pullOf(12, 'Keep the cart when the login ends', {
  review: 'approved',
  conflicts: true,
  checks: { passed: 2, failed: 1, running: 1 },
});

const whole: AgentWholePullRequest = {
  ...cart,
  head: '4f2a91c',
  public: false,
  merge: { method: 'squash', hindrance: 'conflicts' },
  files: 3,
  body: [
    '**Why:** the cart was empty after the login ended.',
    '',
    '- It is kept for a day.',
    '- The page says so.',
    '',
    '<!-- a note of the template -->',
  ].join('\n'),
  runs: [
    { name: 'Server / test', state: 'failed', url: 'https://ci.example.com/1' },
    { name: 'App / test', state: 'running', url: 'https://ci.example.com/2' },
    { name: 'App / lint', state: 'passed', url: 'https://ci.example.com/3' },
    { name: 'Server / lint', state: 'passed', url: 'https://ci.example.com/4' },
    { name: 'Desktop / build', state: 'skipped' },
  ],
  commits: Array.from({ length: 8 }, (_, index) => ({
    id: `4f2a91${index}`,
    title: index === 7 ? 'Say that the cart is kept' : `Keep part ${index} of the cart`,
    author: 'example',
    at: at(-60 + index),
  })),
  commitsInAll: 8,
  comments: [
    { author: 'reader', body: 'Does it also hold for a guest?', url: `${url}/12#1`, at: at(-40) },
    { author: 'example', body: 'Yes, see `cart.ts`.', url: `${url}/12#2`, at: at(-30) },
    { author: 'reader', review: 'approved', lines: 2, url: `${url}/12#3`, at: at(-20) },
  ],
  commentsInAll: 3,
};

const diff = [
  '@@ -10,4 +10,5 @@ export function cart()',
  ' const items = saved();',
  '-if (!login) return [];',
  '+if (!login && isOld(items)) return [];',
  '+keep(items);',
  ' return items;',
].join('\n');

export const pullAnswers = {
  '/agent-projects/{projectId}/pull-requests': {
    nodeId: 'laptop',
    total: 2,
    items: [cart, pullOf(31, 'Try another library for the calendar', { draft: true })],
  },
  '/agent-projects/{projectId}/pull-requests/{number}': {
    nodeId: 'laptop',
    directory: '/projects/shop',
    mayChange: true,
    mergeWhenReady: { on: true, by: 'phone', since: at(-20), waitsFor: 'repair' },
    repairByItself: {
      on: true,
      by: 'phone',
      since: at(-30),
      repairs: 1,
      most: 3,
      running: true,
      sessionId: ids.session,
    },
    pullRequest: whole,
  },
  '/agent-projects/{projectId}/pull-requests/{number}/files': {
    nodeId: 'laptop',
    items: [
      { kind: 'change', path: 'src/cart/cart.ts', added: 2, removed: 1, diff },
      { kind: 'move', path: 'src/cart/old.ts', from: 'src/old.ts', added: 0, removed: 0 },
      { kind: 'create', path: 'pictures/cart.png', added: 0, removed: 0, hidden: 'binary' },
    ],
  },
} satisfies Partial<EveryAnswer>;
