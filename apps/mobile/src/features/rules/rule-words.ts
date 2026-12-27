import type { Rule, RuleAction, RuleRun, RuleTrigger } from '@tsynapse/api';

import { exactTime, timeAgo } from '@/time/format-time';

export type TriggerKind = RuleTrigger['kind'];
export type ActionKind = RuleAction['kind'];

export const longestName = 100;

const newer = 'something that this app does not know yet';

const happenings: Readonly<Record<string, string>> = {
  home: 'comes home',
  away: 'leaves home',
  'device-on': 'goes on',
  'device-off': 'goes off',
} satisfies Record<TriggerKind, string>;

const deeds: Readonly<Record<string, (target: string) => string>> = {
  wake: (computer) => `wake ${computer}`,
  'run-job': (job) => `run ${job}`,
  message: (text) => `send “${text}”`,
} satisfies Record<ActionKind, (target: string) => string>;

const lost: Readonly<Record<string, string>> = {
  wake: 'wake a computer that is gone',
  'run-job': 'run a job that is gone',
  message: 'send a message',
} satisfies Record<ActionKind, string>;

export function triggerWords(kind: TriggerKind, name: string | undefined): string {
  const happens = happenings[kind];
  return happens ? `${name ?? 'a device that is gone'} ${happens}` : `there is ${newer}`;
}

export function actionWords(kind: ActionKind, target: string | undefined): string {
  return (target === undefined ? lost[kind] : deeds[kind]?.(target)) ?? `do ${newer}`;
}

export function inOneSentence(happens: string, does: readonly string[]): string {
  const last = does.at(-1) ?? 'do nothing';
  const before = does.slice(0, -1).join(', ');
  return `When ${happens}, ${before ? `${before} and ${last}` : last}`;
}

export function sentenceOf({
  trigger,
  triggerName,
  actions,
}: Pick<Rule, 'trigger' | 'triggerName' | 'actions'>): string {
  return inOneSentence(
    triggerWords(trigger.kind, triggerName),
    actions.map(({ kind, targetName }) => actionWords(kind, targetName)),
  );
}

export const asName = (sentence: string): string =>
  sentence.length > longestName ? `${sentence.slice(0, longestName - 1)}…` : sentence;

export function whatIsGone({
  triggerName,
  actions,
}: Pick<Rule, 'triggerName' | 'actions'>): string | undefined {
  if (triggerName === undefined) return 'The device that starts it is gone';
  return actions.some(({ targetName }) => targetName === undefined)
    ? 'Something that it was for is gone'
    : undefined;
}

export const runStates = {
  done: { label: 'Done', color: '$successText' },
  failed: { label: 'Failed', color: '$dangerText' },
  skipped: { label: 'Not run', color: '$warningText' },
} as const satisfies Record<RuleRun['state'], { label: string; color: string }>;

export function runTime({ at, count }: RuleRun, now: number): string {
  const when = `${exactTime(at, now)} (${timeAgo(at, now)})`;
  return count ? `${count.toLocaleString('en')} times in a row, last ${when}` : when;
}

export function lastRunWords({ lastRun, lastRanAt }: Rule, now: number): string {
  if (lastRun?.state === 'skipped')
    return `not run ${timeAgo(lastRun.at, now)}: ${lastRun.message}`;
  return lastRanAt ? `ran ${timeAgo(lastRanAt, now)}` : 'never ran';
}

export const isFailing = ({ enabled, lastRun }: Pick<Rule, 'enabled' | 'lastRun'>): boolean =>
  enabled && lastRun?.state === 'failed';

export function ruleGroups(rules: readonly Rule[]) {
  return [
    { label: 'Failing', items: rules.filter(isFailing) },
    { label: 'On', items: rules.filter((rule) => rule.enabled && !isFailing(rule)) },
    { label: 'Off', items: rules.filter(({ enabled }) => !enabled) },
  ];
}
