import { plural, t } from '@lingui/core/macro';
import type { AgentApproval, AgentApprovalRule } from '@tsynapse/api';

import { timeAgo, timeUntil } from '@/time/format-time';

export type AskedCommand = NonNullable<AgentApproval['command']>;

export const allowedCommands = 'Allowed commands';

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
      : ['The agent can change what this runs, so this allows anything it writes here.']),
    ...(provider === 'codex' ? ['Codex runs it outside of its sandbox.'] : []),
  ].join(' ');
}

export function howLong({ policy, days }: AskedCommand): string {
  const lasts = `It asks again after ${days} days.`;
  return policy === 'ask' ? `${lasts} Agents that change files on their own still ask.` : lasts;
}

export function placeOf({ place, folder, policy }: AgentApprovalRule, computer: string): string {
  return [
    isTop(folder) ? place : `${place}/${folder}`,
    computer,
    ...(policy === 'ask' ? ['only for agents that ask first'] : []),
  ].join(' · ');
}

export function usesOf({ uses, usedAt, endsAt }: AgentApprovalRule, now: number): string {
  const last = usedAt && timeAgo(usedAt, now);
  const used = last
    ? plural(uses, { one: `Used once, last ${last}`, other: `Used # times, last ${last}` })
    : 'Not used yet';
  return `${used} · asks again ${timeUntil(endsAt, now)}`;
}
