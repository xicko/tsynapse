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
        builds: [
          { folder: 'apps/desktop/src-tauri/target', sizeBytes: 2_600_000_000 },
          { folder: 'node_modules', sizeBytes: 1_200_000_000 },
        ],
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
    caches: [
      { kind: 'go-builds', folder: '/home/me/.cache/go-build', sizeBytes: 12_400_000_000 },
      { kind: 'go-modules', folder: '/home/me/go/pkg/mod', sizeBytes: 6_300_000_000 },
      { kind: 'gradle', folder: '/home/me/.gradle/caches', sizeBytes: 3_800_000_000 },
      { kind: 'cargo', folder: '/home/me/.cargo/registry' },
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
