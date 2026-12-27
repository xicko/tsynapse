import { at } from './basics.ts';

export const notBackAnswers = {
  '/devices/{deviceId}/not-back': {
    restartedAt: at(-25),
    items: [
      {
        id: 'tmux:work',
        kind: 'tmux',
        name: 'work',
        windows: ['editor', 'tests', 'logs'],
        canStart: true,
      },
      { id: 'service:media', kind: 'service', name: 'media', windows: [], canStart: true },
      {
        id: 'service:system:backup',
        kind: 'service',
        name: 'backup',
        windows: [],
        canStart: false,
      },
      { id: 'port:3000', kind: 'port', name: 'node', port: 3000, windows: [], canStart: false },
    ],
  },
} as const;
