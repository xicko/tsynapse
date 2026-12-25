import type { AgentChange } from '@tsynapse/api';

import { crewStepOf, whomOf, type Verb } from './crew-steps';
import { searchesTheWeb, type StepAction } from './step-actions';
import { changesOf, describe, statusOf, type Step } from './step';

const verbs: Readonly<Record<StepAction, Verb>> = {
  run: ['Running', 'Ran', 'run'],
  read: ['Reading', 'Read', 'read'],
  edit: ['Changing', 'Changed', 'change'],
  search: ['Searching for', 'Searched for', 'search for'],
  fetch: ['Opening', 'Opened', 'open'],
  task: ['A helper works:', 'A helper finished:', 'give a helper:'],
  other: ['Using', 'Used', 'use'],
};

const searchTheWeb: Verb = ['Searching the web for', 'Searched the web for', 'search the web for'];

const somethingOf: Readonly<Record<StepAction, string>> = {
  run: 'a command',
  read: 'a file',
  edit: 'a file',
  search: 'something',
  fetch: 'a page',
  task: 'a part of the work',
  other: 'a tool',
};

export function doingOf(step: Step): string | undefined {
  const { action, event, tool } = describe(step);
  if (action === 'task') return undefined;
  const crew = crewStepOf(tool);
  if (crew) return `${crew.verb[0]} ${crew.whom}`;
  if (action === 'search') {
    return event && searchesTheWeb(event) ? 'Searching the web' : 'Searching';
  }
  const [now] = verbs[action];
  return `${now} ${somethingOf[action]}`;
}

const changed: Readonly<Record<AgentChange['kind'], string>> = {
  create: 'Created',
  change: 'Changed',
  delete: 'Deleted',
  move: 'Moved',
};

const exitCode = /(?:^exit code \d+|\nexit code \d+$)/i;

export function hasRun(step: Step): boolean {
  const { action } = describe(step);
  return action === 'run' && exitCode.test(step.ended?.text ?? '');
}

function verbFor(step: Step): Verb {
  const { action, event, tool } = describe(step);
  if (event && searchesTheWeb(event) && action === 'search') return searchTheWeb;
  return crewStepOf(tool)?.verb ?? verbs[action];
}

function wordFor(step: Step): string {
  const { action } = describe(step);
  const [now, done, plain] = verbFor(step);
  switch (statusOf(step)) {
    case 'running':
      return now;
    case 'waiting':
      return `Wants to ${plain}`;
    case 'unknown':
      return `Started to ${plain}`;
    case 'failed':
      return hasRun(step) ? done : `Tried to ${plain}`;
    case 'done': {
      const kinds = new Set(changesOf(step).map(({ kind }) => kind));
      const [kind] = kinds;
      return action === 'edit' && kind && kinds.size === 1 ? changed[kind] : done;
    }
  }
}

export type StepTitle = { readonly word: string; readonly about: string; readonly isCode: boolean };

export function titleOf(step: Step): StepTitle {
  const { action, about, tool } = describe(step);
  const word = wordFor(step);
  const crew = crewStepOf(tool);
  if (crew) return { word, about: whomOf(crew, about), isCode: false };
  if (action === 'other') {
    return {
      word,
      about: [tool, about].filter(Boolean).join(': ') || somethingOf.other,
      isCode: true,
    };
  }
  return { word, about: about || somethingOf[action], isCode: about !== '' && action !== 'task' };
}

type Counted = Readonly<Record<StepAction, number>>;

function countOf(count: number, one: string, many: string): string {
  return `${count.toLocaleString('en')} ${count === 1 ? one : many}`;
}

const summaries: readonly (readonly [StepAction, (count: number) => string])[] = [
  ['run', (count) => `ran ${countOf(count, 'command', 'commands')}`],
  ['edit', (count) => `changed ${countOf(count, 'file', 'files')}`],
  ['read', (count) => `read ${countOf(count, 'file', 'files')}`],
  ['search', (count) => `searched ${countOf(count, 'time', 'times')}`],
  ['fetch', (count) => `opened ${countOf(count, 'page', 'pages')}`],
  ['task', (count) => `had help ${countOf(count, 'time', 'times')}`],
  ['other', (count) => `used ${countOf(count, 'other tool', 'other tools')}`],
];

function countSteps(steps: readonly Step[]): Counted {
  const counted = { run: 0, read: 0, edit: 0, search: 0, fetch: 0, task: 0, other: 0 };
  const seen = new Set<string>();
  for (const step of steps) {
    const { action, about } = describe(step);
    const isDone = statusOf(step) === 'done' || hasRun(step);
    if (!isDone) continue;
    if (action !== 'edit' && action !== 'read') {
      counted[action] += 1;
      continue;
    }
    const paths = changesOf(step).map(({ path }) => path);
    for (const path of paths.length > 0 ? paths : [about]) {
      const file = `${action} ${path}`;
      if (path !== '' && seen.has(file)) continue;
      seen.add(file);
      counted[action] += 1;
    }
  }
  return counted;
}

export function summaryOf(steps: readonly Step[]): string {
  const counted = countSteps(steps);
  const parts = summaries.flatMap(([action, say]) =>
    counted[action] > 0 ? [say(counted[action])] : [],
  );
  const failed = steps.some((step) => statusOf(step) === 'failed');
  const [first, ...others] = parts;
  if (first === undefined) {
    return `${failed ? 'Tried' : 'Started'} ${countOf(steps.length, 'step', 'steps')}`;
  }
  return [first.charAt(0).toUpperCase() + first.slice(1), ...others].join(', ');
}
