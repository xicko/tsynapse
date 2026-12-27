import { projects } from './agents.ts';
import { at, listOf } from './basics.ts';

const minutesOfADay = 1_440;
const days = listOf(7, (index) => at((index - 6) * minutesOfADay - 900));

export const dayAnswers = {
  '/agent-token-days': {
    days,
    items: days.flatMap((day, index) =>
      projects.map(({ id }, place) => ({
        day,
        projectId: id,
        tokens: {
          input: 2_000,
          cacheWrite: 40_000 * (index + 1),
          cacheRead: 900_000,
          output: 9_000 * (place + 1),
        },
      })),
    ),
  },
  '/agent-limit-days': {
    days,
    items: days.map((day, index) => ({
      day,
      accountId: 'account-1',
      name: '7 days',
      points: 6 + index * 2,
    })),
  },
} as const;
