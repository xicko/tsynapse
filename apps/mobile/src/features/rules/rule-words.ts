import type { Rule, RuleAction, RuleRun, RuleTrigger } from '@tsynapse/api';

import { exactTime, timeAgo } from '@/time/format-time';

export type TriggerKind = RuleTrigger['kind'];
export type ActionKind = Exclude<RuleAction['kind'], 'start-rules'>;

export const longestName = 100;

const newer = 'something that this app does not know yet';

const orLost = (device: string | undefined) => device ?? 'a device that is gone';
const orLostTag = (tag: string | undefined) => tag ?? 'a tag that is gone';
const orLostJob = (job: string | undefined) => job ?? 'a job that is gone';
const inside = (sentence: string) => `${sentence.charAt(0).toLowerCase()}${sentence.slice(1)}`;

type Happening = (name: string | undefined, words: string | undefined) => string;

const happenings: Readonly<Record<string, Happening>> = {
  home: (phone) => `${orLost(phone)} comes home`,
  away: (phone) => `${orLost(phone)} leaves home`,
  'device-on': (device) => `${orLost(device)} goes on`,
  'device-off': (device) => `${orLost(device)} goes off`,
  message: (app, words) =>
    ['a message', app && `of ${app}`, words && `with “${words}”`, 'comes']
      .filter(Boolean)
      .join(' '),
  problem: (problem) => (problem ? inside(problem) : 'there is a problem'),
  'job-done': (job) => `${orLostJob(job)} is done`,
  'job-failed': (job) => `${orLostJob(job)} fails`,
  'agent-done': (computer) => `an agent${computer ? ` on ${computer}` : ''} is done`,
  tag: (tag) => `${orLostTag(tag)} is tapped`,
} satisfies Record<TriggerKind, Happening>;

const deeds: Readonly<Record<string, (target: string) => string>> = {
  wake: (computer) => `wake ${computer}`,
  'run-job': (job) => `run ${job}`,
  message: (text) => `send “${text}”`,
  ring: (phone) => `ring ${phone}`,
  'send-page': (page) => `send ${page}`,
  'start-agent': (task) => `ask an agent ${task}`,
  'pause-agents': (agents) => `pause ${agents}`,
  'resume-agents': (agents) => `let ${agents} go on`,
} satisfies Record<ActionKind, (target: string) => string>;

const lost: Readonly<Record<string, string>> = {
  wake: 'wake a computer that is gone',
  'run-job': 'run a job that is gone',
  message: 'send a message',
  ring: 'ring a phone that is gone',
  'send-page': 'send a page to a computer that is gone',
  'start-agent': 'ask an agent on a computer that is gone',
  'pause-agents': 'pause all agents',
  'resume-agents': 'let all agents go on',
} satisfies Record<ActionKind, string>;

export function triggerWords(
  { kind, words }: Pick<RuleTrigger, 'kind' | 'words'>,
  name: string | undefined,
): string {
  return happenings[kind]?.(name, words) ?? `there is ${newer}`;
}

export function actionWords(kind: RuleAction['kind'], target: string | undefined): string {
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
    triggerWords(trigger, triggerName),
    actions.map(({ kind, targetName }) => actionWords(kind, targetName)),
  );
}

export const asName = (sentence: string): string =>
  sentence.length > longestName ? `${sentence.slice(0, longestName - 1)}…` : sentence;

export function whatIsGone({
  trigger,
  triggerName,
  actions,
}: Pick<Rule, 'trigger' | 'triggerName' | 'actions'>): string | undefined {
  if (triggerName === undefined && trigger.deviceId) return 'The device that starts it is gone';
  if (triggerName === undefined && trigger.jobId) return 'The job that starts it is gone';
  if (triggerName === undefined && trigger.tagId) return 'The tag that starts it is gone';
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
