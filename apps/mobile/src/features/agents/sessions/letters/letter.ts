import type { AgentEvent } from '@tsynapse/api';

import { withoutMarks } from '../../text/marked-text';
import { fold } from '../../text/plain-text';

import { workersIn, type Worker } from './worker-news';

export type Letter = {
  readonly from: 'workers' | 'manager';
  readonly title: { readonly word: string; readonly about: string };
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
  return workers.length === 1 ? 'Failed' : `${failed.toLocaleString('en')} failed`;
}

function newsOfWorkers(text: string): Letter {
  const workers = workersIn(text) ?? [];
  const [first] = workers;
  const count = workers.length === 0 ? 'the workers' : `${workers.length} workers`;
  return {
    from: 'workers',
    title: { word: 'News from', about: first && workers.length === 1 ? first.name : count },
    failed: failedText(workers),
    workers,
    said: undefined,
    text,
  };
}

function wordsOfManager(text: string): Letter {
  const opening = text.indexOf('\n\n');
  return {
    from: 'manager',
    title: { word: opensTask.test(text) ? 'Task from' : 'Message from', about: 'the manager' },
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
