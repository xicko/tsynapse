import { plural, t } from '@lingui/core/macro';
import type { AgentEvent } from '@tsynapse/api';

import { withoutMarks } from '../../text/marked-text';
import { fold } from '../../text/plain-text';
import type { StepTitle } from '../steps/words';

import { workersIn, type Worker } from './worker-news';

export type Letter = {
  readonly from: 'workers' | 'manager';
  readonly title: Pick<StepTitle, 'say' | 'about'>;
  readonly failed: string | undefined;
  readonly workers: readonly Worker[];
  readonly said: string | undefined;
  readonly text: string;
};

const shortEnough = { lines: 10, characters: 500 } as const;
const opensTask = /^[^\n]* gives you this task:\n/;

function failedText(workers: readonly Worker[]): string | undefined {
  const failed = workers.filter(({ news }) => news.some((one) => one.failed)).length;
  if (failed === 0) return undefined;
  return workers.length === 1 ? t`Failed` : plural(failed, { one: '# failed', other: '# failed' });
}

function newsFrom([first, ...others]: readonly Worker[]): Letter['title'] {
  if (!first) return { say: () => t`News from the workers`, about: '' };
  if (others.length === 0) return { say: (worker) => t`News from ${worker}`, about: first.name };
  const count = others.length + 1;
  return {
    say: () => plural(count, { one: 'News from # worker', other: 'News from # workers' }),
    about: '',
  };
}

function newsOfWorkers(text: string): Letter {
  const workers = workersIn(text) ?? [];
  return {
    from: 'workers',
    title: newsFrom(workers),
    failed: failedText(workers),
    workers,
    said: undefined,
    text,
  };
}

function wordsOfManager(text: string): Letter {
  const opening = text.indexOf('\n\n');
  const isTask = opensTask.test(text);
  return {
    from: 'manager',
    title: {
      say: () => (isTask ? t`Task from the manager` : t`Message from the manager`),
      about: '',
    },
    failed: undefined,
    workers: [],
    said: opening === -1 ? undefined : withoutMarks(text.slice(opening + 2)),
    text,
  };
}

export function letterOf({ kind, detail, text = '' }: AgentEvent): Letter | undefined {
  if (kind !== 'prompt') return undefined;
  if (detail === 'crew') return newsOfWorkers(text);
  return detail === 'manager' ? wordsOfManager(text) : undefined;
}

export function isFolded({ from, said, text }: Letter): boolean {
  return from === 'workers' || fold(said ?? text, shortEnough).hiddenCharacters > 0;
}
