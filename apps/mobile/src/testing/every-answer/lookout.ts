import type { EveryAnswer } from './answer-types.ts';

const server = { deviceId: 'server', name: 'server' };

export const lookoutAnswers = {
  '/lookout': {
    enabled: true,
    watcher: server,
    isWatched: true,
    computers: [{ deviceId: 'laptop', name: 'laptop' }, server],
  },
} satisfies Partial<EveryAnswer>;
