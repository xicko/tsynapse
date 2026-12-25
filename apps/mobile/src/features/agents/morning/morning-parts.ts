import type { AgentMorning, AgentSession } from '@tsynapse/api';

export type MorningPart = {
  readonly title: string;
  readonly sessions: readonly AgentSession[];
};

type Place = 'answer' | 'working' | 'failed' | 'finished';

const titles: Readonly<Record<Place, string>> = {
  answer: 'Needs your answer',
  working: 'Not done yet',
  failed: 'Failed',
  finished: 'Finished',
};

function placeOf({ state, unanswered, continues }: AgentSession): Place {
  if (state === 'waiting' || unanswered) return 'answer';
  if (state === 'working' || state === 'starting' || continues) return 'working';
  return state === 'failed' ? 'failed' : 'finished';
}

export function morningParts({ items }: AgentMorning): readonly MorningPart[] {
  return (['answer', 'failed', 'working', 'finished'] as const)
    .map((place) => ({
      title: titles[place],
      sessions: items.filter((session) => placeOf(session) === place),
    }))
    .filter(({ sessions }) => sessions.length > 0);
}

export function morningWords({ finished, failed, waiting, working }: AgentMorning): string {
  const parts = [
    [finished, 'finished'],
    [failed, 'failed'],
    [waiting, waiting === 1 ? 'waits for your answer' : 'wait for your answer'],
    [working, 'not done yet'],
  ] as const;
  return parts
    .filter(([count]) => count > 0)
    .map(([count, words]) => `${count} ${words}`)
    .join(' · ');
}
