import type { AgentApproval, AgentApprovalRule } from '@tsynapse/api';

import { timeAgo, timeUntil } from '@/time/format-time';

export type AskedCommand = NonNullable<AgentApproval['command']>;

export const allowedCommands = 'Allowed commands';

const whyNever: Readonly<Record<string, string>> = {
  not_fixed: 'what it does can change',
  runs_any: 'it can run anything',
  may_delete: 'it may delete something',
  sends_out: 'it sends something out',
  holds_secret: 'it seems to hold a password or a key',
  auto: 'in Auto only what looks risky comes to you',
} satisfies Record<NonNullable<AskedCommand['never']>, string>;

export function whyItAsks({ never }: AskedCommand): string | undefined {
  return never && `“Always” is not possible: ${whyNever[never] ?? 'it can do too much'}.`;
}

const isTop = (folder: string) => folder === '.';

export function whereItCounts({ place, folder }: AskedCommand, computer: string): string {
  const copies = `In every copy of ${place} on ${computer}`;
  return isTop(folder) ? `${copies}.` : `${copies}, in the folder ${folder}.`;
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
  const used = usedAt
    ? `Used ${uses === 1 ? 'once' : `${uses} times`}, last ${timeAgo(usedAt, now)}`
    : 'Not used yet';
  return `${used} · asks again ${timeUntil(endsAt, now)}`;
}
