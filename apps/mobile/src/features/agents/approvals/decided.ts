import { t } from '@lingui/core/macro';
import type { AgentApproval } from '@tsynapse/api';
import type { RingState } from '@tsynapse/ui';

import { kindOf } from './asked-kind';
import { keptAnswerOf } from './kept-answer';

const expiredTexts = {
  permission: t`Nobody answered in time, which is a no`,
  question: t`Nobody answered in time`,
  plan: t`Nobody answered in time, so nothing was changed`,
} as const;

function decisionOf(approval: AgentApproval): string {
  const { status, reason, forSession, ruleId } = approval;
  const isYes = status === 'allowed';
  switch (kindOf(approval)) {
    case 'question':
      return isYes ? t`Answered` : t`Left to the agent`;
    case 'plan':
      if (isYes) return t`Approved`;
      return reason ? t`A change was asked for` : t`Rejected`;
    case 'permission':
      if (!isYes) return t`Denied`;
      if (ruleId) return t`Always allowed`;
      return forSession ? t`Allowed for this session` : t`Allowed`;
  }
}

const withoutAsking = t`Allowed without asking you`;

const isByRule = ({ status, decidedBy, ruleId }: AgentApproval) =>
  status === 'allowed' && !decidedBy && ruleId !== undefined;

export function outcomeOf(approval: AgentApproval, device: string): string {
  if (approval.keptAnswer) {
    const { cameTooLate, wasNotNeeded } = keptAnswerOf(approval);
    return approval.status === 'expired' ? cameTooLate : wasNotNeeded;
  }
  if (approval.status === 'expired') return expiredTexts[kindOf(approval)];
  if (isByRule(approval)) return withoutAsking;
  if (!approval.decidedBy) return t`Closed without an answer`;
  const decision = decisionOf(approval);
  return t`${decision} from ${device}`;
}

export function outcomeInShort(approval: AgentApproval): string | undefined {
  if (approval.status === 'pending') return undefined;
  if (approval.status === 'expired')
    return approval.keptAnswer ? t`Too late` : t`Not answered in time`;
  if (isByRule(approval)) return withoutAsking;
  return approval.decidedBy ? decisionOf(approval) : t`Closed`;
}

type OutcomeSign = { readonly state: RingState; readonly tone?: 'textMuted' };

export function signOfOutcome({ status, decidedBy }: AgentApproval): OutcomeSign {
  if (status === 'allowed') return { state: 'done' };
  if (status === 'denied' && decidedBy) return { state: 'failed', tone: 'textMuted' };
  return { state: 'stopped' };
}
