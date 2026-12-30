import { plural, t } from '@lingui/core/macro';
import type { AgentEvent } from '@tsynapse/api';

import { newsFromText } from './news-from-text';

type Told = NonNullable<AgentEvent['news']>[number];

type News = {
  readonly state: string;
  readonly failed: boolean;
  readonly note: string;
  readonly said?: string;
};

export type Worker = {
  readonly handle: string;
  readonly name: string;
  readonly computer: string;
  readonly news: readonly News[];
};

type OpenWorker = Omit<Worker, 'news'> & { readonly news: News[] };

const states: Readonly<Record<Told['kind'], string>> = {
  message: t`Wrote`,
  failed: t`Failed`,
  stopped: t`You stopped it`,
  paused: t`You stopped its turn`,
  limit: t`Reached its usage limit`,
  unanswered: t`Stopped its turn, because you did not answer`,
  ended: t`Ended its turn`,
  allowance: t`Stopped, its allowance is used up`,
  undelivered: t`Did not get a message of the manager`,
  begun: t`Started, because you allow workers there`,
  unstarted: t`Did not start`,
};

function asSentence(text: string): string {
  return `${text.charAt(0).toUpperCase()}${text.slice(1)}${/[.!?…]$/.test(text) ? '' : '.'}`;
}

function noteOf({ reason, branch, left }: Told): string {
  return [
    reason ? asSentence(reason) : '',
    branch ? t`Its branch is ${branch}.` : '',
    left
      ? plural(left, { one: 'It left # entry for you.', other: 'It left # entries for you.' })
      : '',
  ]
    .filter(Boolean)
    .join(' ');
}

export function workersIn({
  news,
  text = '',
}: Pick<AgentEvent, 'news' | 'text'>): readonly Worker[] {
  const workers = new Map<string, OpenWorker>();
  const all = news ?? newsFromText(text);
  if (!all.every(({ kind }) => Object.hasOwn(states, kind))) return [];
  for (const told of all) {
    const { handle, worker: name, computer, kind, said } = told;
    const key = handle || `${name} ${computer}`;
    const worker = workers.get(key) ?? { handle, name, computer, news: [] };
    worker.news.push({
      state: states[kind],
      failed: kind === 'failed',
      note: noteOf(told),
      ...(said ? { said } : {}),
    });
    workers.set(key, worker);
  }
  return [...workers.values()];
}
