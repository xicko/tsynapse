import { plural, t } from '@lingui/core/macro';
import type { Rule, RuleAction, RuleRun, RuleTrigger } from '@tsynapse/api';

import { inAList } from '@/sentences/in-a-list';
import { exactTime, timeAgo } from '@/time/format-time';

export type TriggerKind = RuleTrigger['kind'];
export type ActionKind = Exclude<RuleAction['kind'], 'start-rules'>;

export const longestName = 100;

const inside = (sentence: string) => `${sentence.charAt(0).toLowerCase()}${sentence.slice(1)}`;

const problemWords = (problem: string) => t`${{ problemAfterWhen: inside(problem) }}`;

type Happening = (name: string | undefined, words: string | undefined) => string;

const happenings: Readonly<Record<string, Happening>> = {
  home: (phone) => (phone ? t`${phone} comes home` : t`a device that is gone comes home`),
  away: (phone) => (phone ? t`${phone} leaves home` : t`a device that is gone leaves home`),
  'device-on': (device) => (device ? t`${device} turns on` : t`a device that is gone turns on`),
  'device-off': (device) => (device ? t`${device} turns off` : t`a device that is gone turns off`),
  message: (app, words) => {
    if (app && words) return t`a message of ${app} with “${words}” comes`;
    if (app) return t`a message of ${app} comes`;
    return words ? t`a message with “${words}” comes` : t`a message comes`;
  },
  problem: (problem) => (problem ? problemWords(problem) : t`there is a problem`),
  'job-done': (job) => (job ? t`${job} is done` : t`a job that is gone is done`),
  'job-failed': (job) => (job ? t`${job} fails` : t`a job that is gone fails`),
  'agent-done': (computer) => (computer ? t`an agent on ${computer} is done` : t`an agent is done`),
  tag: (tag) => (tag ? t`${tag} is tapped` : t`a tag that is gone is tapped`),
} satisfies Record<TriggerKind, Happening>;

const pauseAll = t`pause all agents`;
const resumeAll = t`let all agents continue`;

const deeds: Readonly<Record<string, (target: string) => string>> = {
  wake: (computer) => t`wake ${computer}`,
  'run-job': (job) => t`run ${job}`,
  message: (text) => t`send “${text}”`,
  ring: (phone) => t`ring ${phone}`,
  'send-page': (page) => t`send ${page}`,
  'start-agent': (task) => t`ask an agent ${task}`,
  'pause-agents': () => pauseAll,
  'resume-agents': () => resumeAll,
} satisfies Record<ActionKind, (target: string) => string>;

const lost: Readonly<Record<string, string>> = {
  wake: t`wake a computer that is gone`,
  'run-job': t`run a job that is gone`,
  message: t`send a message`,
  ring: t`ring a phone that is gone`,
  'send-page': t`send a page to a computer that is gone`,
  'start-agent': t`ask an agent on a computer that is gone`,
  'pause-agents': pauseAll,
  'resume-agents': resumeAll,
} satisfies Record<ActionKind, string>;

export function triggerWords(
  { kind, words }: Pick<RuleTrigger, 'kind' | 'words'>,
  name: string | undefined,
): string {
  return happenings[kind]?.(name, words) ?? t`something happens that only a newer app can show`;
}

export function actionWords(kind: RuleAction['kind'], target: string | undefined): string {
  return (
    (target === undefined ? lost[kind] : deeds[kind]?.(target)) ??
    t`do something that only a newer app can show`
  );
}

export function inOneSentence(happens: string, does: readonly string[]): string {
  const deeds = inAList(does) || t`do nothing`;
  return t`When ${happens}, ${deeds}`;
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
  if (triggerName === undefined && trigger.deviceId) return t`The device that starts it is gone`;
  if (triggerName === undefined && trigger.jobId) return t`The job that starts it is gone`;
  if (triggerName === undefined && trigger.tagId) return t`The tag that starts it is gone`;
  return actions.some(({ targetName }) => targetName === undefined)
    ? t`Something that it needs is gone`
    : undefined;
}

export const runStates = {
  done: { label: t`Done`, color: '$successText' },
  failed: { label: t`Failed`, color: '$dangerText' },
  skipped: { label: t`Not run`, color: '$warningText' },
} as const satisfies Record<RuleRun['state'], { label: string; color: string }>;

export function runTime({ at, count }: RuleRun, now: number): string {
  const when = `${exactTime(at, now)} (${timeAgo(at, now)})`;
  return count
    ? plural(count, {
        one: `# time in a row, last ${when}`,
        other: `# times in a row, last ${when}`,
      })
    : when;
}

export function lastRunWords({ lastRun, lastRanAt }: Rule, now: number): string {
  if (lastRun?.state === 'skipped') {
    const [time, reason] = [timeAgo(lastRun.at, now), lastRun.message];
    return t`not run ${time}: ${reason}`;
  }
  const time = lastRanAt && timeAgo(lastRanAt, now);
  return time ? t`ran ${time}` : t`never ran`;
}

export const isFailing = ({ enabled, lastRun }: Pick<Rule, 'enabled' | 'lastRun'>): boolean =>
  enabled && lastRun?.state === 'failed';

export function ruleGroups(rules: readonly Rule[]) {
  return [
    { label: t`Failing`, items: rules.filter(isFailing) },
    {
      label: t({ message: 'On', context: 'switched on' }),
      items: rules.filter((rule) => rule.enabled && !isFailing(rule)),
    },
    { label: t`Off`, items: rules.filter(({ enabled }) => !enabled) },
  ];
}
