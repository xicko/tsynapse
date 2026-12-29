import type { EveryAnswer } from './answer-types.ts';
import { at, idOf, words } from './basics.ts';

export const templateAnswers = {
  '/agent-templates': {
    items: [
      {
        id: idOf(730),
        name: 'Review the last changes',
        prompt: 'Read what changed since yesterday and name each fault.',
        approvalPolicy: 'read_only',
        targets: [{ nodeId: 'laptop', provider: 'claude', directory: '/projects/shop' }],
        changedAt: at(-3_000),
      },
      {
        id: idOf(731),
        name: 'Update the libraries',
        prompt: words,
        planFirst: true,
        targets: [],
        changedAt: at(-9_000),
      },
    ],
  },
} satisfies Partial<EveryAnswer>;
