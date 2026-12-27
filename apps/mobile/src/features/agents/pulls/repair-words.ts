import { t } from '@lingui/core/macro';
import type { AgentRepairByItself } from '@tsynapse/api';

import { policyInShort, providerName, type ApprovalPolicy } from '../names';

import { turnedOnText } from './merge-words';

export type Helper = { readonly provider: string; readonly policy: ApprovalPolicy };

export function repairText({ provider, policy }: Helper, computer: string, most: number): string {
  return [
    t`A failed check, or a comment of somebody who may write to the repository, goes to the agent that made the pull request.`,
    t`If that one cannot go on, ${providerName(provider)} starts in a new worktree on ${computer}. It ${policyInShort(policy)}.`,
    t`Comments are marked as the words of others. After ${most} repairs it stops and tells you.`,
  ].join('\n\n');
}

export function repairHint(repair: AgentRepairByItself, now: number): string {
  const { on, repairs, most, running } = repair;
  if (!on) return t`For failed checks and comments`;
  const state = running
    ? t`Repair ${repairs} of ${most} is on its way`
    : repairs > 0
      ? t`${repairs} of ${most} repairs done`
      : t`Nothing to repair now`;
  return [state, turnedOnText(repair, now)].filter(Boolean).join('\n');
}
