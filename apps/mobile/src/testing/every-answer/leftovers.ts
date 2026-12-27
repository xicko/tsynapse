import type { EveryAnswer } from './answer-types.ts';
import { at, ids } from './basics.ts';

export const leftoverAnswers = {
  '/agent-leftovers': {
    complete: true,
    weighing: false,
    items: [
      {
        folder: '/projects/.worktrees/checkout',
        repository: '/projects/shop',
        branch: 'agent-checkout-01a2b3c4',
        sessionId: ids.session,
        changedAt: at(-7_200),
        sizeBytes: 4_100_000_000,
        files: 12,
        commits: 3,
        ignored: ['.env', 'data/orders.sqlite'],
        ignoredCount: 2,
      },
      {
        folder: '/projects/.worktrees/totals-of-an-order-with-more-than-one-currency',
        repository: '/projects/shop',
        branch: 'fix/totals-of-an-order-with-more-than-one-currency',
        changedAt: at(-40_000),
        sizeBytes: 890_000_000,
        files: 0,
        commits: 0,
        ignored: [],
        ignoredCount: 0,
      },
      {
        folder: '/projects/.worktrees/redesign',
        repository: '/projects/site',
        changedAt: at(-90_000),
        files: 0,
        ignored: [],
        ignoredCount: 0,
        locked: true,
        unread: true,
      },
    ],
    removed: [
      {
        folder: '/projects/.worktrees/search-in-the-shop',
        repository: '/projects/shop',
        branch: 'feat/search-in-the-shop',
        removedAt: at(-2_900),
        sizeBytes: 2_300_000_000,
      },
    ],
  },
} satisfies Partial<EveryAnswer>;
