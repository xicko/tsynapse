import type { AgentRewind, AgentTakeBack } from '@tsynapse/api';

import { at, listOf } from './basics.ts';

const look: AgentTakeBack = {
  takenBack: false,
  state: 'one',
  turn: 3,
  prompt: 'Why is the total wrong?',
  beganAt: at(-40),
  files: listOf(3, (index) => ({
    path: `src/cart/part-${index}.ts`,
    kind: 'change',
    version: 'one',
    added: 1,
    removed: 2,
  })),
  unlisted: 0,
  added: 3,
  removed: 6,
  stays: [{ path: 'films/checkout.mp4', reason: 'large' }],
  staysUnlisted: 0,
  arrived: 12,
  commits: 2,
  pushed: 1,
};

const rewind: AgentRewind = { rewound: false, messages: 2, files: look };

export const takeBackAnswers = {
  '/agent-sessions/{sessionId}/take-back': look,
  '/agent-sessions/{sessionId}/take-all-back': { ...look, turn: 1 },
  '/agent-sessions/{sessionId}/rewinds/{sequence}': rewind,
};
