import type { AgentChange, AgentEvent, AgentFolderChanges, AgentHelper } from '@tsynapse/api';

import { agentAnswers } from './agents.ts';
import type { EveryAnswer } from './answer-types.ts';
import { at, idOf, ids, listOf, words } from './basics.ts';

const diff = [
  '@@ -4,3 +4,4 @@',
  ' const cart = await readCart();',
  '-const total = sum(cart);',
  '+const total = sum(cart.filter(isOpen));',
  '+await saveTotal(total);',
  ' return total;',
].join('\n');

const change: AgentChange = {
  path: 'src/cart/part-0.ts',
  kind: 'change',
  added: 2,
  removed: 1,
  diff,
};

const table = '| Part | State |\n|---|---|\n| Cart | repaired |\n| Checkout | next |';
const answer = `The total **counted closed carts**, too.\n\n1. The cart is read.\n2. It is summed up.\n\n\`\`\`ts\nconst total = sum(cart);\n\`\`\`\n\n${table}`;

const news = [
  'News of the workers of this project, put together by tsynapse. The owner did not write this.',
  'Reviewer (1a2b3c) on server ended its turn. Its last message:',
  '> The total is right now.',
  'Shelves (4d5e6f) on laptop failed: the program crashed.',
].join('\n\n');

const eventsOf = (turn: number): readonly AgentEvent[] => {
  const from = turn * 8;
  const minute = at(-120 + turn * 40);
  const call = { tool: 'Bash', call: `call-${turn}`, action: 'run' } as const;
  const edit = { tool: 'Edit', call: `edit-${turn}`, action: 'edit' } as const;
  return [
    {
      sequence: from + 1,
      at: minute,
      kind: 'prompt',
      text: 'Why is the total wrong?',
      rewindable: true,
    },
    { sequence: from + 2, at: minute, kind: 'message', text: words.repeat(2) },
    { sequence: from + 3, at: minute, kind: 'tool', ...call, detail: 'pnpm test cart' },
    { sequence: from + 4, at: minute, kind: 'result', ...call, text: 'ok  4 passed\n' },
    { sequence: from + 5, at: minute, kind: 'tool', ...edit, detail: change.path },
    { sequence: from + 6, at: minute, kind: 'result', ...edit, changes: [change] },
    { sequence: from + 7, at: minute, kind: 'message', text: answer },
    { sequence: from + 8, at: minute, kind: 'state', text: 'idle', forkable: true },
  ];
};

const helper: AgentHelper = {
  id: ids.helper,
  kind: 'Explore',
  description: 'Look for every use of the total',
  state: 'finished',
  steps: 6,
  lastSequence: 16,
  revision: 3,
  startedAt: at(-60),
  endedAt: at(-52),
  newest: { action: 'read', tool: 'Read' },
  task: 'Find each place that reads the total of the cart and say what it does with it.',
};

const changes: AgentFolderChanges = {
  added: 6,
  removed: 3,
  unlisted: 0,
  nested: [],
  leftOut: 41,
  since: at(-120),
  files: listOf(3, (index) => ({
    path: `src/cart/part-${index}.ts`,
    kind: 'change',
    version: 'one',
    added: 2,
    removed: 1,
  })),
};

export const oneAgentAnswers = {
  '/agent-sessions/{sessionId}/events': {
    items: listOf(3, eventsOf)
      .flat()
      .map((event) =>
        event.kind === 'prompt' && event.sequence === 9
          ? { ...event, detail: 'crew', text: news, rewindable: false }
          : event,
      ),
  },
  '/agent-sessions/{sessionId}/markdown': {
    name: 'Repair the cart.md',
    text: `# Repair the cart\n\n${answer}\n`,
    keysLeftOut: 1,
  },
  '/agent-sessions/{sessionId}/changes': changes,
  '/agent-sessions/{sessionId}/changes/file': change,
  '/agent-sessions/{sessionId}/turns': {
    since: at(-120),
    items: listOf(3, (index) => ({
      number: index + 1,
      last: index + 1,
      prompt: 'Why is the total wrong?',
      files: 1 + index,
      added: 2 * (index + 1),
      removed: index + 1,
      beganAt: at(-120 + index * 40),
      endedAt: at(-110 + index * 40),
    })),
  },
  '/agent-sessions/{sessionId}/branch': {
    name: 'fix/checkout',
    main: 'main',
    uncommitted: 3,
    unpushed: 1,
    pullRequest: {
      number: 12,
      title: 'Count only open carts',
      state: 'open',
      base: 'main',
      draft: false,
      conflicts: false,
      url: 'https://example.com/shop/pull/12',
      review: 'required',
      checks: { passed: 5, failed: 0, running: 1 },
    },
  },
  '/agent-sessions/{sessionId}/room': {
    size: 200_000,
    parts: [
      { kind: 'messages', tokens: 14_000 },
      { kind: 'results', tokens: 41_000 },
      { kind: 'files', tokens: 6_000 },
      { kind: 'memory', tokens: 5_000 },
      { kind: 'tools', tokens: 12_000 },
      { kind: 'skills', tokens: 2_000 },
      { kind: 'instructions', tokens: 3_000 },
      { kind: 'reserve', tokens: 33_000 },
      { kind: 'free', tokens: 84_000 },
    ],
  },
  '/agent-sessions/{sessionId}/commands': agentAnswers['/agent-commands'],
  '/agent-sessions/{sessionId}/files': agentAnswers['/agent-files'],
  '/agent-sessions/{sessionId}/fork-points/{sequence}': {},
  '/agent-sessions/{sessionId}/helpers': { items: [helper] },
  '/agent-sessions/{sessionId}/helpers/{helperId}': helper,
  '/agent-sessions/{sessionId}/helpers/{helperId}/events': { items: listOf(2, eventsOf).flat() },
  '/agent-sessions/{sessionId}/messages': {
    items: [
      {
        id: idOf(450),
        text: 'Then look at the checkout, too.',
        afterTurn: true,
        createdAt: at(-2),
        createdBy: 'someone@example.com',
        revision: 1,
      },
    ],
  },
  '/agent-sessions/{sessionId}/sites': { items: [{ port: 5173, isOpen: true }] },
  '/agent-pages/{pageId}': {
    id: ids.agentPage,
    sessionId: ids.session,
    title: 'How the cart works',
    createdAt: at(-45),
    sizeBytes: 18_000,
    kept: false,
  },
} satisfies Partial<EveryAnswer>;
