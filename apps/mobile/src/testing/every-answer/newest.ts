import { at, idOf, words } from './basics.ts';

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
        sequence: 23,
        text: words.repeat(3),
        tokens,
      },
      {
        sessionId: idOf(461),
        provider: 'claude',
        state: 'done',
        createdAt: at(-30),
        sequence: 23,
        changes: true,
        text: words.repeat(2),
        tokens,
      },
    ],
  },
} as const;
