import { plural, t } from '@lingui/core/macro';
import type { AgentMorning, AgentSession } from '@tsynapse/api';

export type MorningPart = {
  readonly title: string;
  readonly sessions: readonly AgentSession[];
};

type Place = 'answer' | 'working' | 'failed' | 'finished';

const titles: Readonly<Record<Place, string>> = {
  answer: t`Needs your answer`,
  working: t`Not done yet`,
  failed: t`Failed`,
  finished: t`Finished`,
};

function placeOf({ state, unanswered, overload, continues }: AgentSession): Place {
  if (state === 'waiting' || unanswered || overload) return 'answer';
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
  const waits = plural(waiting, {
    one: '# waits for your answer',
    other: '# wait for your answer',
  });
  return [
    ...(finished > 0 ? [t`${finished} finished`] : []),
    ...(failed > 0 ? [t`${failed} failed`] : []),
    ...(waiting > 0 ? [waits] : []),
    ...(working > 0 ? [t`${working} not done yet`] : []),
  ].join(' · ');
}
