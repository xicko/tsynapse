import { plural } from '@lingui/core/macro';

import { crewSentencesOf, waitsForOwner } from './crew-steps';
import { changesOf, describe, statusOf, type Step } from './step';
import { searchesTheWeb, type StepAction } from './step-actions';
import {
  changed,
  searchOfTheWeb,
  sentences,
  type Sentence,
  type Sentences,
} from './step-sentences';

const exitCode = /(?:^exit code \d+|\nexit code \d+$)/i;

function hasRun(step: Step): boolean {
  const { action } = describe(step);
  return action === 'run' && exitCode.test(step.ended?.text ?? '');
}

function sentencesOf(step: Step): Sentences {
  const { action, event, tool } = describe(step);
  if (action === 'search' && event && searchesTheWeb(event)) return searchOfTheWeb;
  return crewSentencesOf(tool) ?? sentences[action];
}

function changedOf(step: Step): Sentence | undefined {
  const [kind, ...others] = new Set(changesOf(step).map((change) => change.kind));
  return kind && others.length === 0 ? changed[kind] : undefined;
}

function sentenceOf(step: Step): Sentence {
  const said = sentencesOf(step);
  const status = statusOf(step);
  if (status === 'failed' && hasRun(step)) return said.done;
  if (status === 'done' && waitsForOwner(describe(step).tool, step.ended?.text ?? '')) {
    return said.waiting;
  }
  const isEdit = status === 'done' && describe(step).action === 'edit';
  return (isEdit ? changedOf(step) : undefined) ?? said[status];
}

export function doingOf(step: Step): string | undefined {
  return describe(step).action === 'task' ? undefined : sentencesOf(step).running('');
}

export type StepTitle = {
  readonly say: Sentence;
  readonly about: string;
  readonly isCode: boolean;
};

export function titleOf(step: Step): StepTitle {
  const { action, about, tool } = describe(step);
  const say = sentenceOf(step);
  if (crewSentencesOf(tool)) return { say, about, isCode: false };
  if (action !== 'other') return { say, about, isCode: action !== 'task' };
  return { say, about: [tool, about].filter(Boolean).join(': '), isCode: true };
}

type Counted = Readonly<Record<StepAction, number>>;

const summaries: readonly (readonly [StepAction, (count: number) => string])[] = [
  ['run', (count) => plural(count, { one: 'ran # command', other: 'ran # commands' })],
  ['edit', (count) => plural(count, { one: 'changed # file', other: 'changed # files' })],
  ['read', (count) => plural(count, { one: 'read # file', other: 'read # files' })],
  ['search', (count) => plural(count, { one: 'searched # time', other: 'searched # times' })],
  ['fetch', (count) => plural(count, { one: 'opened # page', other: 'opened # pages' })],
  ['task', (count) => plural(count, { one: 'had help # time', other: 'had help # times' })],
  ['other', (count) => plural(count, { one: 'used # other tool', other: 'used # other tools' })],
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
  const [first, ...others] = parts;
  if (first === undefined) {
    return steps.some((step) => statusOf(step) === 'failed')
      ? plural({ count: steps.length }, { one: 'Tried # step', other: 'Tried # steps' })
      : plural({ count: steps.length }, { one: 'Started # step', other: 'Started # steps' });
  }
  return [first.charAt(0).toUpperCase() + first.slice(1), ...others].join(', ');
}
