import { at, idOf, listOf, words } from './basics.ts';

const tokens = { input: 2_400, cacheWrite: 31_000, cacheRead: 88_000, output: 1_900 };

export const newestAnswers = {
  '/agent-sessions/{sessionId}/opinion-choices': {
    textTokens: 1_200,
    items: [
      { provider: 'codex', left: 64, resetsAt: at(180), usual: tokens },
      { provider: 'claude', same: true, left: 41, resetsAt: at(95) },
    ],
  },
  '/agent-sessions/{sessionId}/opinions': {
    items: [
      {
        sessionId: idOf(460),
        provider: 'codex',
        state: 'done',
        createdAt: at(-20),
        sequence: 15,
        text: words.repeat(3),
        tokens,
      },
    ],
  },
  '/nodes/{nodeId}/disk-history': {
    from: at(-1_440),
    until: at(0),
    disks: [
      {
        items: listOf(24, (index) => ({
          at: at(-1_440 + index * 60),
          freeBytes: 90e9 - index * 1e9,
        })),
      },
    ],
  },
} as const;
