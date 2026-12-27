import type { AgentRepairByItself } from '@tsynapse/api';

import { policyInShort, providerName, type ApprovalPolicy } from '../names';

import { turnedOnText } from './merge-words';

export type Helper = { readonly provider: string; readonly policy: ApprovalPolicy };

export function repairText({ provider, policy }: Helper, computer: string, most: number): string {
  return [
    'A failed check, or a comment of somebody who may write to the repository, goes to the agent that made the pull request.',
    `If that one cannot go on, ${providerName(provider)} starts in a new worktree on ${computer}. It ${policyInShort(policy)}.`,
    `Comments are marked as the words of others. After ${most} repairs it stops and tells you.`,
  ].join('\n\n');
}

export function repairHint(repair: AgentRepairByItself, now: number): string {
  const { on, repairs, most, running } = repair;
  if (!on) return 'For failed checks and comments';
  const state = running
    ? `Repair ${repairs} of ${most} is on its way`
    : repairs > 0
      ? `${repairs} of ${most} repairs done`
      : 'Nothing to repair now';
  return [state, turnedOnText(repair, now)].filter(Boolean).join('\n');
}
