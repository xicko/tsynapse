import { session } from './agents.ts';
import type { EveryAnswer } from './answer-types.ts';
import { at, ids } from './basics.ts';

export const atWorkAnswers = {
  '/agents-at-work': {
    items: [
      {
        sessionId: ids.session,
        title: session.title,
        nodeId: session.nodeId,
        computer: 'Laptop',
        since: at(-3),
        request: { id: ids.approval, kind: 'permission', tool: 'Bash' },
      },
    ],
  },
} satisfies Partial<EveryAnswer>;
