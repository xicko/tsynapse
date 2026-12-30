import { plural, t } from '@lingui/core/macro';
import type { AgentApproval, AgentApprovalRule, AgentWorkerRule } from '@tsynapse/api';

import { timeAgo, timeUntil } from '@/time/format-time';

export type AskedCommand = NonNullable<AgentApproval['command']>;

export const alwaysAllowed = t({
  message: 'Always allowed',
  context: 'the page with what agents may always do',
});

const whyNever: Readonly<Record<string, string>> = {
  not_fixed: t`“Always” is not possible: what it does can change.`,
  runs_any: t`“Always” is not possible: it can run anything.`,
  may_delete: t`“Always” is not possible: it may delete something.`,
  sends_out: t`“Always” is not possible: it sends something out.`,
  holds_secret: t`“Always” is not possible: it seems to hold a password or a key.`,
  auto: t`“Always” is not possible: in Auto only what looks risky comes to you.`,
} satisfies Record<NonNullable<AskedCommand['never']>, string>;

export function whyItAsks({ never }: AskedCommand): string | undefined {
  return never && (whyNever[never] ?? t`“Always” is not possible: it can do too much.`);
}

const isTop = (folder: string) => folder === '.';

export function whereItCounts({ place, folder }: AskedCommand, computer: string): string {
  return isTop(folder)
    ? t`In every copy of ${place} on ${computer}.`
    : t`In every copy of ${place} on ${computer}, in the folder ${folder}.`;
}

export function whatItAllows({ onlyReads }: AskedCommand, provider: string): string {
  return [
    ...(onlyReads
      ? []
      : [t`The agent can change what this runs, so this allows anything it writes here.`]),
    ...(provider === 'codex' ? [t`Codex runs it outside of its sandbox.`] : []),
  ].join(' ');
}

export function howLong({ policy, days }: AskedCommand): string {
  const lasts = t`It asks again after ${days} days.`;
  return policy === 'ask' ? t`${lasts} Agents that change files on their own still ask.` : lasts;
}

export function placeOf({ place, folder, policy }: AgentApprovalRule, computer: string): string {
  return [
    isTop(folder) ? place : `${place}/${folder}`,
    computer,
    ...(policy === 'ask' ? [t`only for agents that ask first`] : []),
  ].join(' · ');
}

function usedOf({ uses, usedAt }: Pick<AgentApprovalRule, 'uses' | 'usedAt'>, now: number): string {
  const last = usedAt && timeAgo(usedAt, now);
  return last
    ? plural(uses, { one: `Used once, last ${last}`, other: `Used # times, last ${last}` })
    : t`Not used yet`;
}

const offSince = t`Off since the hub was restored from a backup, so it asks`;

export function usesOf(rule: AgentApprovalRule, now: number): string {
  if (rule.off) return offSince;
  return t`${{ used: usedOf(rule, now) }} · asks again ${{ time: timeUntil(rule.endsAt, now) }}`;
}

export const usesOfWorkers = (rule: AgentWorkerRule, now: number): string =>
  rule.off ? offSince : usedOf(rule, now);

export const workersOf = ({ project }: Pick<AgentWorkerRule, 'project'>) =>
  t`Workers of ${project}`;

export function howLongWorkers(project: string, computer: string): string {
  return t`Every worker of ${project} may then start on ${computer} without a question. You can take this back in the settings of the agents, under “Always allowed”.`;
}
