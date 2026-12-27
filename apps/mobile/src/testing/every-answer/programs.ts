import { listOf } from './basics.ts';

const small = ['editor', 'music', 'mail', 'sync', 'shell', 'terminal', 'window-manager'];

export const programAnswers = {
  '/devices/{deviceId}/running-programs': {
    items: [
      { name: 'browser', processes: 24, percent: 11.4, memoryBytes: 3_400_000_000 },
      { name: 'database', processes: 9, percent: 0.3, memoryBytes: 900_000_000 },
      ...listOf(small.length, (index) => ({
        name: small[index] ?? '',
        processes: 1 + (index % 3),
        percent: index === 6 ? 7.2 : 0,
        memoryBytes: 420_000_000 - index * 55_000_000,
      })),
    ],
    ownOnly: false,
  },
} as const;
